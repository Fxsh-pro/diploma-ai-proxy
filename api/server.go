package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/loadforge/ai/client"
	"github.com/loadforge/ai/prompt"
	"github.com/loadforge/ai/swagger"
)

const maxRetries = 4

type Server struct {
	yandex *client.YandexClient
	master *client.MasterClient
}

func NewServer(yandex *client.YandexClient, master *client.MasterClient) *Server {
	return &Server{yandex: yandex, master: master}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(corsMiddleware)
	r.Post("/api/generate", s.handleGenerate)
	r.Get("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, openAPISpec)
	})
	r.Get("/swagger-ui/index.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, swaggerUIHTML)
	})
	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type generateRequest struct {
	Prompt       string          `json:"prompt"`
	CurrentGraph json.RawMessage `json:"currentGraph,omitempty"`
	SwaggerURL   string          `json:"swaggerUrl,omitempty"`
}

type generateResponse struct {
	Graph json.RawMessage `json:"graph"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Prompt) == "" {
		writeError(w, http.StatusBadRequest, "prompt is required")
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		writeError(w, http.StatusUnauthorized, "Authorization header is required")
		return
	}

	// Fetch and filter Swagger spec if provided.
	var endpointsSummary string
	if req.SwaggerURL != "" {
		log.Printf("[Generate] fetching swagger from: %s", req.SwaggerURL)
		data, isYAML, err := swagger.Fetch(req.SwaggerURL)
		if err != nil {
			log.Printf("[Generate] swagger fetch error (non-fatal): %v", err)
		} else {
			endpoints, err := swagger.Parse(data, isYAML)
			if err != nil {
				log.Printf("[Generate] swagger parse error (non-fatal): %v", err)
			} else {
				log.Printf("[Generate] swagger parsed: %d total endpoints", len(endpoints))
				endpointsSummary = swagger.Filter(endpoints, req.Prompt)
				if endpointsSummary == "" {
					log.Printf("[Generate] swagger filter result: empty — no endpoints matched")
				} else {
					log.Printf("[Generate] swagger filter result:\n%s", endpointsSummary)
				}
			}
		}
	} else {
		log.Printf("[Generate] no swaggerUrl provided — generating without endpoint list")
	}

	// Build initial user message.
	var userMsg string
	if len(req.CurrentGraph) > 0 && string(req.CurrentGraph) != "null" {
		userMsg = prompt.RefinementMessage(req.Prompt, req.CurrentGraph, endpointsSummary)
	} else {
		userMsg = prompt.UserMessage(req.Prompt, endpointsSummary)
	}
	log.Printf("[Generate] user message sent to LLM:\n%s", userMsg)

	graph, err := s.generateWithRetry(userMsg, authHeader)
	if err != nil {
		log.Printf("[Generate] failed: %v", err)
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, generateResponse{Graph: graph})
}

// generateWithRetry calls YandexGPT, validates the result against master,
// and retries up to maxRetries times if validation fails.
func (s *Server) generateWithRetry(userMsg, authHeader string) (json.RawMessage, error) {
	currentUserMsg := userMsg

	for attempt := 1; attempt <= maxRetries+1; attempt++ {
		log.Printf("[Generate] attempt %d/%d", attempt, maxRetries+1)

		text, err := s.yandex.Complete(prompt.System(), currentUserMsg)
		if err != nil {
			return nil, fmt.Errorf("llm call failed: %w", err)
		}

		graphJSON, err := extractJSON(text)
		if err != nil {
			log.Printf("[Generate] attempt %d: could not extract JSON: %v", attempt, err)
			if attempt > maxRetries {
				return nil, fmt.Errorf("модель не вернула валидный JSON после %d попыток", maxRetries+1)
			}
			currentUserMsg = prompt.RetryMessage(
				currentUserMsg,
				json.RawMessage(`{}`),
				[]string{"ответ не содержит валидный JSON"},
			)
			continue
		}

		validationErrors, err := s.master.Validate(graphJSON, authHeader)
		if err != nil {
			return nil, fmt.Errorf("validation request failed: %w", err)
		}

		if len(validationErrors) == 0 {
			log.Printf("[Generate] attempt %d: graph is valid", attempt)
			return graphJSON, nil
		}

		log.Printf("[Generate] attempt %d: %d validation errors:", attempt, len(validationErrors))
		errMessages := make([]string, len(validationErrors))
		for i, e := range validationErrors {
			log.Printf("[Generate]   %d. %s", i+1, e.Message)
			errMessages[i] = e.Message
		}
		if attempt > maxRetries {
			break
		}
		currentUserMsg = prompt.RetryMessage(currentUserMsg, graphJSON, errMessages)
	}

	return nil, fmt.Errorf("не удалось сгенерировать валидный граф после %d попыток", maxRetries+1)
}

// extractJSON pulls the first complete JSON object out of the model's response text.
// The model may wrap the JSON in markdown code fences — this handles both cases.
func extractJSON(text string) (json.RawMessage, error) {
	// Strip markdown code fences if present.
	if idx := strings.Index(text, "```json"); idx != -1 {
		text = text[idx+7:]
		if end := strings.Index(text, "```"); end != -1 {
			text = text[:end]
		}
	} else if idx := strings.Index(text, "```"); idx != -1 {
		text = text[idx+3:]
		if end := strings.Index(text, "```"); end != -1 {
			text = text[:end]
		}
	}

	// Find the outermost JSON object.
	start := strings.Index(text, "{")
	if start == -1 {
		return nil, fmt.Errorf("no JSON object found in response")
	}
	// Find matching closing brace.
	depth := 0
	end := -1
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				end = i
			}
		}
		if end != -1 {
			break
		}
	}
	if end == -1 {
		return nil, fmt.Errorf("unmatched braces in response")
	}

	raw := json.RawMessage(strings.TrimSpace(text[start : end+1]))
	// Validate it parses as JSON.
	var check interface{}
	if err := json.Unmarshal(raw, &check); err != nil {
		return nil, fmt.Errorf("extracted text is not valid JSON: %w", err)
	}
	return raw, nil
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}
