package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	service        *Service
	verifySvc      *VerifyService
	googleClientID string
}

func NewHandler(service *Service, verifySvc *VerifyService, googleClientID string) *Handler {
	return &Handler{
		service:        service,
		verifySvc:      verifySvc,
		googleClientID: googleClientID,
	}
}

type SendVerifyCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type EmailLoginRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

type GoogleLoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  struct {
		ID       int64  `json:"id"`
		Email    string `json:"email"`
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
	} `json:"user"`
}

func (h *Handler) SendVerifyCode(c *gin.Context) {
	var req SendVerifyCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid email format")
		return
	}

	if err := h.verifySvc.SendCode(c.Request.Context(), req.Email); err != nil {
		response.Error(c, http.StatusTooManyRequests, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "验证码已发送"})
}

func (h *Handler) LoginByEmail(c *gin.Context) {
	var req EmailLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid email or code format")
		return
	}

	ok, err := h.verifySvc.VerifyCode(c.Request.Context(), req.Email, req.Code)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "verify code failed")
		return
	}
	if !ok {
		response.Error(c, http.StatusUnauthorized, "invalid or expired verification code")
		return
	}

	token, u, err := h.service.LoginOrCreateByEmail(req.Email)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "login failed")
		return
	}

	resp := LoginResponse{Token: token}
	resp.User.ID = u.ID
	resp.User.Email = u.Email
	resp.User.Nickname = u.Nickname
	resp.User.Avatar = u.Avatar
	response.Success(c, resp)
}

func (h *Handler) LoginByGoogle(c *gin.Context) {
	var req GoogleLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "id_token is required")
		return
	}

	googleID, email, err := h.verifyGoogleToken(req.IDToken)
	if err != nil {
		response.Unauthorized(c, "invalid google token")
		return
	}

	token, u, err := h.service.LoginByGoogle(googleID, email)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "login failed")
		return
	}

	resp := LoginResponse{Token: token}
	resp.User.ID = u.ID
	resp.User.Email = u.Email
	resp.User.Nickname = u.Nickname
	resp.User.Avatar = u.Avatar
	response.Success(c, resp)
}

func (h *Handler) verifyGoogleToken(idToken string) (googleID, email string, err error) {
	url := fmt.Sprintf("https://oauth2.googleapis.com/tokeninfo?id_token=%s", idToken)
	resp, err := http.Get(url)
	if err != nil {
		return "", "", fmt.Errorf("verify google token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("google token verification failed: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("read google response: %w", err)
	}

	var data struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Aud   string `json:"aud"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", "", fmt.Errorf("parse google response: %w", err)
	}

	if data.Aud != h.googleClientID && h.googleClientID != "" {
		return "", "", fmt.Errorf("token audience mismatch")
	}

	return data.Sub, data.Email, nil
}
