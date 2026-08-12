package memory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Service struct {
	repo       *Repository
	aiBaseURL  string
	httpClient *http.Client
	chatRepo   ChatMessageProvider
}

type ChatMessageProvider interface {
	GetMessagesByConversation(convID int64, limit int) ([]ChatMessage, error)
}

type ChatMessage struct {
	Role    string
	Content string
}

func NewService(repo *Repository, aiBaseURL string) *Service {
	return &Service{
		repo:      repo,
		aiBaseURL: aiBaseURL,
		// Reuse the HTTP client (and its connection pool) across memory
		// updates instead of constructing one per TriggerUpdate call.
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *Service) SetChatProvider(provider ChatMessageProvider) {
	s.chatRepo = provider
}

func (s *Service) GetProfile(userID int64) (*LearningProfile, error) {
	profile, err := s.repo.GetByUserID(userID)
	if err != nil {
		return &LearningProfile{UserID: userID}, nil
	}
	return profile, nil
}

type memoryUpdateRequest struct {
	UserID         int64              `json:"user_id"`
	ConversationID int64              `json:"conversation_id"`
	History        []historyMessage   `json:"history"`
}

type historyMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type memoryUpdateResponse struct {
	Summary    string `json:"summary"`
	Strengths  string `json:"strengths"`
	Weaknesses string `json:"weaknesses"`
}

func (s *Service) TriggerUpdate(userID, conversationID int64) error {
	var history []historyMessage

	if s.chatRepo != nil {
		msgs, err := s.chatRepo.GetMessagesByConversation(conversationID, 50)
		if err == nil {
			for _, m := range msgs {
				history = append(history, historyMessage{
					Role:    m.Role,
					Content: m.Content,
				})
			}
		}
	}

	reqBody := memoryUpdateRequest{
		UserID:         userID,
		ConversationID: conversationID,
		History:        history,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := s.httpClient.Post(s.aiBaseURL+"/api/memory/update", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("call memory update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("memory update failed: status %d", resp.StatusCode)
	}

	var result struct {
		Data memoryUpdateResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode memory response: %w", err)
	}

	profile := &LearningProfile{
		UserID:     userID,
		Summary:    result.Data.Summary,
		Strengths:  result.Data.Strengths,
		Weaknesses: result.Data.Weaknesses,
	}
	return s.repo.Upsert(profile)
}
