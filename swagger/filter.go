package swagger

import (
	"fmt"
	"strings"
)

// authPaths are always included because most scenarios need auth.
var authPaths = []string{"auth", "login", "signin", "token", "oauth", "session"}

// Filter selects endpoints relevant to the user prompt using keyword matching.
// If the spec has 30 endpoints or fewer, all of them are returned so the model
// never hallucinates URLs simply because keyword filtering excluded the right one.
// Returns a human-readable summary string ready for injection into the LLM prompt.
func Filter(endpoints []Endpoint, userPrompt string) string {
	if len(endpoints) <= 30 {
		return formatEndpoints(endpoints)
	}

	promptLower := strings.ToLower(userPrompt)
	keywords := extractKeywords(promptLower)

	var selected []Endpoint
	seen := map[string]bool{}

	for _, ep := range endpoints {
		key := ep.Method + " " + ep.Path
		if seen[key] {
			continue
		}

		if isAuthEndpoint(ep) || matchesKeywords(ep, keywords) {
			selected = append(selected, ep)
			seen[key] = true
		}
	}

	// Limit to 30 endpoints to keep prompt size manageable.
	if len(selected) > 30 {
		selected = selected[:30]
	}

	return formatEndpoints(selected)
}

func extractKeywords(prompt string) []string {
	// Remove common stop words and split.
	stop := map[string]bool{
		"the": true, "a": true, "an": true, "for": true, "of": true,
		"in": true, "and": true, "or": true, "to": true, "with": true,
		"is": true, "on": true, "at": true, "by": true, "be": true,
		"сгенерируй": true, "граф": true, "сценарий": true, "нагрузочного": true,
		"тестирования": true, "для": true, "по": true, "из": true, "на": true,
	}

	var keywords []string
	for _, w := range strings.Fields(prompt) {
		w = strings.Trim(w, ".,;:!?()")
		if len(w) >= 3 && !stop[w] {
			keywords = append(keywords, w)
		}
	}
	return keywords
}

func isAuthEndpoint(ep Endpoint) bool {
	pathLower := strings.ToLower(ep.Path)
	for _, kw := range authPaths {
		if strings.Contains(pathLower, kw) {
			return true
		}
	}
	return false
}

func matchesKeywords(ep Endpoint, keywords []string) bool {
	text := strings.ToLower(ep.Path + " " + ep.Summary + " " + strings.Join(ep.Tags, " "))
	for _, kw := range keywords {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}

func formatEndpoints(endpoints []Endpoint) string {
	if len(endpoints) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, ep := range endpoints {
		sb.WriteString(fmt.Sprintf("%s %s", ep.Method, ep.Path))
		if ep.Summary != "" {
			sb.WriteString(fmt.Sprintf(" — %s", ep.Summary))
		}
		var extras []string
		if len(ep.PathParams) > 0 {
			extras = append(extras, "path: "+strings.Join(ep.PathParams, ", "))
		}
		if len(ep.BodyFields) > 0 {
			extras = append(extras, "body: "+strings.Join(ep.BodyFields, ", "))
		}
		if len(extras) > 0 {
			sb.WriteString(" (")
			sb.WriteString(strings.Join(extras, "; "))
			sb.WriteString(")")
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
