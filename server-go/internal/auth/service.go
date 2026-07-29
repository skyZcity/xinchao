package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/xinchao/server-go/internal/user"
	"github.com/xinchao/server-go/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	usernamePattern       = regexp.MustCompile(`^[A-Za-z0-9_]{4,32}$`)
	ErrInvalidUsername    = errors.New("username must be 4-32 letters, numbers, or underscores")
	ErrInvalidPassword    = errors.New("password must be 8-72 characters")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrIdentityConflict   = errors.New("identity already belongs to another user")
)

type Service struct {
	userRepo       *user.Repository
	jwtSecret      string
	googleClientID string
	wechatAppID    string
	wechatSecret   string
	httpClient     *http.Client
}

func NewService(userRepo *user.Repository, jwtSecret, googleClientID, wechatAppID, wechatSecret string) *Service {
	return &Service{
		userRepo:       userRepo,
		jwtSecret:      jwtSecret,
		googleClientID: googleClientID,
		wechatAppID:    wechatAppID,
		wechatSecret:   wechatSecret,
		httpClient:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Service) LoginOrCreateByEmail(email string) (string, *user.User, error) {
	u, err := s.userRepo.GetByEmail(email)
	if err == nil {
		token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
		if err != nil {
			return "", nil, fmt.Errorf("generate token: %w", err)
		}
		return token, u, nil
	}
	u, err = s.userRepo.CreateByEmail(email)
	if err != nil {
		return "", nil, fmt.Errorf("create user: %w", err)
	}
	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, u, nil
}

func (s *Service) LoginByGoogle(googleID, email string) (string, *user.User, error) {
	u, err := s.userRepo.GetByGoogleID(googleID)
	if err == nil {
		token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
		if err != nil {
			return "", nil, fmt.Errorf("generate token: %w", err)
		}
		return token, u, nil
	}
	u, err = s.userRepo.CreateByGoogle(googleID, email)
	if err != nil {
		return "", nil, fmt.Errorf("create user: %w", err)
	}
	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, u, nil
}

type wechatSessionResp struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (s *Service) exchangeWechatCode(code string) (string, error) {
	if s.wechatAppID == "" || s.wechatSecret == "" {
		return "", errors.New("wechat login is not configured")
	}
	query := url.Values{
		"appid":      {s.wechatAppID},
		"secret":     {s.wechatSecret},
		"js_code":    {code},
		"grant_type": {"authorization_code"},
	}
	resp, err := s.httpClient.Get("https://api.weixin.qq.com/sns/jscode2session?" + query.Encode())
	if err != nil {
		return "", fmt.Errorf("call wechat api: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("wechat api returned status %d", resp.StatusCode)
	}

	var session wechatSessionResp
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return "", fmt.Errorf("decode wechat response: %w", err)
	}
	if session.ErrCode != 0 || session.OpenID == "" {
		return "", fmt.Errorf("wechat error: %s (code: %d)", session.ErrMsg, session.ErrCode)
	}
	return session.OpenID, nil
}

func (s *Service) LoginByWechat(code string) (string, *user.User, error) {
	openID, err := s.exchangeWechatCode(code)
	if err != nil {
		return "", nil, err
	}
	u, err := s.userRepo.GetByWechatID(openID)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, err
		}
		u, err = s.userRepo.CreateByWechat(openID, "微信用户", "")
		if err != nil {
			return "", nil, fmt.Errorf("create wechat user: %w", err)
		}
	}

	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, u, nil
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return ErrInvalidUsername
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return ErrInvalidPassword
	}
	return nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func (s *Service) Register(username, password string) (string, *user.User, error) {
	if err := validateUsername(username); err != nil {
		return "", nil, err
	}
	if err := validatePassword(password); err != nil {
		return "", nil, err
	}
	if _, err := s.userRepo.GetByUsername(username); err == nil {
		return "", nil, ErrIdentityConflict
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil, err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return "", nil, fmt.Errorf("hash password: %w", err)
	}
	u, err := s.userRepo.CreateByUsername(username, passwordHash, username)
	if err != nil {
		return "", nil, fmt.Errorf("create account: %w", err)
	}
	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	return token, u, err
}

func (s *Service) LoginByUsername(username, password string) (string, *user.User, error) {
	u, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", nil, ErrInvalidCredentials
	}
	token, err := jwt.GenerateToken(s.jwtSecret, u.ID)
	if err != nil {
		return "", nil, fmt.Errorf("generate token: %w", err)
	}
	return token, u, nil
}

func (s *Service) BindAccount(userID int64, username, password string) error {
	if err := validateUsername(username); err != nil {
		return err
	}
	if err := validatePassword(password); err != nil {
		return err
	}
	current, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}
	if current.Username != nil {
		return ErrIdentityConflict
	}
	if _, err := s.userRepo.GetByUsername(username); err == nil {
		return ErrIdentityConflict
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return s.userRepo.BindAccount(userID, username, passwordHash)
}

func (s *Service) BindWechat(userID int64, code string) error {
	openID, err := s.exchangeWechatCode(code)
	if err != nil {
		return err
	}
	if existing, err := s.userRepo.GetByWechatID(openID); err == nil {
		if existing.ID != userID {
			return ErrIdentityConflict
		}
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return s.userRepo.BindWechat(userID, openID)
}
