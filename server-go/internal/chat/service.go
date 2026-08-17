package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/xinchao/server-go/internal/gamification"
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
	// gamificationSvc is optional; when set, chat events (send message, save
	// vocabulary) fire gamification actions so daily tasks and achievements
	// actually progress.
	gamificationSvc *gamification.Service
	// memoryUpdating tracks which users currently have an in-flight background
	// memory-profile update, so we don't spawn overlapping goroutines when
	// multiple messages for the same user cross the %20 threshold concurrently.
	memoryUpdating sync.Map // userID (int64) -> *struct{}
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

// SetGamificationService attaches the gamification service so chat events
// (sending messages, saving vocabulary corrections, creating conversations)
// feed into the daily-task and achievement system.
func (s *Service) SetGamificationService(g *gamification.Service) {
	s.gamificationSvc = g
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
	// Fire the gamification action so the "start_conversation" daily task and
	// the "first_conversation" achievement can trigger.
	if s.gamificationSvc != nil {
		_, _, _, _ = s.gamificationSvc.RecordAction(userID, "create_conversation")
	}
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

	// Save the user message first — this must succeed before we do any other
	// work, so do it up front rather than after launching expensive goroutines.
	if _, err := s.repo.CreateMessage(convID, "user", message); err != nil {
		return nil, fmt.Errorf("save user message: %w", err)
	}

	// The learning profile, user LLM settings, and RAG knowledge search depend
	// only on userID and message — both known now — and are independent of the
	// history fetch below. Start them in parallel so the RAG embedding HTTP
	// call (typically the slowest leg, 200-500ms) overlaps with the DB
	// round-trip instead of adding its full latency on top.
	var (
		profile   *memory.LearningProfile
		ragChunks []RAGChunk
		profileWg sync.WaitGroup
		ragWg     sync.WaitGroup
	)
	if s.memorySvc != nil {
		profileWg.Add(1)
		go func() {
			defer profileWg.Done()
			p, _ := s.memorySvc.GetProfile(userID)
			if p != nil && (p.Summary != "" || p.Weaknesses != "") {
				profile = p
			}
		}()
	}
	if s.knowledgeSvc != nil {
		ragWg.Add(1)
		go func() {
			defer ragWg.Done()
			results, err := s.knowledgeSvc.Search(message, userID, 3)
			if err == nil && len(results) > 0 {
				ragChunks = make([]RAGChunk, len(results))
				for i, r := range results {
					ragChunks[i] = RAGChunk{Content: r.Content, Score: r.Score, SourceID: r.SourceID}
				}
			}
		}()
	}
	// buildLLMConfig is a quick DB lookup — result is ready by the time we
	// wait on the two heavier lookups below.
	llmCfgCh := make(chan *LLMConfig, 1)
	go func() { llmCfgCh <- s.buildLLMConfig(userID) }()

	// Fetch history in parallel with the context lookups above.
	type msgResult struct {
		history []Message
		err     error
	}
	msgCh := make(chan msgResult, 1)
	go func() {
		h, err := s.repo.GetMessagesByConversation(convID, 10)
		msgCh <- msgResult{history: h, err: err}
	}()

	mr := <-msgCh
	if mr.err != nil {
		return nil, fmt.Errorf("get history: %w", mr.err)
	}
	history := mr.history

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

	// Wait for the three context lookups (profile, LLM config, RAG) to finish.
	// By starting them before the DB round-trips above, the embedding HTTP call
	// runs concurrently with CreateMessage + GetMessagesByConversation.
	profileWg.Wait()
	ragWg.Wait()
	llmCfg := <-llmCfgCh

	if profile != nil {
		aiReq.LearningProfile = &LearningProfile{
			Summary:    profile.Summary,
			Strengths:  profile.Strengths,
			Weaknesses: profile.Weaknesses,
		}
	}

	if llmCfg != nil {
		aiReq.LLMConfig = llmCfg
	}

	if len(ragChunks) > 0 {
		aiReq.RAGContext = ragChunks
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

	// Fire the gamification action for sending a message. This drives the
	// "send_messages" daily task and, via the async achievement re-check inside
	// RecordAction, the message_100 / message_500 badges.
	if s.gamificationSvc != nil {
		_, _, _, _ = s.gamificationSvc.RecordAction(ctx.userID, "send_message")
	}

	// Update conversation title if first message
	if len(ctx.history) == 0 {
		title := ctx.message
		if len(title) > 50 {
			title = title[:50]
		}
		_ = s.repo.UpdateConversationTitle(ctx.convID, title)
	}

	// Record stats and membership usage. When the response also produced a
	// vocabulary correction we bump message_count and vocabulary_count in a
	// single round-trip rather than two separate upserts on the same
	// (user_id, stat_date) row.
	if output.Correction != nil {
		_ = s.statsSvc.BatchRecordDailyStats(ctx.userID, []stats.FieldIncrement{
			{Field: "message_count", Value: 1},
			{Field: "vocabulary_count", Value: 1},
		})
	} else {
		_ = s.statsSvc.RecordMessage(ctx.userID)
	}
	if s.membership != nil && !ctx.counted {
		_ = s.membership.RecordMessage(ctx.userID)
	}

	// Auto-save correction to vocabulary
	if output.Correction != nil {
		_, _ = s.repo.CreateVocabulary(ctx.userID, output.Correction.Corrected, output.Correction.Original, "")
		// Maintain the all-time cumulative counter on the subscription row.
		_ = s.membership.IncrementCumulative(ctx.userID, "total_vocab_all")
		// Fire the gamification action for saving a vocabulary word. This
		// drives the "learn_vocabulary" daily task and the vocabulary_collector
		// achievement.
		if s.gamificationSvc != nil {
			_, _, _, _ = s.gamificationSvc.RecordAction(ctx.userID, "save_vocabulary")
		}
	}

	// Periodic memory update — guard against overlapping goroutines for the
	// same user (e.g. concurrent streams both crossing the %20 threshold).
	if s.memorySvc != nil {
		totalMsgs, _ := s.statsSvc.GetTotalMessageCount(ctx.userID)
		if totalMsgs > 0 && totalMsgs%20 == 0 {
			if _, loaded := s.memoryUpdating.LoadOrStore(ctx.userID, &struct{}{}); !loaded {
				go func() {
					defer s.memoryUpdating.Delete(ctx.userID)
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
	// Manual vocabulary saves also feed the gamification pipeline so the
	// "learn_vocabulary" daily task and vocabulary_collector badge progress.
	if s.gamificationSvc != nil {
		_, _, _, _ = s.gamificationSvc.RecordAction(userID, "save_vocabulary")
	}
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
