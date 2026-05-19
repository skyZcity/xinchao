package user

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

func (h *Handler) GetProfile(c *gin.Context) {
	userID := c.GetInt64("userID")
	u, err := h.repo.GetByID(userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "user not found")
		return
	}
	response.Success(c, gin.H{
		"id":       u.ID,
		"email":    u.Email,
		"nickname": u.Nickname,
		"avatar":   u.Avatar,
	})
}

type UpdateProfileRequest struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt64("userID")
	u, err := h.repo.GetByID(userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "user not found")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if req.Nickname != "" {
		u.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		u.Avatar = req.Avatar
	}

	if err := h.repo.Update(u); err != nil {
		response.Error(c, http.StatusInternalServerError, "update failed")
		return
	}

	response.Success(c, gin.H{
		"id":       u.ID,
		"email":    u.Email,
		"nickname": u.Nickname,
		"avatar":   u.Avatar,
	})
}