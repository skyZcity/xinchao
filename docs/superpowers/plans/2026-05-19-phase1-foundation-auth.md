# Phase 1: Foundation & Auth Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Set up project scaffolding, database, Go auth service, and Vue frontend with landing page and login — achieving end-to-end user registration/login flow.

**Architecture:** Three-service monorepo: Vue 3 SPA (web/), Go API (server-go/), Python AI (ai-service/). Go serves as the API gateway handling auth, user, and chat. Vue SPA talks to Go via HTTPS. Python AI service is deferred to Phase 2.

**Tech Stack:** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router | Go + Gin + GORM + JWT + Redis | PostgreSQL | Docker Compose

---

## File Structure

```
xinchao/
├── web/
│   ├── src/
│   │   ├── api/
│   │   │   ├── index.ts              # Axios instance + interceptors
│   │   │   ├── auth.ts               # Auth API calls
│   │   │   └── user.ts               # User API calls
│   │   ├── assets/
│   │   │   └── styles/
│   │   │       └── index.css          # Global styles + Element Plus overrides
│   │   ├── components/
│   │   │   └── AppHeader.vue          # Global header nav
│   │   ├── hooks/
│   │   │   └── useAuth.ts             # Auth composable
│   │   ├── layouts/
│   │   │   └── DefaultLayout.vue      # Main layout with header
│   │   ├── router/
│   │   │   └── index.ts               # Vue Router config
│   │   ├── stores/
│   │   │   └── user.ts                # User store (Pinia)
│   │   ├── views/
│   │   │   ├── Home.vue               # Landing page
│   │   │   ├── Login.vue              # Login/register page
│   │   │   └── Profile.vue            # User profile (placeholder)
│   │   ├── App.vue
│   │   └── main.ts
│   ├── index.html
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── tsconfig.app.json
│   ├── tsconfig.node.json
│   ├── env.d.ts
│   └── package.json
├── server-go/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go                # Entry point
│   ├── internal/
│   │   ├── auth/
│   │   │   ├── handler.go             # Auth HTTP handlers
│   │   │   ├── service.go             # Auth business logic
│   │   │   └── service_test.go        # Auth tests
│   │   ├── user/
│   │   │   ├── handler.go             # User HTTP handlers
│   │   │   ├── model.go               # User GORM model
│   │   │   ├── repository.go          # User DB operations
│   │   │   └── repository_test.go     # User repo tests
│   │   ├── middleware/
│   │   │   ├── auth.go                # JWT middleware
│   │   │   ├── cors.go                # CORS middleware
│   │   │   └── ratelimit.go           # Rate limiting
│   │   └── config/
│   │       └── config.go              # Config loading
│   ├── pkg/
│   │   ├── jwt/
│   │   │   ├── jwt.go                 # JWT sign/verify
│   │   │   └── jwt_test.go            # JWT tests
│   │   └── response/
│   │       └── response.go            # Unified API response
│   ├── configs/
│   │   └── config.yaml                # App config
│   ├── migrations/
│   │   └── 001_init.sql               # Initial DB schema
│   ├── go.mod
│   └── go.sum
├── ai-service/
│   ├── app/
│   │   └── __init__.py
│   ├── main.py                        # FastAPI entry (placeholder)
│   └── requirements.txt
├── docker-compose.yml
├── .gitignore
└── 需求-开发进度文档.md
```

---

## Task 1: Git Init & .gitignore

**Files:**
- Create: `.gitignore`

- [ ] **Step 1: Create .gitignore**

```gitignore
# Dependencies
node_modules/
vendor/

# Build output
web/dist/
server-go/bin/
ai-service/__pycache__/
ai-service/.venv/
*.pyc

# Environment
.env
.env.local
.env.*.local

# IDE
.idea/
.vscode/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Logs
*.log

# Docker
postgres-data/
redis-data/

# Temp
*.tmp
```

- [ ] **Step 2: Create initial directories**

```bash
mkdir -p web server-go/cmd/server server-go/internal/{auth,user,middleware,config} server-go/pkg/{jwt,response} server-go/configs server-go/migrations ai-service/app
```

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "chore: init project structure with .gitignore"
```

---

## Task 2: Docker Compose & PostgreSQL Schema

**Files:**
- Create: `docker-compose.yml`
- Create: `server-go/migrations/001_init.sql`

- [ ] **Step 1: Create docker-compose.yml**

```yaml
version: "3.8"

services:
  postgres:
    image: postgres:16-alpine
    container_name: xinchao-postgres
    environment:
      POSTGRES_USER: xinchao
      POSTGRES_PASSWORD: xinchao123
      POSTGRES_DB: xinchao
    ports:
      - "5432:5432"
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - ./server-go/migrations/001_init.sql:/docker-entrypoint-initdb.d/001_init.sql

  redis:
    image: redis:7-alpine
    container_name: xinchao-redis
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data

volumes:
  postgres-data:
  redis-data:
```

- [ ] **Step 2: Create database migration**

```sql
-- 001_init.sql

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    nickname TEXT DEFAULT '',
    avatar TEXT DEFAULT '',
    google_id TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE conversations (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    title TEXT DEFAULT '',
    scene TEXT NOT NULL DEFAULT 'daily',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE messages (
    id BIGSERIAL PRIMARY KEY,
    conversation_id BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('user', 'assistant', 'system')),
    content TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE vocabulary (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    vietnamese TEXT NOT NULL,
    chinese_text TEXT NOT NULL,
    pronunciation TEXT DEFAULT '',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    plan TEXT NOT NULL DEFAULT 'free' CHECK (plan IN ('free', 'pro')),
    expired_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE INDEX idx_conversations_user_id ON conversations(user_id);
CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX idx_vocabulary_user_id ON vocabulary(user_id);
CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
```

- [ ] **Step 3: Start Docker services and verify**

```bash
docker compose up -d
docker compose exec postgres psql -U xinchao -d xinchao -c "\dt"
```

Expected: 5 tables listed (users, conversations, messages, vocabulary, subscriptions)

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml server-go/migrations/
git commit -m "feat: add docker-compose and initial database schema"
```

---

## Task 3: Go Module & Config

**Files:**
- Create: `server-go/go.mod`
- Create: `server-go/configs/config.yaml`
- Create: `server-go/internal/config/config.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd server-go && go mod init github.com/xinchao/server-go
```

- [ ] **Step 2: Create config.yaml**

```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 5432
  user: xinchao
  password: xinchao123
  dbname: xinchao
  sslmode: disable

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

jwt:
  secret: "xinchao-jwt-secret-change-in-production"
  expire_hours: 72

google:
  client_id: ""
  client_secret: ""
```

- [ ] **Step 3: Create config.go**

```go
package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	Google   GoogleConfig   `yaml:"google"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode)
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpireHours int    `yaml:"expire_hours"`
}

type GoogleConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}
	return &cfg, nil
}
```

- [ ] **Step 4: Install dependencies**

```bash
cd server-go && go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/postgres github.com/golang-jwt/jwt/v5 gopkg.in/yaml.v3 github.com/redis/go-redis/v9 github.com/google/uuid
```

- [ ] **Step 5: Commit**

```bash
git add server-go/
git commit -m "feat: init Go module with config loading"
```

---

## Task 4: Go Unified Response & JWT Package

**Files:**
- Create: `server-go/pkg/response/response.go`
- Create: `server-go/pkg/jwt/jwt.go`
- Create: `server-go/pkg/jwt/jwt_test.go`

- [ ] **Step 1: Create unified API response**

```go
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, httpStatus int, message string) {
	c.JSON(httpStatus, Response{
		Code:    httpStatus,
		Message: message,
	})
}

func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:    http.StatusUnauthorized,
		Message: message,
	})
}

func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Code:    http.StatusBadRequest,
		Message: message,
	})
}
```

- [ ] **Step 2: Write JWT test first**

```go
package jwt

import (
	"testing"
)

func TestGenerateAndParse(t *testing.T) {
	secret := "test-secret"
	userID := int64(42)

	token, err := GenerateToken(secret, userID)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("GenerateToken returned empty token")
	}

	claims, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.UserID != userID {
		t.Fatalf("expected UserID %d, got %d", userID, claims.UserID)
	}
}

func TestParseTokenInvalid(t *testing.T) {
	secret := "test-secret"
	_, err := ParseToken(secret, "invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token, got nil")
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	token, _ := GenerateToken("secret-a", 1)
	_, err := ParseToken("secret-b", token)
	if err == nil {
		t.Fatal("expected error for wrong secret, got nil")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

```bash
cd server-go && go test ./pkg/jwt/ -v
```

Expected: compilation error — `GenerateToken` and `ParseToken` not defined

- [ ] **Step 4: Write JWT implementation**

```go
package jwt

import (
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64 `json:"user_id"`
	gojwt.RegisteredClaims
}

func GenerateToken(secret string, userID int64) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: gojwt.RegisteredClaims{
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
			IssuedAt:  gojwt.NewNumericDate(time.Now()),
		},
	}
	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseToken(secret string, tokenString string) (*Claims, error) {
	token, err := gojwt.ParseWithClaims(tokenString, &Claims{}, func(token *gojwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*gojwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	return claims, nil
}
```

- [ ] **Step 5: Run test to verify it passes**

```bash
cd server-go && go test ./pkg/jwt/ -v
```

Expected: 3 tests PASS

- [ ] **Step 6: Commit**

```bash
git add server-go/pkg/
git commit -m "feat: add unified response and JWT package with tests"
```

---

## Task 5: Go User Model & Repository

**Files:**
- Create: `server-go/internal/user/model.go`
- Create: `server-go/internal/user/repository.go`
- Create: `server-go/internal/user/repository_test.go`

- [ ] **Step 1: Create User model**

```go
package user

import "time"

type User struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Nickname  string    `gorm:"default:''" json:"nickname"`
	Avatar    string    `gorm:"default:''" json:"avatar"`
	GoogleID  string    `gorm:"default:''" json:"google_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}
```

- [ ] **Step 2: Write repository test first**

```go
package user

import (
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost port=5432 user=xinchao password=xinchao123 dbname=xinchao sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("cannot connect to test database: %v", err)
	}
	db.AutoMigrate(&User{})
	return db
}

func TestCreateAndGetByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	email := "test_create@example.com"
	u, err := repo.CreateByEmail(email)
	if err != nil {
		t.Fatalf("CreateByEmail failed: %v", err)
	}
	if u.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if u.Email != email {
		t.Fatalf("expected email %s, got %s", email, u.Email)
	}

	found, err := repo.GetByEmail(email)
	if err != nil {
		t.Fatalf("GetByEmail failed: %v", err)
	}
	if found.ID != u.ID {
		t.Fatalf("expected ID %d, got %d", u.ID, found.ID)
	}

	// Cleanup
	db.Delete(u)
}

func TestCreateByGoogle(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	googleID := "google-test-123"
	email := "test_google@example.com"
	u, err := repo.CreateByGoogle(googleID, email)
	if err != nil {
		t.Fatalf("CreateByGoogle failed: %v", err)
	}
	if u.GoogleID != googleID {
		t.Fatalf("expected GoogleID %s, got %s", googleID, u.GoogleID)
	}

	found, err := repo.GetByGoogleID(googleID)
	if err != nil {
		t.Fatalf("GetByGoogleID failed: %v", err)
	}
	if found.ID != u.ID {
		t.Fatalf("expected ID %d, got %d", u.ID, found.ID)
	}

	// Cleanup
	db.Delete(u)
}

func TestGetByEmailNotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	_, err := repo.GetByEmail("nonexistent@example.com")
	if err == nil {
		t.Fatal("expected error for nonexistent email")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

```bash
cd server-go && go test ./internal/user/ -v
```

Expected: compilation error — `NewRepository` not defined

- [ ] **Step 4: Write repository implementation**

```go
package user

import (
	"fmt"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateByEmail(email string) (*User, error) {
	u := &User{Email: email}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by email: %w", err)
	}
	return u, nil
}

func (r *Repository) CreateByGoogle(googleID, email string) (*User, error) {
	u := &User{GoogleID: googleID, Email: email}
	if err := r.db.Create(u).Error; err != nil {
		return nil, fmt.Errorf("create user by google: %w", err)
	}
	return u, nil
}

func (r *Repository) GetByEmail(email string) (*User, error) {
	var u User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

func (r *Repository) GetByGoogleID(googleID string) (*User, error) {
	var u User
	if err := r.db.Where("google_id = ?", googleID).First(&u).Error; err != nil {
		return nil, fmt.Errorf("get user by google id: %w", err)
	}
	return &u, nil
}

func (r *Repository) GetByID(id int64) (*User, error) {
	var u User
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &u, nil
}

func (r *Repository) Update(u *User) error {
	return r.db.Save(u).Error
}
```

- [ ] **Step 5: Run tests**

```bash
cd server-go && go test ./internal/user/ -v
```

Expected: 3 tests PASS

- [ ] **Step 6: Commit**

```bash
git add server-go/internal/user/
git commit -m "feat: add user model and repository with tests"
```

---

## Task 6: Go Auth Service

**Files:**
- Create: `server-go/internal/auth/service.go`
- Create: `server-go/internal/auth/service_test.go`

- [ ] **Step 1: Write auth service test**

```go
package auth

import (
	"testing"

	"github.com/xinchao/server-go/internal/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupAuthTest(t *testing.T) (*Service, *gorm.DB) {
	dsn := "host=localhost port=5432 user=xinchao password=xinchao123 dbname=xinchao sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("cannot connect to test database: %v", err)
	}
	db.AutoMigrate(&user.User{})
	repo := user.NewRepository(db)
	svc := NewService(repo, "test-jwt-secret", "")
	return svc, db
}

func TestLoginOrCreateByEmail(t *testing.T) {
	svc, db := setupAuthTest(t)
	email := "auth_test@example.com"

	// First login creates user
	token, u, err := svc.LoginOrCreateByEmail(email)
	if err != nil {
		t.Fatalf("LoginOrCreateByEmail failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if u.Email != email {
		t.Fatalf("expected email %s, got %s", email, u.Email)
	}

	// Second login returns same user
	token2, u2, err := svc.LoginOrCreateByEmail(email)
	if err != nil {
		t.Fatalf("second LoginOrCreateByEmail failed: %v", err)
	}
	if u2.ID != u.ID {
		t.Fatalf("expected same user ID, got %d vs %d", u.ID, u2.ID)
	}

	// Cleanup
	db.Delete(u)
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd server-go && go test ./internal/auth/ -v
```

Expected: compilation error

- [ ] **Step 3: Write auth service implementation**

```go
package auth

import (
	"fmt"

	"github.com/xinchao/server-go/internal/user"
	"github.com/xinchao/server-go/pkg/jwt"
)

type Service struct {
	userRepo      *user.Repository
	jwtSecret     string
	googleClientID string
}

func NewService(userRepo *user.Repository, jwtSecret, googleClientID string) *Service {
	return &Service{
		userRepo:      userRepo,
		jwtSecret:     jwtSecret,
		googleClientID: googleClientID,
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
```

- [ ] **Step 4: Run tests**

```bash
cd server-go && go test ./internal/auth/ -v
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add server-go/internal/auth/
git commit -m "feat: add auth service with email and google login"
```

---

## Task 7: Go Middleware (CORS, Auth, Rate Limit)

**Files:**
- Create: `server-go/internal/middleware/cors.go`
- Create: `server-go/internal/middleware/auth.go`
- Create: `server-go/internal/middleware/ratelimit.go`

- [ ] **Step 1: Create CORS middleware**

```go
package middleware

import (
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 2: Create Auth middleware**

```go
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/jwt"
	"github.com/xinchao/server-go/pkg/response"
)

func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "missing authorization header")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "invalid authorization format")
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(jwtSecret, parts[1])
		if err != nil {
			response.Unauthorized(c, "invalid or expired token")
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}
```

- [ ] **Step 3: Create rate limit middleware**

```go
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

type visitor struct {
	count    int
	expiry   time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    int
	window   time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		limit:    limit,
		window:   window,
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) cleanup() {
	for {
		time.Sleep(time.Minute)
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Now().After(v.expiry) {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		rl.mu.Lock()
		v, exists := rl.visitors[ip]
		if !exists || time.Now().After(v.expiry) {
			rl.visitors[ip] = &visitor{
				count:  1,
				expiry: time.Now().Add(rl.window),
			}
			rl.mu.Unlock()
			c.Next()
			return
		}
		v.count++
		if v.count > rl.limit {
			rl.mu.Unlock()
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}
		rl.mu.Unlock()
		c.Next()
	}
}
```

- [ ] **Step 4: Commit**

```bash
git add server-go/internal/middleware/
git commit -m "feat: add CORS, auth, and rate limit middleware"
```

---

## Task 8: Go Auth & User Handlers

**Files:**
- Create: `server-go/internal/auth/handler.go`
- Create: `server-go/internal/user/handler.go`

- [ ] **Step 1: Create auth handler**

```go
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
	googleClientID string
}

func NewHandler(service *Service, googleClientID string) *Handler {
	return &Handler{
		service:        service,
		googleClientID: googleClientID,
	}
}

type EmailLoginRequest struct {
	Email string `json:"email" binding:"required,email"`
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

func (h *Handler) LoginByEmail(c *gin.Context) {
	var req EmailLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid email format")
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
```

- [ ] **Step 2: Create user handler**

```go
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
```

- [ ] **Step 3: Commit**

```bash
git add server-go/internal/auth/handler.go server-go/internal/user/handler.go
git commit -m "feat: add auth and user HTTP handlers"
```

---

## Task 9: Go Main Entry & Router

**Files:**
- Create: `server-go/cmd/server/main.go`

- [ ] **Step 1: Create main.go**

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/xinchao/server-go/internal/auth"
	"github.com/xinchao/server-go/internal/config"
	"github.com/xinchao/server-go/internal/middleware"
	"github.com/xinchao/server-go/internal/user"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := gorm.Open(gormpostgres.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	_ = rdb

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(middleware.CORS())

	// Repositories
	userRepo := user.NewRepository(db)

	// Services
	authService := auth.NewService(userRepo, cfg.JWT.Secret, cfg.Google.ClientID)

	// Handlers
	authHandler := auth.NewHandler(authService, cfg.Google.ClientID)
	userHandler := user.NewHandler(userRepo)

	// Public routes
	authGroup := r.Group("/api/auth")
	{
		authGroup.POST("/login", authHandler.LoginByEmail)
		authGroup.POST("/google", authHandler.LoginByGoogle)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.Auth(cfg.JWT.Secret))
	{
		api.GET("/user/profile", userHandler.GetProfile)
		api.PUT("/user/profile", userHandler.UpdateProfile)
	}

	// Rate limited auth routes
	authLimiter := middleware.NewRateLimiter(10, time.Minute)
	r.Use(authLimiter.Middleware())

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
```

- [ ] **Step 2: Build and verify compilation**

```bash
cd server-go && go build ./cmd/server/
```

Expected: compiles without error, produces `server` binary

- [ ] **Step 3: Commit**

```bash
git add server-go/cmd/
git commit -m "feat: add Go server entry point with router setup"
```

---

## Task 10: Vue 3 Project Scaffold

**Files:**
- Create: `web/` (via create-vite)

- [ ] **Step 1: Scaffold Vue project**

```bash
cd /Volumes/out4mac/sources2/zimujun-diy/xinchao && npm create vite@latest web -- --template vue-ts
```

- [ ] **Step 2: Install dependencies**

```bash
cd web && npm install && npm install element-plus @element-plus/icons-vue pinia vue-router@4 @tanstack/vue-query axios
```

- [ ] **Step 3: Install dev dependencies**

```bash
cd web && npm install -D unplugin-auto-import unplugin-vue-components @types/node
```

- [ ] **Step 4: Update vite.config.ts**

```typescript
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import { resolve } from 'path'

export default defineConfig({
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver()],
      imports: ['vue', 'vue-router', 'pinia'],
      dts: 'src/auto-imports.d.ts',
    }),
    Components({
      resolvers: [ElementPlusResolver()],
      dts: 'src/components.d.ts',
    }),
  ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
      },
    },
  },
})
```

- [ ] **Step 5: Verify dev server starts**

```bash
cd web && npm run dev
```

Expected: server starts on http://localhost:3000

- [ ] **Step 6: Commit**

```bash
git add web/
git commit -m "feat: scaffold Vue 3 project with Element Plus, Pinia, Router"
```

---

## Task 11: Vue App Setup (main.ts, Router, Stores)

**Files:**
- Modify: `web/src/main.ts`
- Create: `web/src/router/index.ts`
- Create: `web/src/stores/user.ts`
- Modify: `web/src/App.vue`

- [ ] **Step 1: Update main.ts**

```typescript
import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { VueQueryPlugin } from '@tanstack/vue-query'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import router from './router'
import './assets/styles/index.css'

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.use(VueQueryPlugin)
app.use(ElementPlus)
app.mount('#app')
```

- [ ] **Step 2: Create router**

```typescript
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'Home',
      component: () => import('@/views/Home.vue'),
    },
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue'),
    },
    {
      path: '/scenes',
      name: 'Scenes',
      component: () => import('@/views/Scenes.vue'),
    },
    {
      path: '/chat/:id',
      name: 'Chat',
      component: () => import('@/views/Chat.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/vocabulary',
      name: 'Vocabulary',
      component: () => import('@/views/Vocabulary.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/stats',
      name: 'Stats',
      component: () => import('@/views/Stats.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/membership',
      name: 'Membership',
      component: () => import('@/views/Membership.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/profile',
      name: 'Profile',
      component: () => import('@/views/Profile.vue'),
      meta: { requiresAuth: true },
    },
  ],
})

router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  if (to.meta.requiresAuth && !token) {
    return { name: 'Login', query: { redirect: to.fullPath } }
  }
})

export default router
```

- [ ] **Step 3: Create user store**

```typescript
import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface UserInfo {
  id: number
  email: string
  nickname: string
  avatar: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(null)

  function setToken(t: string) {
    token.value = t
    localStorage.setItem('token', t)
  }

  function setUserInfo(info: UserInfo) {
    userInfo.value = info
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
  }

  const isLoggedIn = () => !!token.value

  return { token, userInfo, setToken, setUserInfo, logout, isLoggedIn }
})
```

- [ ] **Step 4: Create global styles**

```css
/* web/src/assets/styles/index.css */

:root {
  --color-primary: #10B981;
  --color-primary-light: #34D399;
  --color-primary-dark: #059669;
  --color-bg: #F9FAFB;
  --color-text: #111827;
  --color-text-secondary: #6B7280;
  --color-border: #E5E7EB;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
  background-color: var(--color-bg);
  color: var(--color-text);
}

:root {
  --el-color-primary: #10B981;
  --el-color-primary-light-3: #34D399;
  --el-color-primary-light-5: #6EE7B7;
  --el-color-primary-light-7: #A7F3D0;
  --el-color-primary-light-9: #D1FAE5;
  --el-color-primary-dark-2: #059669;
}
```

- [ ] **Step 5: Create placeholder views**

Create minimal placeholder Vue files for each route so the router doesn't break:

- `web/src/views/Home.vue` — `<template><div>Home</div></template>`
- `web/src/views/Login.vue` — `<template><div>Login</div></template>`
- `web/src/views/Scenes.vue` — `<template><div>Scenes</div></template>`
- `web/src/views/Chat.vue` — `<template><div>Chat</div></template>`
- `web/src/views/Vocabulary.vue` — `<template><div>Vocabulary</div></template>`
- `web/src/views/Stats.vue` — `<template><div>Stats</div></template>`
- `web/src/views/Membership.vue` — `<template><div>Membership</div></template>`
- `web/src/views/Profile.vue` — `<template><div>Profile</div></template>`

Each placeholder:

```vue
<template>
  <div>PageName</div>
</template>
```

- [ ] **Step 6: Update App.vue**

```vue
<template>
  <router-view />
</template>
```

- [ ] **Step 7: Verify app runs**

```bash
cd web && npm run dev
```

Expected: App loads on http://localhost:3000, navigation works

- [ ] **Step 8: Commit**

```bash
git add web/src/
git commit -m "feat: set up Vue router, Pinia store, and global styles"
```

---

## Task 12: Vue API Layer

**Files:**
- Create: `web/src/api/index.ts`
- Create: `web/src/api/auth.ts`
- Create: `web/src/api/user.ts`
- Create: `web/src/hooks/useAuth.ts`

- [ ] **Step 1: Create Axios instance**

```typescript
// web/src/api/index.ts
import axios from 'axios'
import { useUserStore } from '@/stores/user'
import router from '@/router'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

api.interceptors.request.use((config) => {
  const store = useUserStore()
  if (store.token) {
    config.headers.Authorization = `Bearer ${store.token}`
  }
  return config
})

api.interceptors.response.use(
  (response) => response.data,
  (error) => {
    if (error.response?.status === 401) {
      const store = useUserStore()
      store.logout()
      router.push('/login')
    }
    return Promise.reject(error)
  }
)

export default api
```

- [ ] **Step 2: Create auth API**

```typescript
// web/src/api/auth.ts
import api from './index'

export interface LoginResponse {
  token: string
  user: {
    id: number
    email: string
    nickname: string
    avatar: string
  }
}

export function loginByEmail(email: string) {
  return api.post<any, { code: number; data: LoginResponse }>('/auth/login', { email })
}

export function loginByGoogle(idToken: string) {
  return api.post<any, { code: number; data: LoginResponse }>('/auth/google', { id_token: idToken })
}
```

- [ ] **Step 3: Create user API**

```typescript
// web/src/api/user.ts
import api from './index'

export interface UserProfile {
  id: number
  email: string
  nickname: string
  avatar: string
}

export function getProfile() {
  return api.get<any, { code: number; data: UserProfile }>('/user/profile')
}

export function updateProfile(data: { nickname?: string; avatar?: string }) {
  return api.put<any, { code: number; data: UserProfile }>('/user/profile', data)
}
```

- [ ] **Step 4: Create useAuth composable**

```typescript
// web/src/hooks/useAuth.ts
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { loginByEmail, loginByGoogle } from '@/api/auth'
import { getProfile } from '@/api/user'

export function useAuth() {
  const router = useRouter()
  const userStore = useUserStore()

  async function emailLogin(email: string) {
    const res = await loginByEmail(email)
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    const redirect = (router.currentRoute.value.query.redirect as string) || '/scenes'
    router.push(redirect)
  }

  async function googleLogin(idToken: string) {
    const res = await loginByGoogle(idToken)
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    const redirect = (router.currentRoute.value.query.redirect as string) || '/scenes'
    router.push(redirect)
  }

  async function fetchProfile() {
    const res = await getProfile()
    userStore.setUserInfo(res.data)
  }

  function logout() {
    userStore.logout()
    router.push('/')
  }

  return { emailLogin, googleLogin, fetchProfile, logout }
}
```

- [ ] **Step 5: Commit**

```bash
git add web/src/api/ web/src/hooks/
git commit -m "feat: add API layer with auth and user endpoints"
```

---

## Task 13: Vue Landing Page (Home.vue)

**Files:**
- Modify: `web/src/views/Home.vue`
- Create: `web/src/components/AppHeader.vue`

- [ ] **Step 1: Create AppHeader component**

```vue
<template>
  <header class="app-header">
    <div class="app-header__inner">
      <router-link to="/" class="app-header__logo">
        <span class="logo-icon">🇻🇳</span>
        <span class="logo-text">越南语陪练</span>
      </router-link>
      <nav class="app-header__nav">
        <template v-if="userStore.isLoggedIn()">
          <router-link to="/scenes">开始学习</router-link>
          <el-dropdown>
            <span class="user-dropdown">
              <el-avatar :size="32" :src="userStore.userInfo?.avatar" />
              <span>{{ userStore.userInfo?.nickname || '我' }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="$router.push('/profile')">个人中心</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/vocabulary')">生词本</el-dropdown-item>
                <el-dropdown-item @click="$router.push('/stats')">学习记录</el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        <template v-else>
          <el-button @click="$router.push('/login')">登录</el-button>
          <el-button type="primary" @click="$router.push('/login')">开始学习</el-button>
        </template>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useUserStore } from '@/stores/user'
import { useAuth } from '@/hooks/useAuth'

const userStore = useUserStore()
const { logout } = useAuth()

function handleLogout() {
  logout()
}
</script>

<style scoped>
.app-header {
  background: white;
  border-bottom: 1px solid var(--color-border);
  position: sticky;
  top: 0;
  z-index: 100;
}
.app-header__inner {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.app-header__logo {
  display: flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  color: var(--color-text);
  font-weight: 600;
  font-size: 18px;
}
.logo-icon { font-size: 24px; }
.app-header__nav {
  display: flex;
  align-items: center;
  gap: 16px;
}
.user-dropdown {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}
</style>
```

- [ ] **Step 2: Create Landing page**

```vue
<template>
  <div class="home-page">
    <AppHeader />
    <section class="hero">
      <div class="hero__content">
        <h1 class="hero__title">AI 越南语陪练</h1>
        <p class="hero__subtitle">像聊天一样学习越南语</p>
        <el-button type="primary" size="large" @click="startLearning">
          立即开始学习
        </el-button>
      </div>
    </section>

    <section class="features">
      <h2 class="section-title">为什么选择我们</h2>
      <div class="features__grid">
        <div class="feature-card" v-for="f in features" :key="f.title">
          <div class="feature-card__icon">{{ f.icon }}</div>
          <h3>{{ f.title }}</h3>
          <p>{{ f.desc }}</p>
        </div>
      </div>
    </section>

    <section class="scenes">
      <h2 class="section-title">学习场景</h2>
      <div class="scenes__grid">
        <div class="scene-card" v-for="s in scenes" :key="s.name" @click="goScene(s.key)">
          <div class="scene-card__icon">{{ s.icon }}</div>
          <h3>{{ s.name }}</h3>
        </div>
      </div>
    </section>

    <footer class="footer">
      <p>&copy; 2026 越南语陪练 — AI 让语言学习更简单</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()
const userStore = useUserStore()

const features = [
  { icon: '🤖', title: 'AI 实时陪练', desc: '24小时随时对话练习' },
  { icon: '📖', title: '中文讲解', desc: '用中文理解越南语语法' },
  { icon: '🔊', title: '发音纠错', desc: 'AI 纠正你的发音错误' },
  { icon: '🎯', title: '场景学习', desc: '旅游、商务、日常全覆盖' },
]

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游' },
  { key: 'dining', icon: '🍜', name: '点餐' },
  { key: 'business', icon: '💼', name: '商务' },
  { key: 'daily', icon: '🏠', name: '日常' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天' },
  { key: 'study', icon: '🎓', name: '留学' },
]

function startLearning() {
  if (userStore.isLoggedIn()) {
    router.push('/scenes')
  } else {
    router.push('/login')
  }
}

function goScene(key: string) {
  if (!userStore.isLoggedIn()) {
    router.push('/login')
    return
  }
  router.push('/scenes')
}
</script>

<style scoped>
.hero {
  text-align: center;
  padding: 120px 24px 80px;
  background: linear-gradient(135deg, #D1FAE5 0%, #F9FAFB 100%);
}
.hero__title {
  font-size: 48px;
  font-weight: 700;
  color: var(--color-text);
  margin-bottom: 16px;
}
.hero__subtitle {
  font-size: 20px;
  color: var(--color-text-secondary);
  margin-bottom: 40px;
}
.section-title {
  text-align: center;
  font-size: 28px;
  font-weight: 600;
  margin-bottom: 48px;
}
.features {
  max-width: 1200px;
  margin: 0 auto;
  padding: 80px 24px;
}
.features__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 32px;
}
.feature-card {
  text-align: center;
  padding: 32px 24px;
  border-radius: 16px;
  background: white;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.feature-card__icon { font-size: 40px; margin-bottom: 16px; }
.feature-card h3 { margin-bottom: 8px; }
.feature-card p { color: var(--color-text-secondary); font-size: 14px; }

.scenes {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px 80px;
}
.scenes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 24px;
}
.scene-card {
  text-align: center;
  padding: 32px 16px;
  border-radius: 16px;
  background: white;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}
.scene-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 12px rgba(0,0,0,0.12);
}
.scene-card__icon { font-size: 36px; margin-bottom: 12px; }

.footer {
  text-align: center;
  padding: 32px;
  border-top: 1px solid var(--color-border);
  color: var(--color-text-secondary);
  font-size: 14px;
}
</style>
```

- [ ] **Step 3: Verify page renders**

```bash
cd web && npm run dev
```

Open http://localhost:3000 — verify landing page with hero, features, scenes, footer

- [ ] **Step 4: Commit**

```bash
git add web/src/views/Home.vue web/src/components/AppHeader.vue
git commit -m "feat: add landing page with hero, features, and scene cards"
```

---

## Task 14: Vue Login Page

**Files:**
- Modify: `web/src/views/Login.vue`

- [ ] **Step 1: Implement Login page**

```vue
<template>
  <div class="login-page">
    <AppHeader />
    <div class="login-container">
      <el-card class="login-card" shadow="never">
        <h2 class="login-title">欢迎回来</h2>

        <el-form :model="form" @submit.prevent="handleEmailLogin" label-position="top">
          <el-form-item label="邮箱">
            <el-input
              v-model="form.email"
              placeholder="请输入邮箱"
              type="email"
              size="large"
            />
          </el-form-item>

          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              @click="handleEmailLogin"
              style="width: 100%"
            >
              登录 / 注册
            </el-button>
          </el-form-item>
        </el-form>

        <el-divider>OR</el-divider>

        <el-button
          size="large"
          style="width: 100%"
          @click="handleGoogleLogin"
        >
          <span style="margin-right: 8px">G</span>
          Google 登录
        </el-button>

        <p class="login-note">登录即代表同意服务条款和隐私政策</p>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { useAuth } from '@/hooks/useAuth'

const { emailLogin, googleLogin } = useAuth()

const form = ref({ email: '' })
const loading = ref(false)

async function handleEmailLogin() {
  if (!form.value.email) {
    ElMessage.warning('请输入邮箱')
    return
  }
  loading.value = true
  try {
    await emailLogin(form.value.email)
    ElMessage.success('登录成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || '登录失败')
  } finally {
    loading.value = false
  }
}

function handleGoogleLogin() {
  // Google OAuth will be implemented with client-side library
  // For MVP, this requires a Google Client ID from the config
  ElMessage.info('Google 登录需要配置 Client ID')
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 80px 24px;
}
.login-card {
  width: 100%;
  max-width: 420px;
  border-radius: 16px;
}
.login-title {
  text-align: center;
  margin-bottom: 32px;
  font-size: 24px;
}
.login-note {
  text-align: center;
  margin-top: 24px;
  font-size: 12px;
  color: var(--color-text-secondary);
}
</style>
```

- [ ] **Step 2: Verify page renders and form works**

```bash
cd web && npm run dev
```

Navigate to http://localhost:3000/login — verify form, buttons, layout

- [ ] **Step 3: Test end-to-end login flow**

1. Start Go server: `cd server-go && go run ./cmd/server/`
2. Start Vue dev server: `cd web && npm run dev`
3. Go to http://localhost:3000/login
4. Enter email, click login
5. Verify token is stored and redirect to /scenes

- [ ] **Step 4: Commit**

```bash
git add web/src/views/Login.vue
git commit -m "feat: add login page with email and Google login"
```

---

## Task 15: Vue Scenes Page

**Files:**
- Modify: `web/src/views/Scenes.vue`

- [ ] **Step 1: Implement Scenes page**

```vue
<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-content">
      <h1>你想学习什么场景？</h1>
      <div class="scenes-grid">
        <el-card
          v-for="scene in scenes"
          :key="scene.key"
          class="scene-card"
          shadow="hover"
          @click="selectScene(scene.key)"
        >
          <div class="scene-icon">{{ scene.icon }}</div>
          <h3>{{ scene.name }}</h3>
          <p>{{ scene.desc }}</p>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游', desc: '机场、酒店、问路' },
  { key: 'dining', icon: '🍜', name: '点餐', desc: '餐厅点单、买单' },
  { key: 'business', icon: '💼', name: '商务', desc: '会议、谈判、邮件' },
  { key: 'daily', icon: '🏠', name: '日常', desc: '购物、交通、天气' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天', desc: '交友、约会、表达' },
  { key: 'study', icon: '🎓', name: '留学', desc: '校园、论文、生活' },
]

function selectScene(key: string) {
  // Will create a conversation and redirect in Phase 2
  // For now, navigate to a placeholder chat
  router.push({ name: 'Chat', params: { id: 'new' }, query: { scene: key } })
}
</script>

<style scoped>
.scenes-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.scenes-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 60px 24px;
}
.scenes-content h1 {
  text-align: center;
  margin-bottom: 48px;
  font-size: 28px;
}
.scenes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 24px;
}
.scene-card {
  text-align: center;
  cursor: pointer;
  border-radius: 16px;
  transition: transform 0.2s;
}
.scene-card:hover {
  transform: translateY(-4px);
}
.scene-icon {
  font-size: 48px;
  margin-bottom: 12px;
}
.scene-card h3 {
  margin-bottom: 8px;
}
.scene-card p {
  color: var(--color-text-secondary);
  font-size: 14px;
}
</style>
```

- [ ] **Step 2: Verify page renders**

Navigate to http://localhost:3000/scenes — verify scene cards display correctly

- [ ] **Step 3: Commit**

```bash
git add web/src/views/Scenes.vue
git commit -m "feat: add scene selection page"
```

---

## Task 16: Python AI Service Placeholder

**Files:**
- Create: `ai-service/main.py`
- Create: `ai-service/requirements.txt`
- Create: `ai-service/app/__init__.py`

- [ ] **Step 1: Create requirements.txt**

```
fastapi==0.115.0
uvicorn==0.30.0
openai==1.50.0
langgraph==0.2.0
pydantic==2.9.0
python-dotenv==1.0.1
```

- [ ] **Step 2: Create main.py**

```python
from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

app = FastAPI(title="XinChao AI Service", version="0.1.0")

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.get("/health")
async def health():
    return {"status": "ok"}


@app.post("/api/chat")
async def chat(request: dict):
    """Placeholder — will be implemented in Phase 2."""
    return {
        "vietnamese": "Xin chào",
        "chinese": "你好",
        "pronunciation": "sin chao",
        "explanation": "用于打招呼",
        "grammar": "基础问候语",
        "next_question": "你可以试着回复：你好，很高兴见到你",
    }
```

- [ ] **Step 3: Create app/__init__.py**

Empty file.

- [ ] **Step 4: Verify AI service starts**

```bash
cd ai-service && pip install -r requirements.txt && uvicorn main:app --port 8000
```

Visit http://localhost:8000/health — expected: `{"status":"ok"}`

- [ ] **Step 5: Commit**

```bash
git add ai-service/
git commit -m "feat: add Python AI service placeholder with FastAPI"
```

---

## Task 17: Docker Compose Update & Full Stack Verification

**Files:**
- Modify: `docker-compose.yml`

- [ ] **Step 1: Update docker-compose.yml to add all services**

```yaml
version: "3.8"

services:
  postgres:
    image: postgres:16-alpine
    container_name: xinchao-postgres
    environment:
      POSTGRES_USER: xinchao
      POSTGRES_PASSWORD: xinchao123
      POSTGRES_DB: xinchao
    ports:
      - "5432:5432"
    volumes:
      - postgres-data:/var/lib/postgresql/data
      - ./server-go/migrations/001_init.sql:/docker-entrypoint-initdb.d/001_init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U xinchao"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    container_name: xinchao-redis
    ports:
      - "6379:6379"
    volumes:
      - redis-data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  postgres-data:
  redis-data:
```

- [ ] **Step 2: Restart Docker and verify**

```bash
docker compose down -v
docker compose up -d
docker compose exec postgres psql -U xinchao -d xinchao -c "\dt"
```

Expected: 5 tables

- [ ] **Step 3: Run full end-to-end verification**

1. Start Go server: `cd server-go && go run ./cmd/server/`
2. Start Vue dev server: `cd web && npm run dev`
3. Visit http://localhost:3000
4. Click "开始学习" → login page
5. Enter email → click login → redirect to /scenes
6. Select a scene → navigate to /chat/new
7. Verify header shows user info, logout works

- [ ] **Step 4: Commit**

```bash
git add docker-compose.yml
git commit -m "feat: update docker-compose with health checks"
```

---

## Task 18: Update Requirements Doc & CLAUDE.md

**Files:**
- Modify: `需求-开发进度文档.md`
- Modify: `CLAUDE.md`

- [ ] **Step 1: Update progress in requirements doc**

Mark completed items in sections 6.1 (登录系统) and section 11 (第一周) as ✅ 已完成.

- [ ] **Step 2: Update CLAUDE.md**

```markdown
# CLAUDE.md

## Project

Vietnamese AI Learning Platform (越南语 AI 陪练) — "XinChao"

## Tech Stack

- **Frontend:** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router + VueQuery
- **Backend:** Go + Gin + GORM + Redis + JWT + WebSocket
- **AI Service:** Python + FastAPI + LangGraph + OpenAI Compatible SDK
- **Database:** PostgreSQL
- **Deploy:** Docker Compose

## Project Structure

```
xinchao/
├── web/                # Vue 3 SPA frontend
├── server-go/          # Go API backend
├── ai-service/         # Python AI service
└── docker-compose.yml
```

## Development

```bash
# Start infrastructure
docker compose up -d

# Go server
cd server-go && go run ./cmd/server/

# Vue frontend
cd web && npm run dev

# Python AI service
cd ai-service && uvicorn main:app --port 8000
```

## Key Ports

- Frontend: http://localhost:3000
- Go API: http://localhost:8080
- Python AI: http://localhost:8000
- PostgreSQL: localhost:5432
- Redis: localhost:6379
```

- [ ] **Step 3: Commit**

```bash
git add CLAUDE.md 需求-开发进度文档.md
git commit -m "docs: update CLAUDE.md and progress tracking"
```
