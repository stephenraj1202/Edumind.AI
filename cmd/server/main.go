package main

import (
	"context"
	"log"
	"time"

	"ai-education-platform/config"
	aiengine "ai-education-platform/internal/ai"
	"ai-education-platform/internal/analytics"
	"ai-education-platform/internal/auth"
	"ai-education-platform/internal/bookmarks"
	"ai-education-platform/internal/books"
	"ai-education-platform/internal/career"
	"ai-education-platform/internal/chat"
	"ai-education-platform/internal/curriculum"
	"ai-education-platform/internal/dashboard"
	"ai-education-platform/internal/db"
	"ai-education-platform/internal/gamification"
	"ai-education-platform/internal/middleware"
	"ai-education-platform/internal/mocktest"
	"ai-education-platform/internal/notifications"
	"ai-education-platform/internal/spoken"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load("config.ini")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	database, err := db.Connect(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err := db.Migrate(database); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	if err := curriculum.SeedCurriculum(database); err != nil {
		log.Fatalf("failed to seed curriculum: %v", err)
	}

	r := gin.Default()

	// CORS — allow the React dev server and any configured frontend origin
	frontendOrigin := cfg.Server.FrontendOrigin
	if frontendOrigin == "" {
		frontendOrigin = "http://localhost:5173"
	}
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", frontendOrigin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin,Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Global middleware
	rateLimiter := middleware.NewRateLimiter(100)
	r.Use(rateLimiter.GinMiddleware())
	r.Use(middleware.InputSanitizer())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Debug status — counts of key tables (dev only)
	r.GET("/debug/status", func(c *gin.Context) {
		var chapters, questions, tests int64
		database.Table("chapters").Count(&chapters)
		database.Table("questions").Count(&questions)
		database.Table("tests").Count(&tests)
		c.JSON(200, gin.H{
			"chapters":  chapters,
			"questions": questions,
			"tests":     tests,
		})
	})

	// Auth routes
	authSvc := auth.NewAuthServiceWithGoogle(database, &cfg.Auth, &cfg.Google)
	authHandler := auth.NewHandler(authSvc)
	auth.RegisterRoutes(r.Group(""), authHandler)

	// Dashboard routes
	dashHandler := dashboard.NewHandler(database)
	dashboard.RegisterRoutes(r.Group(""), dashHandler, cfg.Auth.JWTSecret)

	// Analytics — must be created before curriculum and mocktest (they depend on it)
	analyticsSvc := analytics.NewAnalyticsService(database)
	analyticsHandler := analytics.NewHandler(analyticsSvc)
	analytics.RegisterRoutes(r.Group(""), analyticsHandler, cfg.Auth.JWTSecret)

	// Gamification — must be created before curriculum (it depends on it)
	gamificationSvc := gamification.NewGamificationService(database)
	gamificationHandler := gamification.NewHandler(gamificationSvc)
	gamification.RegisterRoutes(r.Group(""), gamificationHandler, cfg.Auth.JWTSecret)

	// Notifications routes
	notificationSvc := notifications.NewNotificationService(database)
	notificationHandler := notifications.NewHandler(notificationSvc)
	notifications.RegisterRoutes(r.Group(""), notificationHandler, cfg.Auth.JWTSecret)

	// Curriculum routes — wired to analytics and gamification. Requirements 3.3, 9.1
	aiProvider, aiErr := aiengine.NewProviderFactory(&cfg.AI)
	if aiErr != nil {
		log.Printf("warning: AI provider unavailable (%v); curriculum will skip AI explanations", aiErr)
	}
	var aiEng *aiengine.AIEngine
	if aiProvider != nil {
		aiEng = aiengine.NewAIEngine(aiProvider)
	}
	curriculumSvc := curriculum.NewCurriculumServiceWithDeps(database, aiEng,
		&analyticsAdapter{svc: analyticsSvc},
		&gamificationAdapter{svc: gamificationSvc},
	)
	curriculumHandler := curriculum.NewHandler(curriculumSvc, aiEng)
	curriculum.RegisterRoutes(r.Group(""), curriculumHandler, cfg.Auth.JWTSecret)

	// Chat routes
	chatSvc := chat.NewChatService(database, aiEng)
	chatHandler := chat.NewHandler(chatSvc)
	chat.RegisterRoutes(r.Group(""), chatHandler, cfg.Auth.JWTSecret)

	// Career routes
	careerSvc := career.NewCareerService(database, aiEng)
	careerHandler := career.NewHandler(careerSvc)
	career.RegisterRoutes(r.Group(""), careerHandler, cfg.Auth.JWTSecret)

	// Mock test routes — wired with Career Engine and Analytics Engine. Requirements 5.5, 7.7
	mockTestSvc := mocktest.NewMockTestServiceWithDeps(database, aiEng, careerSvc, &mocktestAnalyticsAdapter{svc: analyticsSvc})
	mockTestHandler := mocktest.NewHandler(mockTestSvc)
	mocktest.RegisterRoutes(r.Group(""), mockTestHandler, cfg.Auth.JWTSecret)

	// Spoken English routes
	spokenSvc := spoken.NewSpokenEnglishService(database, aiEng)
	spokenHandler := spoken.NewHandler(spokenSvc)
	spoken.RegisterRoutes(r.Group(""), spokenHandler, cfg.Auth.JWTSecret)

	// TN Books (Std 1–10) — static PDF serving + list API
	books.RegisterRoutes(r, "books")

	// Bookmarks & Notes routes
	bookmarkSvc := bookmarks.NewBookmarkService(database)
	bookmarkHandler := bookmarks.NewHandler(bookmarkSvc)
	bookmarks.RegisterRoutes(r.Group(""), bookmarkHandler, cfg.Auth.JWTSecret)

	// Background scheduler: send daily reminders at 20:00 UTC. Requirement 9.5
	go startDailyReminderScheduler(notificationSvc)

	addr := ":" + cfg.Server.Port
	log.Printf("starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// startDailyReminderScheduler runs a background goroutine that checks every minute
// whether it is past 20:00 UTC and, if so, sends daily study reminders once per day.
// Requirement 9.5
func startDailyReminderScheduler(svc notifications.NotificationService) {
	const reminderHour = 20 // 20:00 UTC

	var lastSentDate time.Time
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for t := range ticker.C {
		now := t.UTC()
		today := now.Truncate(24 * time.Hour)

		// Fire once per day after the reminder hour.
		if now.Hour() >= reminderHour && !lastSentDate.Equal(today) {
			log.Printf("[notifications] sending daily reminders at %s", now.Format(time.RFC3339))
			if err := svc.SendDailyReminders(context.Background()); err != nil {
				log.Printf("[notifications] SendDailyReminders error: %v", err)
			}
			lastSentDate = today
		}
	}
}

// analyticsAdapter bridges analytics.AnalyticsService to curriculum's analyticsRecorder interface.
type analyticsAdapter struct {
	svc analytics.AnalyticsService
}

func (a *analyticsAdapter) RecordActivity(ctx context.Context, event curriculum.AnalyticsEvent) error {
	return a.svc.RecordActivity(ctx, analytics.ActivityEvent{
		UserID:       event.UserID,
		ActivityType: event.ActivityType,
		SubjectID:    event.SubjectID,
		TopicID:      event.TopicID,
		Correct:      event.Correct,
		DurationSec:  event.DurationSec,
	})
}

// gamificationAdapter bridges gamification.GamificationService to curriculum's gamificationRecorder interface.
type gamificationAdapter struct {
	svc gamification.GamificationService
}

func (g *gamificationAdapter) AwardXP(ctx context.Context, userID uint, activity string) error {
	_, err := g.svc.AwardXP(ctx, userID, gamification.ActivityType(activity))
	return err
}

// mocktestAnalyticsAdapter bridges analytics.AnalyticsService to mocktest's analyticsRecorder interface.
type mocktestAnalyticsAdapter struct {
	svc analytics.AnalyticsService
}

func (m *mocktestAnalyticsAdapter) RecordActivity(ctx context.Context, event mocktest.AnalyticsEvent) error {
	return m.svc.RecordActivity(ctx, analytics.ActivityEvent{
		UserID:       event.UserID,
		ActivityType: event.ActivityType,
		SubjectID:    event.SubjectID,
		TopicID:      event.TopicID,
		Correct:      event.Correct,
		DurationSec:  event.DurationSec,
	})
}
