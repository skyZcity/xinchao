package auth

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	verifyCodeTTL  = 5 * time.Minute
	verifyLimitTTL = 60 * time.Second
	verifyCodeLen  = 6
)

type VerifyService struct {
	rdb     *redis.Client
	smtpCfg SMTPConfig
}

type SMTPConfig = struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func NewVerifyService(rdb *redis.Client, smtpCfg SMTPConfig) *VerifyService {
	return &VerifyService{rdb: rdb, smtpCfg: smtpCfg}
}

func sanitizeEmail(email string) string {
	// Remove any CR/LF characters to prevent header injection
	email = strings.ReplaceAll(email, "\r", "")
	email = strings.ReplaceAll(email, "\n", "")
	return strings.TrimSpace(email)
}

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (s *VerifyService) SendCode(ctx context.Context, email string) error {
	if !isValidEmail(email) {
		return fmt.Errorf("invalid email format")
	}

	sanitizedEmail := sanitizeEmail(email)

	// Atomic rate limit check using SET NX
	limitKey := fmt.Sprintf("verify_limit:%s", sanitizedEmail)
	ok, err := s.rdb.SetNX(ctx, limitKey, "1", verifyLimitTTL).Result()
	if err != nil {
		return fmt.Errorf("check limit: %w", err)
	}
	if !ok {
		return fmt.Errorf("please wait before requesting another code")
	}

	code := generateCode(verifyCodeLen)
	fmt.Printf("Generated code for %s: %s\n", sanitizedEmail, code) // Log for debugging

	// Send email first (if SMTP configured)
	if s.smtpCfg.Host != "" {
		if err := s.sendEmail(sanitizedEmail, code); err != nil {
			s.rdb.Del(ctx, limitKey) // Clean up rate limit on failure
			return fmt.Errorf("send email: %w", err)
		}
	}

	// Store code only after successful send
	codeKey := fmt.Sprintf("verify:%s", sanitizedEmail)
	if err := s.rdb.Set(ctx, codeKey, code, verifyCodeTTL).Err(); err != nil {
		return fmt.Errorf("store code: %w", err)
	}

	return nil
}

func (s *VerifyService) VerifyCode(ctx context.Context, email, code string) (bool, error) {
	sanitizedEmail := sanitizeEmail(email)
	codeKey := fmt.Sprintf("verify:%s", sanitizedEmail)
	attemptKey := fmt.Sprintf("verify_attempts:%s", sanitizedEmail)

	// Check attempt count
	attempts, _ := s.rdb.Get(ctx, attemptKey).Int()
	if attempts >= 5 {
		s.rdb.Del(ctx, codeKey, attemptKey)
		return false, nil
	}

	stored, err := s.rdb.Get(ctx, codeKey).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("get code: %w", err)
	}
	if stored != code {
		s.rdb.Incr(ctx, attemptKey)
		s.rdb.Expire(ctx, attemptKey, verifyCodeTTL)
		return false, nil
	}
	s.rdb.Del(ctx, codeKey, attemptKey)
	return true, nil
}

func generateCode(length int) string {
	digits := make([]byte, length)
	for i := range digits {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		digits[i] = byte('0' + n.Int64())
	}
	return string(digits)
}

func (s *VerifyService) sendEmail(to, code string) error {
	to = sanitizeEmail(to)
	subject := "XinChao 验证码"
	body := fmt.Sprintf("您的验证码是：%s\n\n验证码 5 分钟内有效。", code)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.smtpCfg.From, to, subject, body)

	addr := fmt.Sprintf("%s:%d", s.smtpCfg.Host, s.smtpCfg.Port)
	auth := smtp.PlainAuth("", s.smtpCfg.Username, s.smtpCfg.Password, s.smtpCfg.Host)

	type result struct {
		err error
	}
	done := make(chan result, 1)
	go func() {
		done <- result{err: smtp.SendMail(addr, auth, s.smtpCfg.From, []string{to}, []byte(msg))}
	}()

	select {
	case r := <-done:
		return r.err
	case <-time.After(15 * time.Second):
		return fmt.Errorf("smtp send timed out")
	}
}
