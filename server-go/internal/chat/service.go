package chat

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/xinchao/server-go/internal/membership"
	"github.com/xinchao/server-go/internal/memory"
	"github.com/xinchao/server-go/internal/settings"
	"github.com/xinchao/server-go/internal/stats"
)

var ErrMessageLimitExceeded = errors.New("daily message limit exceeded")

type Service struct {
	repo         *Repository
	aiClient     *AIClient
	statsSvc     *stats.Service
	membership   *membership.Service
	memorySvc    *memory.Service
	settingsRepo *settings.Repository
	knowledgeSvc KnowledgeSearcher
}

type KnowledgeSearcher interface {
	Search(query string, userID int64, limit int) ([]KnowledgeSearchResult, error)
}

type KnowledgeSearchResult struct {
	Content  string
	Score    float64
	SourceID int64
}

func NewService(repo *Repository, aiClient *AIClient, statsSvc *stats.Service, membershipSvc *membership.Service, memorySvc *memory.Service, settingsRepo *settings.Repository) *Service {
	return &Service{repo: repo, aiClient: aiClient, statsSvc: statsSvc, membership: membershipSvc, memorySvc: memorySvc, settingsRepo: settingsRepo}
}

func (s *Service) SetKnowledgeSearcher(ks KnowledgeSearcher) {
	s.knowledgeSvc = ks
}

// buildLLMConfig loads user LLM settings and returns a config if any field is set.
func (s *Service) buildLLMConfig(userID int64) *LLMConfig {
	if s.settingsRepo == nil {
		return nil
	}
	us, err := s.settingsRepo.GetByUserID(userID)
	if err != nil || us == nil {
		return nil
	}
	if us.APIKey == "" && us.BaseURL == "" && us.Model == "" {
		return nil
	}
	return &LLMConfig{
		APIKey:  us.APIKey,
		BaseURL: us.BaseURL,
		Model:   us.Model,
	}
}

func (s *Service) CreateConversation(userID int64, scene, targetLanguage string) (*Conversation, error) {
	conv, err := s.repo.CreateConversation(userID, scene, targetLanguage)
	if err != nil {
		return nil, err
	}
	_ = s.statsSvc.RecordConversation(userID)
	return conv, nil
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
	// Check message limit
	if s.membership != nil {
		canSend, err := s.membership.CheckMessageLimit(userID)
		if err != nil {
			return nil, fmt.Errorf("check message limit: %w", err)
		}
		if !canSend {
			return nil, ErrMessageLimitExceeded
		}
	}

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
		TargetLanguage: conv.TargetLanguage,
		Message:        message,
		History:        aiHistory,
	}

	// Inject learning profile
	if s.memorySvc != nil {
		profile, _ := s.memorySvc.GetProfile(userID)
		if profile != nil && (profile.Summary != "" || profile.Weaknesses != "") {
			aiReq.LearningProfile = &LearningProfile{
				Summary:    profile.Summary,
				Strengths:  profile.Strengths,
				Weaknesses: profile.Weaknesses,
			}
		}
	}

	// Inject user LLM settings
	if llmCfg := s.buildLLMConfig(userID); llmCfg != nil {
		aiReq.LLMConfig = llmCfg
	}

	// Inject RAG context from knowledge base
	if s.knowledgeSvc != nil {
		results, err := s.knowledgeSvc.Search(message, userID, 3)
		if err == nil && len(results) > 0 {
			ragChunks := make([]RAGChunk, len(results))
			for i, r := range results {
				ragChunks[i] = RAGChunk{Content: r.Content, Score: r.Score, SourceID: r.SourceID}
			}
			aiReq.RAGContext = ragChunks
		}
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

	// Record stats and membership usage
	_ = s.statsSvc.RecordMessage(userID)
	if s.membership != nil {
		_ = s.membership.RecordMessage(userID)
	}

	// Auto-save correction to vocabulary
	if output.Correction != nil {
		_, _ = s.repo.CreateVocabulary(userID, output.Correction.Corrected, output.Correction.Original, "")
		_ = s.statsSvc.RecordVocabulary(userID)
	}

	// Periodic memory update
	if s.memorySvc != nil {
		totalMsgs, _ := s.statsSvc.GetTotalMessageCount(userID)
		if totalMsgs > 0 && totalMsgs%20 == 0 {
			go s.memorySvc.TriggerUpdate(userID, convID)
		}
	}

	return output, nil
}

func (s *Service) SendMessageStream(userID int64, convID int64, message string, onChunk func(StreamChunk)) (*AIMessageOutput, error) {
	if s.membership != nil {
		canSend, err := s.membership.CheckMessageLimit(userID)
		if err != nil {
			return nil, fmt.Errorf("check message limit: %w", err)
		}
		if !canSend {
			return nil, ErrMessageLimitExceeded
		}
	}

	conv, err := s.repo.GetConversationByID(convID)
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	if conv.UserID != userID {
		return nil, fmt.Errorf("conversation not found")
	}

	if _, err := s.repo.CreateMessage(convID, "user", message); err != nil {
		return nil, fmt.Errorf("save user message: %w", err)
	}

	history, err := s.repo.GetMessagesByConversation(convID, 10)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	aiHistory := make([]AIMsg, len(history))
	for i, msg := range history {
		aiHistory[i] = AIMsg{Role: msg.Role, Content: msg.Content}
	}

	aiReq := &AIRequest{
		UserID:         userID,
		ConversationID: convID,
		Scene:          conv.Scene,
		TargetLanguage: conv.TargetLanguage,
		Message:        message,
		History:        aiHistory,
	}

	// Inject learning profile
	if s.memorySvc != nil {
		profile, _ := s.memorySvc.GetProfile(userID)
		if profile != nil && (profile.Summary != "" || profile.Weaknesses != "") {
			aiReq.LearningProfile = &LearningProfile{
				Summary:    profile.Summary,
				Strengths:  profile.Strengths,
				Weaknesses: profile.Weaknesses,
			}
		}
	}

	// Inject user LLM settings
	if llmCfg := s.buildLLMConfig(userID); llmCfg != nil {
		aiReq.LLMConfig = llmCfg
	}

	// Inject RAG context from knowledge base
	if s.knowledgeSvc != nil {
		results, err := s.knowledgeSvc.Search(message, userID, 3)
		if err == nil && len(results) > 0 {
			ragChunks := make([]RAGChunk, len(results))
			for i, r := range results {
				ragChunks[i] = RAGChunk{Content: r.Content, Score: r.Score, SourceID: r.SourceID}
			}
			aiReq.RAGContext = ragChunks
		}
	}

	ch, err := s.aiClient.ChatStream(aiReq)
	if err != nil {
		return nil, fmt.Errorf("ai stream: %w", err)
	}

	var output *AIMessageOutput
	for chunk := range ch {
		onChunk(chunk)
		if chunk.Type == "done" && chunk.FullResponse != nil {
			output = chunk.FullResponse
		}
	}

	if output == nil {
		return nil, fmt.Errorf("no response from AI")
	}

	contentBytes, _ := json.Marshal(output)
	if _, err := s.repo.CreateMessage(convID, "assistant", string(contentBytes)); err != nil {
		return nil, fmt.Errorf("save assistant message: %w", err)
	}

	if len(history) == 0 {
		title := message
		if len(title) > 50 {
			title = title[:50]
		}
		_ = s.repo.UpdateConversationTitle(convID, title)
	}

	_ = s.statsSvc.RecordMessage(userID)
	if s.membership != nil {
		_ = s.membership.RecordMessage(userID)
	}

	// Auto-save correction to vocabulary
	if output.Correction != nil {
		_, _ = s.repo.CreateVocabulary(userID, output.Correction.Corrected, output.Correction.Original, "")
		_ = s.statsSvc.RecordVocabulary(userID)
	}

	// Periodic memory update
	if s.memorySvc != nil {
		totalMsgs, _ := s.statsSvc.GetTotalMessageCount(userID)
		if totalMsgs > 0 && totalMsgs%20 == 0 {
			go s.memorySvc.TriggerUpdate(userID, convID)
		}
	}

	return output, nil
}

func (s *Service) GetMessages(convID int64, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.repo.GetMessagesByConversation(convID, limit)
}

func (s *Service) SaveVocabulary(userID int64, vietnamese, japanese, english, chineseText, pronunciation, pronunciationJA, pronunciationEN, furigana, pinyin string) (*Vocabulary, error) {
	vocab, err := s.repo.CreateVocabularyFull(userID, vietnamese, japanese, english, chineseText, pronunciation, pronunciationJA, pronunciationEN, furigana, pinyin)
	if err != nil {
		return nil, err
	}
	_ = s.statsSvc.RecordVocabulary(userID)
	return vocab, nil
}

func (s *Service) ListVocabulary(userID int64, limit int) ([]Vocabulary, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.repo.ListVocabularyByUser(userID, limit)
}

func (s *Service) DeleteVocabulary(userID, vocabularyID int64) (bool, error) {
	return s.repo.DeleteVocabulary(userID, vocabularyID)
}
