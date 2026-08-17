package chat

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/internal/scene"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateConversationRequest struct {
	Scene          string `json:"scene" binding:"required"`
	TargetLanguage string `json:"target_language" binding:"required,oneof=vi ja en"`
}

type SendMessageRequest struct {
	ConversationID int64  `json:"conversation_id" binding:"required"`
	Message        string `json:"message" binding:"required,max=1000"`
}

type SaveVocabularyRequest struct {
	Vietnamese      string `json:"vietnamese" binding:"required,max=500"`
	Japanese        string `json:"japanese" binding:"max=500"`
	English         string `json:"english" binding:"max=500"`
	ChineseText     string `json:"chinese_text" binding:"required,max=500"`
	Pronunciation   string `json:"pronunciation" binding:"max=300"`
	PronunciationJA string `json:"pronunciation_ja" binding:"max=300"`
	PronunciationEN string `json:"pronunciation_en" binding:"max=300"`
	Furigana        string `json:"furigana" binding:"max=500"`
	Pinyin          string `json:"pinyin" binding:"max=300"`
}

func (h *Handler) CreateConversation(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid scene or target_language")
		return
	}
	if _, ok := scene.Get(req.Scene); !ok {
		response.BadRequest(c, "invalid scene or target_language")
		return
	}

	conv, err := h.service.CreateConversation(userID, req.Scene, req.TargetLanguage)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "create failed")
		return
	}

	response.Success(c, gin.H{
		"id":              conv.ID,
		"scene":           conv.Scene,
		"title":           conv.Title,
		"target_language": conv.TargetLanguage,
	})
}

type StreamEvent struct {
	Type    string           `json:"type"`
	Content string           `json:"content,omitempty"`
	Data    *AIMessageOutput `json:"data,omitempty"`
	Code    string           `json:"code,omitempty"`
	Message string           `json:"message,omitempty"`
}

func writeStreamEvent(w io.Writer, event StreamEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = w.Write(append(payload, '\n'))
	return err
}

func (h *Handler) StreamMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	c.Header("Content-Type", "application/x-ndjson")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	flusher, _ := c.Writer.(http.Flusher)

	_, err := h.service.SendMessageStream(c.GetInt64("userID"), req.ConversationID, req.Message, func(chunk StreamChunk) {
		event := StreamEvent{Type: chunk.Type, Content: chunk.Content, Message: chunk.Message}
		if chunk.Type == "done" {
			event.Data = chunk.FullResponse
		}
		_ = writeStreamEvent(c.Writer, event)
		if flusher != nil {
			flusher.Flush()
		}
	}, c.Request.Context())
	if err != nil {
		code := "AI_UNAVAILABLE"
		if errors.Is(err, ErrMessageLimitExceeded) {
			code = "LIMIT_EXCEEDED"
		}
		_ = writeStreamEvent(c.Writer, StreamEvent{Type: "error", Code: code, Message: err.Error()})
		if flusher != nil {
			flusher.Flush()
		}
	}
}

func (h *Handler) SendMessage(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	output, err := h.service.SendMessage(userID, req.ConversationID, req.Message, c.Request.Context())
	if err != nil {
		if errors.Is(err, ErrMessageLimitExceeded) {
			response.Error(c, http.StatusForbidden, "daily message limit exceeded, please upgrade to pro")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, output)
}

func (h *Handler) GetConversation(c *gin.Context) {
	userID := c.GetInt64("userID")
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}

	// The conversation metadata and its messages are independent lookups — the
	// convID is known from the URL param, so fire both in parallel and wait for
	// whichever finishes last rather than paying both latencies sequentially.
	type convResult struct {
		conv *Conversation
		err  error
	}
	convCh := make(chan convResult, 1)
	go func() {
		conv, err := h.service.GetConversation(id, userID)
		convCh <- convResult{conv: conv, err: err}
	}()

	type msgResult struct {
		msgs []Message
		err  error
	}
	msgCh := make(chan msgResult, 1)
	go func() {
		msgs, err := h.service.GetMessages(id, 50)
		msgCh <- msgResult{msgs: msgs, err: err}
	}()

	cr := <-convCh
	if cr.err != nil {
		response.Error(c, http.StatusNotFound, "conversation not found")
		return
	}

	messages := []Message{}
	if mr := <-msgCh; mr.err == nil {
		messages = mr.msgs
	}

	response.Success(c, gin.H{
		"id":       cr.conv.ID,
		"scene":    cr.conv.Scene,
		"title":    cr.conv.Title,
		"messages": messages,
	})
}

func (h *Handler) ListConversations(c *gin.Context) {
	userID := c.GetInt64("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit > 100 {
		limit = 100
	}
	if limit <= 0 {
		limit = 20
	}

	convs, err := h.service.ListConversations(userID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list failed")
		return
	}

	response.Success(c, convs)
}

func (h *Handler) SaveVocabulary(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req SaveVocabularyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	vocab, err := h.service.SaveVocabulary(userID, req.Vietnamese, req.Japanese, req.English, req.ChineseText, req.Pronunciation, req.PronunciationJA, req.PronunciationEN, req.Furigana, req.Pinyin)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "save failed")
		return
	}

	response.Success(c, gin.H{
		"id":               vocab.ID,
		"vietnamese":       vocab.Vietnamese,
		"japanese":         vocab.Japanese,
		"english":          vocab.English,
		"chinese_text":     vocab.ChineseText,
		"pronunciation":    vocab.Pronunciation,
		"pronunciation_ja": vocab.PronunciationJA,
		"pronunciation_en": vocab.PronunciationEN,
		"furigana":         vocab.Furigana,
		"pinyin":           vocab.Pinyin,
	})
}

func (h *Handler) ListVocabulary(c *gin.Context) {
	userID := c.GetInt64("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if limit > 200 {
		limit = 200
	}
	if limit <= 0 {
		limit = 100
	}

	vocabs, err := h.service.ListVocabulary(userID, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "list failed")
		return
	}

	response.Success(c, vocabs)
}

func (h *Handler) DeleteVocabulary(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	deleted, err := h.service.DeleteVocabulary(c.GetInt64("userID"), id)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "delete failed")
		return
	}
	if !deleted {
		response.Error(c, http.StatusNotFound, "vocabulary not found")
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
