package swagger

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Endpoint is a normalised representation of one API operation.
type Endpoint struct {
	Method     string
	Path       string
	BaseURL    string // scheme+host from the spec, e.g. "http://localhost:8080"
	Summary    string
	Tags       []string
	BodyFields []string // top-level request body property names
	PathParams []string // {param} names extracted from path
}

// Parse converts raw spec bytes (JSON or YAML, OpenAPI 2/3) into a flat
// list of Endpoint values.
func Parse(data []byte, isYAML bool) ([]Endpoint, error) {
	var raw map[string]interface{}

	if isYAML {
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("yaml unmarshal: %w", err)
		}
	} else {
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("json unmarshal: %w", err)
		}
	}

	paths, _ := raw["paths"].(map[string]interface{})
	if paths == nil {
		return nil, fmt.Errorf("no 'paths' object found in spec")
	}

	baseURL := extractBaseURL(raw)

	var endpoints []Endpoint
	httpMethods := map[string]bool{"get": true, "post": true, "put": true, "delete": true, "patch": true}

	for path, pathItem := range paths {
		pathObj, ok := pathItem.(map[string]interface{})
		if !ok {
			continue
		}
		for method, opRaw := range pathObj {
			if !httpMethods[strings.ToLower(method)] {
				continue
			}
			op, ok := opRaw.(map[string]interface{})
			if !ok {
				continue
			}

			ep := Endpoint{
				Method:     strings.ToUpper(method),
				Path:       path,
				BaseURL:    baseURL,
				PathParams: extractPathParams(path),
			}

			if s, _ := op["summary"].(string); s != "" {
				ep.Summary = s
			} else if s, _ := op["description"].(string); s != "" {
				// Use first sentence of description as summary.
				if idx := strings.IndexAny(s, ".\n"); idx > 0 {
					ep.Summary = s[:idx]
				} else {
					ep.Summary = s
				}
			}

			if tags, _ := op["tags"].([]interface{}); len(tags) > 0 {
				for _, t := range tags {
					if ts, ok := t.(string); ok {
						ep.Tags = append(ep.Tags, strings.ToLower(ts))
					}
				}
			}

			ep.BodyFields = extractBodyFields(op, raw)

			endpoints = append(endpoints, ep)
		}
	}

	return endpoints, nil
}

// extractPathParams returns variable names like "id" from "/users/{id}".
func extractPathParams(path string) []string {
	var params []string
	for _, segment := range strings.Split(path, "/") {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			params = append(params, segment[1:len(segment)-1])
		}
	}
	return params
}

// extractBodyFields tries to find top-level property names from the request
// body schema — works for both OpenAPI 2.0 (parameters[].in=body) and
// OpenAPI 3.0 (requestBody.content.*/schema).
func extractBodyFields(op map[string]interface{}, root map[string]interface{}) []string {
	// OpenAPI 3.0
	if rb, ok := op["requestBody"].(map[string]interface{}); ok {
		if content, ok := rb["content"].(map[string]interface{}); ok {
			for _, mediaRaw := range content {
				if media, ok := mediaRaw.(map[string]interface{}); ok {
					if fields := fieldsFromSchema(media["schema"], root); len(fields) > 0 {
						return fields
					}
				}
			}
		}
	}

	// OpenAPI 2.0
	if params, ok := op["parameters"].([]interface{}); ok {
		for _, pRaw := range params {
			p, ok := pRaw.(map[string]interface{})
			if !ok {
				continue
			}
			if in, _ := p["in"].(string); in == "body" {
				return fieldsFromSchema(p["schema"], root)
			}
		}
	}

	return nil
}

func fieldsFromSchema(schemaRaw interface{}, root map[string]interface{}) []string {
	if schemaRaw == nil {
		return nil
	}
	schema, ok := schemaRaw.(map[string]interface{})
	if !ok {
		return nil
	}

	// Resolve $ref if present.
	if ref, _ := schema["$ref"].(string); ref != "" {
		schema = resolveRef(ref, root)
	}
	if schema == nil {
		return nil
	}

	props, _ := schema["properties"].(map[string]interface{})
	var names []string
	for k := range props {
		names = append(names, k)
	}
	return names
}

func resolveRef(ref string, root map[string]interface{}) map[string]interface{} {
	// Handles "#/definitions/Foo" (Swagger 2) and "#/components/schemas/Foo" (OpenAPI 3).
	ref = strings.TrimPrefix(ref, "#/")
	parts := strings.Split(ref, "/")
	cur := root
	for _, part := range parts {
		child, ok := cur[part].(map[string]interface{})
		if !ok {
			return nil
		}
		cur = child
	}
	return cur
}

// extractBaseURL returns the base URL from the spec so the LLM can generate full URLs.
// OpenAPI 3.0: reads servers[0].url.
// OpenAPI 2.0: builds scheme://host+basePath.
func extractBaseURL(raw map[string]interface{}) string {
	// OpenAPI 3.0
	if servers, ok := raw["servers"].([]interface{}); ok && len(servers) > 0 {
		if s, ok := servers[0].(map[string]interface{}); ok {
			if u, _ := s["url"].(string); u != "" {
				return strings.TrimRight(u, "/")
			}
		}
	}

	// OpenAPI 2.0
	host, _ := raw["host"].(string)
	if host == "" {
		return ""
	}
	scheme := "https"
	if schemes, ok := raw["schemes"].([]interface{}); ok && len(schemes) > 0 {
		if s, ok := schemes[0].(string); ok {
			scheme = s
		}
	}
	basePath, _ := raw["basePath"].(string)
	if basePath == "/" {
		basePath = ""
	}
	return scheme + "://" + host + strings.TrimRight(basePath, "/")
}
