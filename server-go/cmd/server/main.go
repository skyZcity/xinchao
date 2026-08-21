package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"github.com/xinchao/server-go/internal/auth"
	"github.com/xinchao/server-go/internal/chat"
	"github.com/xinchao/server-go/internal/config"
	"github.com/xinchao/server-go/internal/course"
	"github.com/xinchao/server-go/internal/flashcard"
	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/grammar"
	"github.com/xinchao/server-go/internal/knowledge"
	"github.com/xinchao/server-go/internal/learn"
	"github.com/xinchao/server-go/internal/listening"
	"github.com/xinchao/server-go/internal/membership"
	"github.com/xinchao/server-go/internal/memory"
	"github.com/xinchao/server-go/internal/middleware"
	"github.com/xinchao/server-go/internal/mockexam"
	"github.com/xinchao/server-go/internal/phonetics"
	"github.com/xinchao/server-go/internal/pronunciation"
	"github.com/xinchao/server-go/internal/social"
	"github.com/xinchao/server-go/internal/scene"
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

	// Verify connectivity before proceeding so a misconfigured DSN or
	// unreachable Postgres fails fast at startup rather than on the first query.
	if sqlDB, err := db.DB(); err == nil {
		if err := sqlDB.Ping(); err != nil {
			log.Fatalf("ping database: %v", err)
		}
	}

	// Tune the underlying sql.DB connection pool so the server reuses
	// Postgres connections instead of churning them under concurrent load.
	// MaxIdleConns matches MaxOpenConns so bursts don't repeatedly open and
	// tear down TCP connections — each of the 25 allowed connections is kept
	// warm in the idle pool, ready for the next query.
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(25)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Redis.Addr(),
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		PoolTimeout:  4 * time.Second,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("ping redis: %v", err)
	}

	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Repositories
	userRepo := user.NewRepository(db)
	chatRepo := chat.NewRepository(db)
	statsRepo := stats.NewRepository(db)
	membershipRepo := membership.NewRepository(db)
	memoryRepo := memory.NewRepository(db)
	settingsRepo := settings.NewRepository(db)

	// Services
	authService := auth.NewService(userRepo, cfg.JWT.Secret, cfg.Google.ClientID, cfg.Wechat.AppID, cfg.Wechat.Secret)
	aiClient := chat.NewAIClient(cfg.AI.BaseURL)
	statsService := stats.NewService(statsRepo, membershipRepo)
	membershipService := membership.NewService(
		membershipRepo,
		cfg.Stripe.SecretKey,
		cfg.Stripe.ProPriceID,
		cfg.Stripe.WebhookSecret,
	)
	// Cache membership status snapshots in Redis (5 min TTL) so repeated
	// /api/membership reads and CheckMessageLimit calls don't hit Postgres on
	// every request. The hot chat path still uses the atomic UPSERT directly.
	membershipService.SetCache(rdb)
	memoryService := memory.NewService(memoryRepo, cfg.AI.BaseURL)
	memoryService.SetChatProvider(&chatMessageAdapter{repo: chatRepo})
	knowledgeService := knowledge.NewService(knowledge.NewRepository(db), cfg.AI.BaseURL)
	gamificationRepo := gamification.NewRepository(db)
	gamificationService := gamification.NewService(gamificationRepo)
	chatService := chat.NewService(chatRepo, aiClient, statsService, membershipService, memoryService, settingsRepo)
	chatService.SetKnowledgeSearcher(&knowledgeAdapter{svc: knowledgeService})
	// Wire chat events (send message, save vocabulary, create conversation)
	// into the gamification pipeline so daily tasks and achievements progress.
	chatService.SetGamificationService(gamificationService)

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
	sceneHandler := scene.NewHandler()
	gamificationHandler := gamification.NewHandler(gamificationService)
	courseHandler := course.NewHandler(cfg.AI.BaseURL)
	phoneticsHandler := phonetics.NewHandler()
	grammarHandler := grammar.NewHandler(cfg.AI.BaseURL)
	flashcardRepo := flashcard.NewRepository(db)
	flashcardService := flashcard.NewService(flashcardRepo)
	flashcardHandler := flashcard.NewHandler(flashcardService, flashcardRepo)

	// Wire flashcard events to gamification
	flashcardService.SetEventCallback(func(userID int64, action string) {
		gamificationService.RecordAction(userID, action)
	})
	// Maintain the cumulative counters (cards reviewed, decks completed) that
	// the card_100 / card_500 / deck_complete_3 badges depend on.
	flashcardService.SetMembershipService(membershipService)

	// Achievement re-evaluation reads cumulative counters from the subscription
	// row. The effective streak (with freeze protection) is wired in below via
	// the social service once it's constructed.
	gamificationService.SetMembershipService(membershipService)

	// Wire grammar exercise generation into gamification (learn_grammar action
	// + distinct grammar-points-learned counter).
	grammarHandler.SetGamificationService(gamificationService)
	grammarHandler.SetMembershipService(membershipService)

	// Grammar SRS — spaced-repetition review for grammar points.
	grammarRepo := grammar.NewRepository(db)
	grammarSvc := grammar.NewService(grammarRepo)
	grammarSvc.SetGamificationService(gamificationService)
	grammarHandler.SetGrammarService(grammarSvc)

	// Unified learning path — cross-module progress + weak-point recommendations.
	learnSvc := learn.NewService(flashcardRepo, grammarSvc, gamificationService, memoryService, membershipRepo)
	learnSvc.SetGrammarDueCounter(grammarSvc)
	learnHandler := learn.NewHandler(learnSvc)

	// Listening comprehension — generates exercises from grammar/flashcard data.
	listeningGen := listening.NewGenerator(flashcardRepo)
	listeningHandler := listening.NewHandler(listeningGen)

	// Mock exam — deterministic JLPT/VSTEP practice exams from catalog data.
	mockexamGen := mockexam.NewGenerator(flashcardRepo)
	mockexamRepo := mockexam.NewRepository(db)
	mockexamHandler := mockexam.NewHandler(mockexamGen, mockexamRepo)
	mockexamHandler.SetGamificationService(gamificationService)

	// Retention & social — streak freezes, weekly challenges, friends, leaderboard.
	socialRepo := social.NewRepository(db)
	socialSvc := social.NewService(socialRepo, gamificationRepo, statsRepo, userRepo)
	socialHandler := social.NewHandler(socialSvc)
	// Wire the social service's effective-streak (freeze-aware) into gamification
	// so streak-based badges reflect freeze usage.
	gamificationService.SetStreakReader(socialSvc)

	// Wire phonetics catalog reads into gamification (learn_alphabet action +
	// alphabet completion flags for the beginner alphabet_master_* badges).
	phoneticsHandler.SetGamificationService(gamificationService)
	phoneticsHandler.SetMembershipService(membershipService)

	// Auto-seed pre-built flashcard decks on startup
	if seeded, err := flashcardService.SeedPrebuiltDecks(); err != nil {
		log.Printf("WARNING: seed flashcard decks: %v", err)
	} else if seeded > 0 {
		log.Printf("Seeded %d pre-built flashcard decks", seeded)
	}

	// Seed test accounts
	testPassword, _ := bcrypt.GenerateFromPassword([]byte("test1234"), bcrypt.DefaultCost)
	testAccounts := []user.TestAccount{
		{Username: "test1", PasswordHash: string(testPassword), Nickname: "测试用户1"},
		{Username: "test2", PasswordHash: string(testPassword), Nickname: "测试用户2"},
		{Username: "test3", PasswordHash: string(testPassword), Nickname: "测试用户3"},
	}
	if created, total, err := userRepo.SeedTestAccounts(testAccounts); err != nil {
		log.Printf("WARNING: seed test accounts: %v", err)
	} else if created > 0 {
		log.Printf("Seeded %d/%d test accounts", created, total)
	}

	// Rate limited auth routes
	authLimiter := middleware.NewRateLimiter(10, time.Minute)
	authGroup := r.Group("/api/auth")
	authGroup.Use(authLimiter.Middleware())
	{
		authGroup.POST("/login", authHandler.LoginByEmail)
		authGroup.POST("/google", authHandler.LoginByGoogle)
		authGroup.POST("/verify", authHandler.SendVerifyCode)
		authGroup.POST("/wechat", authHandler.LoginByWechat)
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/username-login", authHandler.LoginByUsername)
	}

	// Stripe webhook (public, signature verified)
	r.POST("/api/membership/webhook", membershipHandler.StripeWebhook)

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.Auth(cfg.JWT.Secret))
	{
		api.GET("/user/profile", userHandler.GetProfile)
		api.GET("/user/search", userHandler.SearchByUsername)
		api.PUT("/user/profile", userHandler.UpdateProfile)
		api.POST("/user/bind/account", authHandler.BindAccount)
		api.POST("/user/bind/wechat", authHandler.BindWechat)

		// Chat routes
		api.POST("/chat/session", chatHandler.CreateConversation)
		api.POST("/chat/send", chatHandler.SendMessage)
		api.POST("/chat/stream", chatHandler.StreamMessage)
		api.GET("/chat/conversation/:id", chatHandler.GetConversation)
		api.GET("/chat/conversations", chatHandler.ListConversations)

		// Vocabulary routes
		api.POST("/vocabulary", chatHandler.SaveVocabulary)
		api.GET("/vocabulary", chatHandler.ListVocabulary)
		api.DELETE("/vocabulary/:id", chatHandler.DeleteVocabulary)

		// Scene routes
		api.GET("/scenes", sceneHandler.List)
		api.GET("/scenes/:key", sceneHandler.Get)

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
		api.POST("/pronunciation/transcribe", pronunciationHandler.Transcribe)
		api.POST("/pronunciation/evaluate", pronunciationHandler.Evaluate)
		api.POST("/pronunciation/tts", pronunciationHandler.TTS)

		// Gamification routes
		api.GET("/gamification/tasks", gamificationHandler.GetDailyTasks)
		api.GET("/gamification/achievements", gamificationHandler.GetAchievements)
		api.GET("/gamification/points", gamificationHandler.GetPoints)

		// Course routes
		api.POST("/course/generate", courseHandler.Generate)

		// Beginner learning routes — phonetics
		api.GET("/phonetics/:lang/alphabet", phoneticsHandler.GetAlphabet)
		api.GET("/phonetics/:lang/tones", phoneticsHandler.GetTones)
		api.GET("/phonetics/:lang/kana/:script", phoneticsHandler.GetKana)

		// Beginner learning routes — grammar
		api.GET("/grammar/:lang/points", grammarHandler.ListGrammar)
		api.GET("/grammar/:lang/points/:id", grammarHandler.GetGrammar)
		api.POST("/grammar/:lang/exercises", grammarHandler.GenerateExercises)
		// Grammar SRS review
		api.GET("/grammar/:lang/due", grammarHandler.GetDueGrammar)
		api.POST("/grammar/:lang/review", grammarHandler.SubmitGrammarReview)

		// Unified learning path — cross-module progress + recommendations.
		api.GET("/learn/path", learnHandler.GetLearningPath)

		// Listening comprehension — generate exercises from study data.
		api.GET("/listening/:lang/exercise", listeningHandler.GetExercises)

		// Mock exam — JLPT/VSTEP practice exams with scoring + 错题本.
		api.GET("/mockexam/catalog", mockexamHandler.GetCatalog)
		api.GET("/mockexam/history", mockexamHandler.GetHistory)
		api.GET("/mockexam/wrong", mockexamHandler.GetWrongNotebook)
		api.POST("/mockexam/start", mockexamHandler.StartExam)
		api.GET("/mockexam/:session_id/section/:section",
			mockexam.SessionIDMiddleware(), mockexamHandler.GetSection)
		api.POST("/mockexam/:session_id/submit",
			mockexam.SessionIDMiddleware(), mockexamHandler.SubmitAnswers)

		// Beginner learning routes — flashcard SRS
		api.GET("/flashcard/decks", flashcardHandler.ListDecks)
		api.GET("/flashcard/decks/:id/cards", flashcardHandler.ListCards)
		api.GET("/flashcard/decks/:id/stats", flashcardHandler.GetDeckStats)
		api.POST("/flashcard/decks/:id/add-from-vocabulary", flashcardHandler.AddFromVocabulary)
		api.POST("/flashcard/seed", flashcardHandler.SeedPrebuiltDecks)
		api.GET("/flashcard/review", flashcardHandler.GetDueCards)
		api.POST("/flashcard/review", flashcardHandler.SubmitReview)
		api.DELETE("/flashcard/reset", flashcardHandler.ResetProgress)

		// Retention & social — streak freezes, weekly challenges, friends, leaderboard.
		api.POST("/social/freeze", socialHandler.BuyFreeze)
		api.GET("/social/freezes", socialHandler.GetFreezes)
		api.POST("/social/weekly-challenge", socialHandler.CreateChallenge)
		api.GET("/social/weekly-challenges", socialHandler.ListChallenges)
		api.POST("/social/weekly-challenge/:id/claim", socialHandler.ClaimChallenge)
		api.POST("/social/friends/request", socialHandler.SendFriendRequest)
		api.POST("/social/friends/accept", socialHandler.AcceptFriendRequest)
		api.POST("/social/friends/decline", socialHandler.DeclineFriendRequest)
		api.GET("/social/friends/requests", socialHandler.ListFriendRequests)
		api.GET("/social/friends", socialHandler.ListFriends)
		api.GET("/social/leaderboard", socialHandler.GetLeaderboard)
	}

	// Socket.IO
	socketServer := ws.NewServer()
	wsHandler := ws.NewHandler(chatService, cfg.JWT.Secret)
	wsHandler.Register(socketServer)
	r.GET(cfg.Socket.Path, ws.GinAdapter(socketServer))
	r.POST(cfg.Socket.Path, ws.GinAdapter(socketServer))

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           r.Handler(),
		ReadHeaderTimeout: 5 * time.Second, // mitigate Slowloris: require headers within 5s
		ReadTimeout:       30 * time.Second, // cap time reading the request body
		WriteTimeout:      120 * time.Second, // long enough for non-streaming AI calls
		IdleTimeout:       65 * time.Second,  // keep-alive drain; slightly above nginx default
	}

	// Start server in a goroutine so we can block on OS signals in main.
	go func() {
		log.Printf("Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("start server: %v", err)
		}
	}()

	// Graceful shutdown: on SIGINT/SIGTERM, stop accepting new connections,
	// close the DB and Redis pools, then give in-flight requests a window to
	// finish before forcing everything down.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	if err := rdb.Close(); err != nil {
		log.Printf("close redis: %v", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	log.Println("Server stopped")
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
