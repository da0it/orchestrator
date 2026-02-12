// internal/clients/ticket_client.go
package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type TicketClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewTicketClient(baseURL string) *TicketClient {
	return &TicketClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type TranscriptData struct {
	CallID      string                 `json:"call_id"`
	Segments    []Segment              `json:"segments"`
	RoleMapping map[string]string      `json:"role_mapping"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type RoutingData struct {
	IntentID         string  `json:"intent_id"`
	IntentConfidence float64 `json:"intent_confidence"`
	Priority         string  `json:"priority"`
	SuggestedGroup   string  `json:"suggested_group,omitempty"`
}

type CreateTicketRequest struct {
	Transcript TranscriptData `json:"transcript"`
	Routing    RoutingData    `json:"routing"`
	AudioURL   string         `json:"audio_url,omitempty"`
}

type TicketCreated struct {
	TicketID   string    `json:"ticket_id"`
	ExternalID string    `json:"external_id"`
	URL        string    `json:"url"`
	System     string    `json:"system"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateTicketResponse struct {
	Success bool           `json:"success"`
	Ticket  *TicketCreated `json:"ticket,omitempty"`
	Error   string         `json:"error,omitempty"`
}

func (c *TicketClient) CreateTicket(transcript *TranscriptionResponse, routing *RoutingResponse, entities *Entities) (*TicketCreated, error) {
	reqBody := CreateTicketRequest{
		Transcript: TranscriptData{
			CallID:      transcript.CallID,
			Segments:    transcript.Segments,
			RoleMapping: transcript.RoleMapping,
			Metadata:    transcript.Metadata,
		},
		Routing: RoutingData{
			IntentID:         routing.IntentID,
			IntentConfidence: routing.IntentConfidence,
			Priority:         routing.Priority,
			SuggestedGroup:   routing.SuggestedGroup,
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := c.baseURL + "/api/tickets"
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ticket service returned %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result CreateTicketResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("ticket creation failed: %s", result.Error)
	}

	return result.Ticket, nil
}