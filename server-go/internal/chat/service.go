package chat

import (
	"encoding/json"
	"fmt"
)

type Service struct {
	repo     *Repository
	aiClient *AIClient
}

func NewService(repo *Repository, aiClient *AIClient) *Service {
	return &Service{repo: repo, aiClient: aiClient}
}

func (s *Service) CreateConversation(userID int64, scene string) (*Conversation, error) {
	return s.repo.CreateConversation(userID, scene)
}

func (s *Service) GetConversation(id int64, userID int64) (*Conversation, error) {
	conv, err := s.repo.GetConversationByID(id)
	if err != nil {
		return nil, err
	}
	if conv.UserID != userID {
		return nil, fmt.Errorf("conversation not found")
	}
	return conv, nil
}

func (s *Service) ListConversations(userID int64, limit int) ([]Conversation, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.ListConversationsByUser(userID, limit)
}

func (s *Service) SendMessage(userID int64, convID int64, message string) (*AIMessageOutput, error) {
	// Verify conversation belongs to user
	conv, err := s.repo.GetConversationByID(convID)
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	if conv.UserID != userID {
		return nil, fmt.Errorf("conversation not found")
	}

	// Save user message
	if _, err := s.repo.CreateMessage(convID, "user", message); err != nil {
		return nil, fmt.Errorf("save user message: %w", err)
	}

	// Get history (last 10 messages)
	history, err := s.repo.GetMessagesByConversation(convID, 10)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	// Build AI request
	aiHistory := make([]AIMsg, len(history))
	for i, msg := range history {
		aiHistory[i] = AIMsg{Role: msg.Role, Content: msg.Content}
	}

	aiReq := &AIRequest{
		UserID:         userID,
		ConversationID: convID,
		Scene:          conv.Scene,
		Message:        message,
		History:        aiHistory,
	}

	// Call AI service
	output, err := s.aiClient.Chat(aiReq)
	if err != nil {
		return nil, fmt.Errorf("ai service: %w", err)
	}

	// Save assistant message (store as JSON)
	contentBytes, _ := json.Marshal(output)
	if _, err := s.repo.CreateMessage(convID, "assistant", string(contentBytes)); err != nil {
		return nil, fmt.Errorf("save assistant message: %w", err)
	}

	// Update conversation title if first message
	if len(history) == 0 {
		title := message
		if len(title) > 50 {
			title = title[:50]
		}
		_ = s.repo.UpdateConversationTitle(convID, title)
	}

	return output, nil
}

func (s *Service) GetMessages(convID int64, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.GetMessagesByConversation(convID, limit)
}

func (s *Service) SaveVocabulary(userID int64, vietnamese, chineseText, pronunciation string) (*Vocabulary, error) {
	return s.repo.CreateVocabulary(userID, vietnamese, chineseText, pronunciation)
}

func (s *Service) ListVocabulary(userID int64, limit int) ([]Vocabulary, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.repo.ListVocabularyByUser(userID, limit)
}