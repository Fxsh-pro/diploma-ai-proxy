// Package swagger fetches, parses, and filters OpenAPI/Swagger specs for prompt injection.
package swagger

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

// Fetch downloads the spec at url and returns its raw bytes plus a hint about
// whether the content looks like YAML (true) or JSON (false).
func Fetch(url string) ([]byte, bool, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "LoadForge-AI/1.0")
	req.Header.Set("Accept", "application/json, application/yaml, text/yaml, */*")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, false, fmt.Errorf("fetch %s: HTTP %d", url, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20)) // 4 MB cap
	if err != nil {
		return nil, false, fmt.Errorf("read body: %w", err)
	}

	ct := resp.Header.Get("Content-Type")
	isYAML := strings.Contains(ct, "yaml") ||
		strings.HasSuffix(strings.ToLower(url), ".yaml") ||
		strings.HasSuffix(strings.ToLower(url), ".yml")

	// Fallback: if body starts with '{' it is JSON regardless of content-type.
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		isYAML = false
	}

	return body, isYAML, nil
}
