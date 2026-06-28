package chat

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type CreateConversationRequest struct {
	Scene string `json:"scene" binding:"required,oneof=travel dining business daily dating study"`
}

type SendMessageRequest struct {
	ConversationID int64  `json:"conversation_id" binding:"required"`
	Message         string `json:"message" binding:"required,max=1000"`
}

type SaveVocabularyRequest struct {
	Vietnamese    string `json:"vietnamese" binding:"required"`
	ChineseText   string `json:"chinese_text" binding:"required"`
	Pronunciation string `json:"pronunciation"`
}

func (h *Handler) CreateConversation(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request: scene must be one of travel, dining, business, daily, dating, study")
		return
	}

	conv, err := h.service.CreateConversation(userID, req.Scene)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "create failed")
		return
	}

	response.Success(c, gin.H{
		"id":    conv.ID,
		"scene": conv.Scene,
		"title": conv.Title,
	})
}

func (h *Handler) SendMessage(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	output, err := h.service.SendMessage(userID, req.ConversationID, req.Message)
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

	conv, err := h.service.GetConversation(id, userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "conversation not found")
		return
	}

	messages, err := h.service.GetMessages(id, 50)
	if err != nil {
		messages = []Message{}
	}

	response.Success(c, gin.H{
		"id":       conv.ID,
		"scene":    conv.Scene,
		"title":    conv.Title,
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

	vocab, err := h.service.SaveVocabulary(userID, req.Vietnamese, req.ChineseText, req.Pronunciation)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "save failed")
		return
	}

	response.Success(c, gin.H{
		"id":           vocab.ID,
		"vietnamese":   vocab.Vietnamese,
		"chinese_text": vocab.ChineseText,
		"pronunciation": vocab.Pronunciation,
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