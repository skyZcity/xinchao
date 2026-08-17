package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/internal/user"
	"github.com/xinchao/server-go/pkg/response"
)

type Handler struct {
	service        *Service
	verifySvc      *VerifyService
	googleClientID string
	// httpClient is used for outbound Google token verification. A bounded
	// timeout prevents a hung Google endpoint from exhausting goroutines.
	httpClient *http.Client
}

func NewHandler(service *Service, verifySvc *VerifyService, googleClientID string) *Handler {
	return &Handler{
		service:        service,
		verifySvc:      verifySvc,
		googleClientID: googleClientID,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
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
		ID                int64  `json:"id"`
		Email             string `json:"email"`
		Username          string `json:"username"`
		Nickname          string `json:"nickname"`
		Avatar            string `json:"avatar"`
		PreferredLanguage string `json:"preferred_language"`
	} `json:"user"`
}

func newLoginResponse(token string, u *user.User) LoginResponse {
	resp := LoginResponse{Token: token}
	resp.User.ID = u.ID
	resp.User.Email = user.StringValue(u.Email)
	resp.User.Username = user.StringValue(u.Username)
	resp.User.Nickname = u.Nickname
	resp.User.Avatar = u.Avatar
	resp.User.PreferredLanguage = u.PreferredLanguage
	return resp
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

	response.Success(c, newLoginResponse(token, u))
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

	response.Success(c, newLoginResponse(token, u))
}

func (h *Handler) verifyGoogleToken(idToken string) (googleID, email string, err error) {
	url := fmt.Sprintf("https://oauth2.googleapis.com/tokeninfo?id_token=%s", idToken)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return "", "", fmt.Errorf("verify google token: %w", err)
	}
	resp, err := h.httpClient.Do(req)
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

	if data.Aud != h.googleClientID {
		return "", "", fmt.Errorf("token audience mismatch")
	}

	return data.Sub, data.Email, nil
}

type WechatLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

func (h *Handler) LoginByWechat(c *gin.Context) {
	var req WechatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "code is required")
		return
	}

	token, u, err := h.service.LoginByWechat(req.Code)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, newLoginResponse(token, u))
}

type UsernameLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Register(c *gin.Context) {
	var req UsernameLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "username and password are required")
		return
	}
	token, u, err := h.service.Register(req.Username, req.Password)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrIdentityConflict) {
			status = http.StatusConflict
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, newLoginResponse(token, u))
}

func (h *Handler) LoginByUsername(c *gin.Context) {
	var req UsernameLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "username and password are required")
		return
	}

	token, u, err := h.service.LoginByUsername(req.Username, req.Password)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.Success(c, newLoginResponse(token, u))
}

func (h *Handler) BindAccount(c *gin.Context) {
	var req UsernameLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "username and password are required")
		return
	}
	if err := h.service.BindAccount(c.GetInt64("userID"), req.Username, req.Password); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrIdentityConflict) {
			status = http.StatusConflict
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "account bound"})
}

func (h *Handler) BindWechat(c *gin.Context) {
	var req WechatLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "code is required")
		return
	}
	if err := h.service.BindWechat(c.GetInt64("userID"), req.Code); err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrIdentityConflict) {
			status = http.StatusConflict
		}
		response.Error(c, status, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "wechat bound"})
}
