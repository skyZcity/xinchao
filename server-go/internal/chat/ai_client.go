package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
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
			Timeout: 120 * time.Second,
			Transport: &http.Transport{
				// Reuse connections to the AI service across requests instead of
				// paying a TCP+TLS handshake on every chat call.
				//
				// MaxIdleConnsPerHost matches MaxIdleConns because this client
				// talks to a single host (the AI service). Leaving it at the
				// default of 2 would cap reuse at 2 idle connections and force
				// the rest to be torn down and re-established under concurrent
				// chat load.
				MaxIdleConns:        25,
				MaxIdleConnsPerHost: 25,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

type AIRequest struct {
	UserID          int64            `json:"user_id"`
	ConversationID  int64            `json:"conversation_id"`
	Scene           string           `json:"scene"`
	TargetLanguage  string           `json:"target_language"`
	Message         string           `json:"message"`
	History         []AIMsg          `json:"history"`
	LearningProfile *LearningProfile `json:"learning_profile,omitempty"`
	LLMConfig       *LLMConfig       `json:"llm_config,omitempty"`
	RAGContext      []RAGChunk       `json:"rag_context,omitempty"`
}

type RAGChunk struct {
	Content  string  `json:"content"`
	Score    float64 `json:"score"`
	SourceID int64   `json:"source_id"`
}

type LLMConfig struct {
	APIKey  string `json:"api_key"`
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
}

type LearningProfile struct {
	Summary    string `json:"summary"`
	Strengths  string `json:"strengths"`
	Weaknesses string `json:"weaknesses"`
}

type AIMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIResponse struct {
	Output AIMessageOutput `json:"output"`
}

func (c *AIClient) Chat(req *AIRequest, ctx context.Context) (*AIMessageOutput, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	reqHTTP.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(reqHTTP)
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

type StreamChunk struct {
	Type         string           `json:"type"`
	Content      string           `json:"content,omitempty"`
	FullResponse *AIMessageOutput `json:"full_response,omitempty"`
	Message      string           `json:"message,omitempty"`
}

func (c *AIClient) ChatStream(req *AIRequest, ctx context.Context) (<-chan StreamChunk, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// Use NewRequestWithContext + Do instead of Post so the outbound request is
	// bound to ctx. If the caller's context is cancelled before or during the
	// HTTP call (e.g. the client disconnected), the request is aborted rather
	// than proceeding unbound.
	reqHTTP, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat/stream", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	reqHTTP.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(reqHTTP)
	if err != nil {
		return nil, fmt.Errorf("call ai stream: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("ai stream error: %s", string(respBody))
	}

	ch := make(chan StreamChunk, 64)

	go func() {
		defer close(ch)
		defer resp.Body.Close()

		// When the caller's context is cancelled (e.g. the client disconnected),
		// close the response body so the blocking Read below returns immediately
		// instead of waiting for the AI service to finish the whole stream.
		go func() {
			<-ctx.Done()
			resp.Body.Close()
		}()

		// Use a bytes.Buffer to accumulate partial SSE lines across reads.
		// String concatenation (pending += ...) would copy the entire buffer on
		// every append, degrading to O(n^2) for long streams.
		var pending bytes.Buffer
		buf := make([]byte, 4096)

		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				pending.Write(buf[:n])
			}

			// Process every complete line in the pending buffer.
			for {
				line, err := pending.ReadString('\n')
				if err == io.EOF {
					// Not enough data for a full line yet — keep the partial
					// bytes in the buffer and read more from the stream.
					break
				}
				if err != nil {
					log.Printf("stream read error: %v", err)
					break
				}

				line = strings.TrimSpace(line)
				if !strings.HasPrefix(line, "data: ") {
					continue
				}
				line = strings.TrimPrefix(line, "data: ")

				var chunk StreamChunk
				if jsonErr := json.Unmarshal([]byte(line), &chunk); jsonErr != nil {
					log.Printf("stream chunk parse error: %v, line: %s", jsonErr, line[:min(len(line), 100)])
					continue
				}
				// Non-blocking send: if the caller has stopped reading (context
				// cancelled), exit instead of buffering forever.
				select {
				case ch <- chunk:
				case <-ctx.Done():
					return
				}
				if chunk.Type == "done" || chunk.Type == "error" {
					return
				}
			}

			if err != nil {
				if err == io.EOF {
					break
				}
				// Any real read error (connection reset, etc.) — exit after the
				// ctx-cancelled check so we don't send a spurious "ended
				// unexpectedly" when the client simply disconnected.
				if ctx.Err() != nil {
					return
				}
				break
			}
		}

		// Flush any remaining complete line in the buffer (the final "data: ..."
		// may not end with a newline).
		if remaining := pending.Bytes(); len(remaining) > 0 {
			line := strings.TrimSpace(string(remaining))
			if strings.HasPrefix(line, "data: ") {
				line = strings.TrimPrefix(line, "data: ")
				var chunk StreamChunk
				if jsonErr := json.Unmarshal([]byte(line), &chunk); jsonErr == nil {
					select {
					case ch <- chunk:
					case <-ctx.Done():
					}
				}
			}
		}

		// Stream ended without done/error - send error (only if the client is
		// still listening; skip if the context was cancelled).
		if ctx.Err() == nil {
			select {
			case ch <- StreamChunk{Type: "error", Message: "stream ended unexpectedly"}:
			case <-ctx.Done():
			}
		}
	}()

	return ch, nil
}
