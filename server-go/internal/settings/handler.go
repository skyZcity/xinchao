package settings

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func (h *Handler) GetLLMSettings(c *gin.Context) {
	userID := c.GetInt64("userID")
	s, err := h.repo.GetByUserID(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get settings failed")
		return
	}
	hasKey := s.APIKey != ""
	response.Success(c, gin.H{
		"api_key":         "",
		"has_api_key":     hasKey,
		"api_key_masked":  maskAPIKey(s.APIKey),
		"base_url":        s.BaseURL,
		"model":           s.Model,
	})
}

type UpdateLLMSettingsRequest struct {
	APIKey  string `json:"api_key" binding:"max=500"`
	BaseURL string `json:"base_url" binding:"max=500"`
	Model   string `json:"model" binding:"max=100"`
}

func (h *Handler) UpdateLLMSettings(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req UpdateLLMSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if req.BaseURL != "" {
		if !strings.HasPrefix(req.BaseURL, "http://") && !strings.HasPrefix(req.BaseURL, "https://") {
			response.BadRequest(c, "base_url must start with http:// or https://")
			return
		}
	}

	// If API key is empty, preserve the existing key.
	// If the user sends a whitespace-only value, treat it as clearing the key.
	trimmedKey := strings.TrimSpace(req.APIKey)
	if trimmedKey == "" {
		existing, err := h.repo.GetByUserID(userID)
		if err == nil && existing != nil {
			req.APIKey = existing.APIKey
		}
	} else {
		req.APIKey = trimmedKey
	}

	s, err := h.repo.Upsert(userID, req.APIKey, req.BaseURL, req.Model)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "save settings failed")
		return
	}

	hasKey := s.APIKey != ""
	response.Success(c, gin.H{
		"api_key":         "",
		"has_api_key":     hasKey,
		"api_key_masked":  maskAPIKey(s.APIKey),
		"base_url":        s.BaseURL,
		"model":           s.Model,
	})
}
