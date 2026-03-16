package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ValidationError mirrors master's ValidationError DTO.
type ValidationError struct {
	NodeID  *int64 `json:"nodeId"`
	Message string `json:"message"`
}

type validationErrorResponse struct {
	Code   string            `json:"code"`
	Errors []ValidationError `json:"errors"`
}

type MasterClient struct {
	httpClient *http.Client
	masterURL  string
}

func NewMasterClient(masterURL string) *MasterClient {
	return &MasterClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		masterURL:  masterURL,
	}
}

// Validate sends the graph JSON to master for validation.
// Returns nil slice if the graph is valid.
// authHeader is the full "Bearer <token>" value forwarded from the incoming request.
func (c *MasterClient) Validate(graphJSON json.RawMessage, authHeader string) ([]ValidationError, error) {
	req, err := http.NewRequest(http.MethodPost, c.masterURL+"/api/scenarios/validate", bytes.NewReader(graphJSON))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return nil, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode == http.StatusUnprocessableEntity {
		var valResp validationErrorResponse
		if err := json.Unmarshal(body, &valResp); err != nil {
			return nil, fmt.Errorf("unmarshal validation response: %w", err)
		}
		return valResp.Errors, nil
	}

	return nil, fmt.Errorf("master returned %d: %s", resp.StatusCode, string(body))
}
