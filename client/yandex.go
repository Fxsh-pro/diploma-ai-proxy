package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const yandexAPIURL = "https://ai.api.cloud.yandex.net/v1/responses"

type YandexClient struct {
	httpClient *http.Client
	apiKey     string
	folderID   string
	promptID   string
}

func NewYandexClient(apiKey, folderID, promptID string) *YandexClient {
	return &YandexClient{
		httpClient: &http.Client{Timeout: 120 * time.Second},
		apiKey:     apiKey,
		folderID:   folderID,
		promptID:   promptID,
	}
}

type yandexRequest struct {
	Prompt yandexPromptRef `json:"prompt"`
	Input  string          `json:"input"`
}

type yandexPromptRef struct {
	ID string `json:"id"`
}

type yandexResponse struct {
	Output []struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends a user message to the Yandex AI prompt template and returns the model's text response.
func (c *YandexClient) Complete(_, userPrompt string) (string, error) {
	payload := yandexRequest{
		Prompt: yandexPromptRef{ID: c.promptID},
		Input:  userPrompt,
	}

	//fmt.Print(userPrompt)
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, yandexAPIURL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Api-Key "+c.apiKey)
	req.Header.Set("OpenAI-Project", c.folderID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("yandex api returned %d: %s", resp.StatusCode, string(respBody))
	}

	var completion yandexResponse
	if err := json.Unmarshal(respBody, &completion); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	if completion.Error != nil {
		return "", fmt.Errorf("yandex api error: %s", completion.Error.Message)
	}

	for _, out := range completion.Output {
		if len(out.Content) > 0 {
			return out.Content[0].Text, nil
		}
	}

	return "", fmt.Errorf("yandex api returned no output")
}
