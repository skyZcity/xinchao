package chat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type AIClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAIClient(baseURL string) *AIClient {
	return &AIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type AIRequest struct {
	UserID         int64   `json:"user_id"`
	ConversationID int64   `json:"conversation_id"`
	Scene          string  `json:"scene"`
	Message        string  `json:"message"`
	History        []AIMsg `json:"history"`
}

type AIMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIResponse struct {
	Output AIMessageOutput `json:"output"`
}

func (c *AIClient) Chat(req *AIRequest) (*AIMessageOutput, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/api/chat", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("call ai service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ai service error: %s", string(respBody))
	}

	var result AIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result.Output, nil
}