package memory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Service struct {
	repo       *Repository
	aiBaseURL  string
	httpClient *http.Client
	chatRepo   ChatMessageProvider
	// profileCache stores the most recently fetched learning profile per user.
	// Profiles change only every ~20 messages (TriggerUpdate), so caching them
	// here saves a DB round-trip on every chat send — the hot path.
	// Invalidated on write by TriggerUpdate.
	profileCache   map[int64]*LearningProfile
	profileCacheMu sync.RWMutex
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
		repo:           repo,
		aiBaseURL:      aiBaseURL,
		profileCache:   make(map[int64]*LearningProfile),
		// Reuse the HTTP client (and its connection pool) across memory
		// updates instead of constructing one per TriggerUpdate call.
		// A tuned Transport avoids the default MaxIdleConns=2, which would
		// force repeated TCP+TLS handshakes when many users hit their
		// periodic memory-update threshold around the same time.
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
	}
}

func (s *Service) SetChatProvider(provider ChatMessageProvider) {
	s.chatRepo = provider
}

func (s *Service) GetProfile(userID int64) (*LearningProfile, error) {
	// Fast path: serve from the in-memory cache to avoid a DB round-trip on
	// every chat message. The cache is invalidated on write (TriggerUpdate).
	s.profileCacheMu.RLock()
	if cached, ok := s.profileCache[userID]; ok {
		s.profileCacheMu.RUnlock()
		return cached, nil
	}
	s.profileCacheMu.RUnlock()

	profile, err := s.repo.GetByUserID(userID)
	if err != nil {
		return &LearningProfile{UserID: userID}, nil
	}
	// Populate the cache so the next call hits memory.
	s.profileCacheMu.Lock()
	s.profileCache[userID] = profile
	s.profileCacheMu.Unlock()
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
	if err := s.repo.Upsert(profile); err != nil {
		return err
	}
	// Invalidate the in-memory cache so the next GetProfile picks up the
	// freshly upserted summary/strengths/weaknesses.
	s.profileCacheMu.Lock()
	s.profileCache[userID] = profile
	s.profileCacheMu.Unlock()
	return nil
}
