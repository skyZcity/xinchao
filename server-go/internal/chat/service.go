package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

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
	// Maintain the all-time cumulative counter on the subscription row so
	// total-stats lookups stay O(1) instead of SUM over learning_stats.
	_ = s.membership.IncrementCumulative(userID, "total_convs_all")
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

// sendContext holds everything SendMessage/SendMessageStream have in common
// except the actual AI invocation.
type sendContext struct {
	userID   int64
	convID   int64
	message  string
	conv     *Conversation
	history  []Message
	aiReq    *AIRequest
	output   *AIMessageOutput
	// counted reports whether the membership message count was already
	// incremented during validateAndPrepare (atomic check-and-increment).
	// When set, recordSideEffects skips the separate RecordMessage call.
	counted bool
}

// validateAndPrepare checks membership limits, ownership, saves the user message,
// fetches history, and builds the AI request. It returns a sendContext ready
// for either a streaming or non-streaming AI call.
func (s *Service) validateAndPrepare(userID int64, convID int64, message string) (*sendContext, error) {
	// Atomically check the daily limit and increment the count in one DB
	// round-trip. Doing this before the (expensive) AI call fails fast for
	// users at their limit and saves a query vs. check-then-increment.
	if s.membership != nil {
		allowed, err := s.membership.AllowAndRecordMessage(userID)
		if err != nil {
			return nil, fmt.Errorf("check message limit: %w", err)
		}
		if !allowed {
			return nil, ErrMessageLimitExceeded
		}
		// Mark that the count was already incremented so recordSideEffects
		// doesn't double-count on the success path.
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

	return &sendContext{
		userID:  userID,
		convID:  convID,
		message: message,
		conv:    conv,
		history: history,
		aiReq:   aiReq,
		counted: s.membership != nil,
	}, nil
}

// recordSideEffects persists the assistant response and updates stats,
// vocabulary, conversation title, and learning memory. Called after a
// successful AI response in both send paths.
func (s *Service) recordSideEffects(ctx *sendContext) error {
	output := ctx.output

	contentBytes, _ := json.Marshal(output)
	if _, err := s.repo.CreateMessage(ctx.convID, "assistant", string(contentBytes)); err != nil {
		return fmt.Errorf("save assistant message: %w", err)
	}

	// Update conversation title if first message
	if len(ctx.history) == 0 {
		title := ctx.message
		if len(title) > 50 {
			title = title[:50]
		}
		_ = s.repo.UpdateConversationTitle(ctx.convID, title)
	}

	// Record stats and membership usage
	_ = s.statsSvc.RecordMessage(ctx.userID)
	if s.membership != nil && !ctx.counted {
		_ = s.membership.RecordMessage(ctx.userID)
	}

	// Auto-save correction to vocabulary
	if output.Correction != nil {
		_, _ = s.repo.CreateVocabulary(ctx.userID, output.Correction.Corrected, output.Correction.Original, "")
		_ = s.statsSvc.RecordVocabulary(ctx.userID)
		// Maintain the all-time cumulative counter on the subscription row.
		_ = s.membership.IncrementCumulative(ctx.userID, "total_vocab_all")
	}

	// Periodic memory update
	if s.memorySvc != nil {
		totalMsgs, _ := s.statsSvc.GetTotalMessageCount(ctx.userID)
		if totalMsgs > 0 && totalMsgs%20 == 0 {
			go func() {
				// Recover from panics so a bad memory-update can't crash the
				// whole server process from a background goroutine.
				defer func() {
					if r := recover(); r != nil {
						log.Printf("memory update panic (userID=%d, conv=%d): %v", ctx.userID, ctx.convID, r)
					}
				}()
				_ = s.memorySvc.TriggerUpdate(ctx.userID, ctx.convID)
			}()
		}
	}

	return nil
}

func (s *Service) SendMessage(userID int64, convID int64, message string, reqCtx context.Context) (*AIMessageOutput, error) {
	ctx, err := s.validateAndPrepare(userID, convID, message)
	if err != nil {
		return nil, err
	}

	output, err := s.aiClient.Chat(ctx.aiReq, reqCtx)
	if err != nil {
		return nil, fmt.Errorf("ai service: %w", err)
	}
	ctx.output = output

	if err := s.recordSideEffects(ctx); err != nil {
		return nil, err
	}
	return output, nil
}

func (s *Service) SendMessageStream(userID int64, convID int64, message string, onChunk func(StreamChunk), streamCtx context.Context) (*AIMessageOutput, error) {
	ctx, err := s.validateAndPrepare(userID, convID, message)
	if err != nil {
		return nil, err
	}

	ch, err := s.aiClient.ChatStream(ctx.aiReq, streamCtx)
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
	ctx.output = output

	if err := s.recordSideEffects(ctx); err != nil {
		return nil, err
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
