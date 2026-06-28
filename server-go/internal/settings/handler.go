package settings

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) GetLLMSettings(c *gin.Context) {
	userID := c.GetInt64("userID")
	s, err := h.repo.GetByUserID(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "get settings failed")
		return
	}
	response.Success(c, gin.H{
		"api_key":  s.APIKey,
		"base_url": s.BaseURL,
		"model":    s.Model,
	})
}

type UpdateLLMSettingsRequest struct {
	APIKey  string `json:"api_key"`
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
}

func (h *Handler) UpdateLLMSettings(c *gin.Context) {
	userID := c.GetInt64("userID")

	var req UpdateLLMSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	s, err := h.repo.Upsert(userID, req.APIKey, req.BaseURL, req.Model)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "save settings failed")
		return
	}

	response.Success(c, gin.H{
		"api_key":  s.APIKey,
		"base_url": s.BaseURL,
		"model":    s.Model,
	})
}
