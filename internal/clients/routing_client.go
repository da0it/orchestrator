// internal/clients/routing_client.go
package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type RoutingClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewRoutingClient(baseURL string) *RoutingClient {
	return &RoutingClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type RoutingRequest struct {
	CallID   string    `json:"call_id"`
	Segments []Segment `json:"segments"`
}

type RoutingResponse struct {
	IntentID         string  `json:"intent_id"`
	IntentConfidence float64 `json:"intent_confidence"`
	Priority         string  `json:"priority"`
	SuggestedGroup   string  `json:"suggested_group,omitempty"`
}

func (c *RoutingClient) Route(callID string, segments []Segment) (*RoutingResponse, error) {
	reqBody := RoutingRequest{
		CallID:   callID,
		Segments: segments,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := c.baseURL + "/api/route"
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("routing service returned %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result RoutingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result, nil
}