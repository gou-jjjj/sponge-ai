package api

import (
	"net/http"
	"sponge-ai/backend/internal/api/v1/auth"
	"sponge-ai/backend/internal/api/v1/flashcard"
	"sponge-ai/backend/internal/api/v1/study"
	"sponge-ai/backend/internal/config"
	"sponge-ai/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes 设置所有路由
func SetupRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":     "ok",
			"message":    "Sponge.AI Backend is running",
			"db_type":    cfg.Database.Type,
			"cache_type": cfg.Cache.Type,
		})
	})

	// 创建处理器
	authHandler := auth.NewHandler(db, cfg.JWT.Secret)
	studyHandler := study.NewHandler(db)
	flashcardHandler := flashcard.NewHandler(db)

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 认证路由（无需token）
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// 需要认证的路由
		authenticated := v1.Group("")
		authenticated.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// 用户信息
			authenticated.GET("/auth/me", authHandler.GetMe)
			authenticated.POST("/auth/logout", authHandler.Logout)

			// 学习集路由
			studySets := authenticated.Group("/study-sets")
			{
				studySets.GET("", studyHandler.ListStudySets)
				studySets.POST("", studyHandler.CreateStudySet)
				studySets.GET("/:id", studyHandler.GetStudySet)
				studySets.PUT("/:id", studyHandler.UpdateStudySet)
				studySets.DELETE("/:id", studyHandler.DeleteStudySet)

				// 闪卡路由
				studySets.GET("/:id/flashcards", flashcardHandler.ListFlashcards)
				studySets.POST("/:id/flashcards", flashcardHandler.CreateFlashcard)
				studySets.GET("/:id/progress", flashcardHandler.GetLearningProgress)
			}

			// 闪卡路由
			flashcards := authenticated.Group("/flashcards")
			{
				flashcards.PUT("/:id", flashcardHandler.UpdateFlashcard)
				flashcards.DELETE("/:id", flashcardHandler.DeleteFlashcard)
				flashcards.POST("/:id/review", flashcardHandler.ReviewFlashcard)
				flashcards.GET("/due", flashcardHandler.GetDueFlashcards)
			}

			// 测试路由
			tests := authenticated.Group("/tests")
			{
				tests.GET("", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "List tests"})
				})
				tests.POST("", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Create test"})
				})
				tests.GET("/:id", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Get test"})
				})
				tests.POST("/:id/start", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Start test"})
				})
				tests.POST("/:id/submit", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Submit test"})
				})
				tests.GET("/:id/results", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Get test results"})
				})
			}

			// 学习指南路由
			guides := authenticated.Group("/study-guides")
			{
				guides.POST("/generate", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Generate study guide"})
				})
				guides.GET("/:id", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Get study guide"})
				})
				guides.PUT("/:id", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Update study guide"})
				})
				guides.POST("/:id/regenerate", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Regenerate study guide"})
				})
			}

			// AI服务路由
			ai := authenticated.Group("/ai")
			{
				ai.POST("/generate-questions", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Generate questions"})
				})
				ai.POST("/analyze-answer", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Analyze answer"})
				})
				ai.POST("/recommend", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{"message": "Get recommendations"})
				})
			}
		}
	}
}
