package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/xinchao/server-go/internal/auth"
	"github.com/xinchao/server-go/internal/chat"
	"github.com/xinchao/server-go/internal/config"
	"github.com/xinchao/server-go/internal/course"
	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/knowledge"
	"github.com/xinchao/server-go/internal/membership"
	"github.com/xinchao/server-go/internal/memory"
	"github.com/xinchao/server-go/internal/middleware"
	"github.com/xinchao/server-go/internal/pronunciation"
	"github.com/xinchao/server-go/internal/settings"
	"github.com/xinchao/server-go/internal/stats"
	"github.com/xinchao/server-go/internal/user"
	"github.com/xinchao/server-go/internal/ws"
	"github.com/xinchao/server-go/pkg/response"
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

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(middleware.CORS())

	// Repositories
	userRepo := user.NewRepository(db)
	chatRepo := chat.NewRepository(db)
	statsRepo := stats.NewRepository(db)
	membershipRepo := membership.NewRepository(db)
	memoryRepo := memory.NewRepository(db)
	settingsRepo := settings.NewRepository(db)

	// Services
	authService := auth.NewService(userRepo, cfg.JWT.Secret, cfg.Google.ClientID)
	aiClient := chat.NewAIClient(cfg.AI.BaseURL)
	statsService := stats.NewService(statsRepo)
	membershipService := membership.NewService(
		membershipRepo,
		cfg.Stripe.SecretKey,
		cfg.Stripe.ProPriceID,
		cfg.Stripe.WebhookSecret,
	)
	memoryService := memory.NewService(memoryRepo, cfg.AI.BaseURL)
	memoryService.SetChatProvider(&chatMessageAdapter{repo: chatRepo})
	knowledgeService := knowledge.NewService(knowledge.NewRepository(db), cfg.AI.BaseURL)
	gamificationRepo := gamification.NewRepository(db)
	gamificationService := gamification.NewService(gamificationRepo)
	chatService := chat.NewService(chatRepo, aiClient, statsService, membershipService, memoryService, settingsRepo)
	chatService.SetKnowledgeSearcher(&knowledgeAdapter{svc: knowledgeService})

	verifySvc := auth.NewVerifyService(rdb, auth.SMTPConfig{
		Host:     cfg.SMTP.Host,
		Port:     cfg.SMTP.Port,
		Username: cfg.SMTP.Username,
		Password: cfg.SMTP.Password,
		From:     cfg.SMTP.From,
	})

	// Handlers
	authHandler := auth.NewHandler(authService, verifySvc, cfg.Google.ClientID)
	userHandler := user.NewHandler(userRepo)
	chatHandler := chat.NewHandler(chatService)
	statsHandler := stats.NewHandler(statsService)
	membershipHandler := membership.NewHandler(membershipService)
	settingsHandler := settings.NewHandler(settingsRepo)
	knowledgeHandler := knowledge.NewHandler(knowledgeService, cfg.AI.BaseURL)
	pronunciationHandler := pronunciation.NewHandler(cfg.AI.BaseURL)
	gamificationHandler := gamification.NewHandler(gamificationService)
	courseHandler := course.NewHandler(cfg.AI.BaseURL)

	// Rate limited auth routes
	authLimiter := middleware.NewRateLimiter(10, time.Minute)
	authGroup := r.Group("/api/auth")
	authGroup.Use(authLimiter.Middleware())
	{
		authGroup.POST("/login", authHandler.LoginByEmail)
		authGroup.POST("/google", authHandler.LoginByGoogle)
		authGroup.POST("/verify", authHandler.SendVerifyCode)
	}

	// Stripe webhook (public, signature verified)
	r.POST("/api/membership/webhook", membershipHandler.StripeWebhook)

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.Auth(cfg.JWT.Secret))
	{
		api.GET("/user/profile", userHandler.GetProfile)
		api.PUT("/user/profile", userHandler.UpdateProfile)

		// Chat routes
		api.POST("/chat/session", chatHandler.CreateConversation)
		api.POST("/chat/send", chatHandler.SendMessage)
		api.GET("/chat/conversation/:id", chatHandler.GetConversation)
		api.GET("/chat/conversations", chatHandler.ListConversations)

		// Vocabulary routes
		api.POST("/vocabulary", chatHandler.SaveVocabulary)
		api.GET("/vocabulary", chatHandler.ListVocabulary)

		// Stats routes
		api.GET("/stats/summary", statsHandler.GetSummary)
		api.GET("/stats/daily", statsHandler.GetDailyStats)

		// Membership routes
		api.GET("/membership", membershipHandler.GetMembership)
		api.POST("/membership/checkout", membershipHandler.CreateCheckout)

		// LLM settings routes
		api.GET("/settings/llm", settingsHandler.GetLLMSettings)
		api.PUT("/settings/llm", settingsHandler.UpdateLLMSettings)

		// Memory profile
		api.GET("/memory/profile", func(c *gin.Context) {
			userID := c.GetInt64("userID")
			profile, err := memoryService.GetProfile(userID)
			if err != nil {
				response.Error(c, http.StatusInternalServerError, "get profile failed")
				return
			}
			response.Success(c, profile)
		})

		// Knowledge base routes
		api.POST("/knowledge/sources", knowledgeHandler.CreateSource)
		api.GET("/knowledge/sources", knowledgeHandler.ListSources)
		api.GET("/knowledge/sources/:id", knowledgeHandler.GetSource)
		api.DELETE("/knowledge/sources/:id", knowledgeHandler.DeleteSource)
		api.POST("/knowledge/import", knowledgeHandler.ImportContent)
		api.POST("/knowledge/import-pdf", knowledgeHandler.ImportFromPDF)
		api.POST("/knowledge/import-url", knowledgeHandler.ImportFromURL)
		api.POST("/knowledge/search", knowledgeHandler.Search)
		api.GET("/knowledge/stats", knowledgeHandler.GetStats)

		// Pronunciation routes
		api.POST("/pronunciation/score", pronunciationHandler.Score)
		api.POST("/pronunciation/evaluate", pronunciationHandler.Evaluate)

		// Gamification routes
		api.GET("/gamification/tasks", gamificationHandler.GetDailyTasks)
		api.GET("/gamification/achievements", gamificationHandler.GetAchievements)
		api.GET("/gamification/points", gamificationHandler.GetPoints)

		// Course routes
		api.POST("/course/generate", courseHandler.Generate)
	}

	// Socket.IO
	socketServer := ws.NewServer()
	wsHandler := ws.NewHandler(chatService, cfg.JWT.Secret)
	wsHandler.Register(socketServer)
	r.GET(cfg.Socket.Path, ws.GinAdapter(socketServer))
	r.POST(cfg.Socket.Path, ws.GinAdapter(socketServer))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("start server: %v", err)
	}
}

type knowledgeAdapter struct {
	svc *knowledge.Service
}

func (a *knowledgeAdapter) Search(query string, userID int64, limit int) ([]chat.KnowledgeSearchResult, error) {
	results, err := a.svc.Search(query, userID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]chat.KnowledgeSearchResult, len(results))
	for i, r := range results {
		out[i] = chat.KnowledgeSearchResult{
			Content:  r.Content,
			Score:    r.Score,
			SourceID: r.SourceID,
		}
	}
	return out, nil
}

type chatMessageAdapter struct {
	repo *chat.Repository
}

func (a *chatMessageAdapter) GetMessagesByConversation(convID int64, limit int) ([]memory.ChatMessage, error) {
	msgs, err := a.repo.GetMessagesByConversation(convID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]memory.ChatMessage, len(msgs))
	for i, m := range msgs {
		out[i] = memory.ChatMessage{Role: m.Role, Content: m.Content}
	}
	return out, nil
}