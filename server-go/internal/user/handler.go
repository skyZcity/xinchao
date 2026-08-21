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
		"id":                 u.ID,
		"email":              StringValue(u.Email),
		"username":           StringValue(u.Username),
		"nickname":           u.Nickname,
		"avatar":             u.Avatar,
		"preferred_language": u.PreferredLanguage,
		"has_account":        u.Username != nil,
		"has_wechat":         u.WechatID != nil,
	})
}

// SearchByUsername handles GET /api/user/search?username=xxx — returns a
// user's public profile (id, username, nickname) so the social UI can resolve
// a username to an addressee_id for friend requests.
func (h *Handler) SearchByUsername(c *gin.Context) {
	q := c.Query("username")
	if q == "" {
		response.BadRequest(c, "username 为必填项")
		return
	}
	u, err := h.repo.GetByUsername(q)
	if err != nil {
		response.Error(c, http.StatusNotFound, "用户不存在")
		return
	}
	response.Success(c, gin.H{
		"id":       u.ID,
		"username": StringValue(u.Username),
		"nickname": u.Nickname,
	})
}

type UpdateProfileRequest struct {
	Nickname          string `json:"nickname"`
	Avatar            string `json:"avatar"`
	PreferredLanguage string `json:"preferred_language"`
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
	if req.PreferredLanguage != "" {
		if req.PreferredLanguage != "vi" && req.PreferredLanguage != "ja" && req.PreferredLanguage != "en" {
			response.BadRequest(c, "preferred_language must be vi, ja, or en")
			return
		}
		u.PreferredLanguage = req.PreferredLanguage
	}

	if err := h.repo.Update(u); err != nil {
		response.Error(c, http.StatusInternalServerError, "update failed")
		return
	}

	response.Success(c, gin.H{
		"id":                 u.ID,
		"email":              StringValue(u.Email),
		"username":           StringValue(u.Username),
		"nickname":           u.Nickname,
		"avatar":             u.Avatar,
		"preferred_language": u.PreferredLanguage,
		"has_account":        u.Username != nil,
		"has_wechat":         u.WechatID != nil,
	})
}
