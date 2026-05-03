// Package swagger fetches, parses, and filters OpenAPI/Swagger specs for prompt injection.
package swagger

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

// candidate spec paths tried when the original URL returns HTML.
var specCandidates = []string{
	"/v3/api-docs",
	"/v2/api-docs",
	"/openapi.json",
	"/swagger.json",
	"/api-docs",
}

// Fetch downloads the spec at rawURL and returns its raw bytes plus a hint about
// whether the content looks like YAML (true) or JSON (false).
// If rawURL returns an HTML page (e.g. Swagger UI), it automatically probes
// common spec paths on the same host until one responds with JSON or YAML.
func Fetch(rawURL string) ([]byte, bool, error) {
	body, isYAML, err := fetchURL(rawURL)
	if err != nil {
		return nil, false, err
	}

	trimmed := strings.TrimSpace(string(body))
	if !strings.HasPrefix(trimmed, "<") {
		return body, isYAML, nil
	}

	// The original URL returned HTML — try to find the real spec.
	log.Printf("[Swagger] UI page detected at %s, probing spec candidates…", rawURL)

	base, err := baseURL(rawURL)
	if err != nil {
		return nil, false, fmt.Errorf("could not parse base URL from %s: %w", rawURL, err)
	}

	for _, path := range specCandidates {
		candidate := base + path
		data, yaml, err := fetchURL(candidate)
		if err != nil {
			continue
		}
		t := strings.TrimSpace(string(data))
		if strings.HasPrefix(t, "{") || (yaml && len(t) > 0 && !strings.HasPrefix(t, "<")) {
			log.Printf("[Swagger] resolved spec URL: %s", candidate)
			return data, yaml, nil
		}
	}

	return nil, false, fmt.Errorf("could not resolve OpenAPI spec from %s — tried %v", rawURL, specCandidates)
}

// fetchURL performs a single GET and returns the body with YAML detection.
func fetchURL(rawURL string) ([]byte, bool, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "LoadForge-AI/1.0")
	req.Header.Set("Accept", "application/json, application/yaml, text/yaml, */*")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("fetch %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, false, fmt.Errorf("fetch %s: HTTP %d", rawURL, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20)) // 4 MB cap
	if err != nil {
		return nil, false, fmt.Errorf("read body: %w", err)
	}

	ct := resp.Header.Get("Content-Type")
	isYAML := strings.Contains(ct, "yaml") ||
		strings.HasSuffix(strings.ToLower(rawURL), ".yaml") ||
		strings.HasSuffix(strings.ToLower(rawURL), ".yml")

	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		isYAML = false
	}

	return body, isYAML, nil
}

// baseURL returns scheme + host from rawURL (no path).
func baseURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return u.Scheme + "://" + u.Host, nil
}
