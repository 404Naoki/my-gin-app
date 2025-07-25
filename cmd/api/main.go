package main

import (
	"fmt"
	"log"

	"github.com/yourname/my-gin-app/internal/adapter/handler"
	"github.com/yourname/my-gin-app/internal/infrastructure/cache"
	"github.com/yourname/my-gin-app/internal/infrastructure/config"
	"github.com/yourname/my-gin-app/internal/infrastructure/database"
	"github.com/yourname/my-gin-app/internal/infrastructure/repository"
	"github.com/yourname/my-gin-app/internal/usecase"
	"github.com/gin-gonic/gin"
)

func main() {
	// 設定読み込み
	cfg := config.Load()

	// インフラストラクチャ層の初期化
	valkeyClient := cache.NewValkeyClient(cfg)
	spannerClient := database.NewSpannerClient(cfg)

	// Spannerクライアントがnilの場合は警告を表示
	if spannerClient == nil {
		log.Println("警告: Spannerクライアントの初期化に失敗しました。Spannerヘルスチェックは利用できません。")
	}

	// リポジトリ層の初期化
	healthRepo := repository.NewHealthRepository(valkeyClient, spannerClient)

	// アプリケーション層の初期化
	healthService := usecase.NewHealthService(healthRepo)

	// ハンドラー層の初期化
	healthHandler := handler.NewHealthHandler(healthService)

	// Ginルーターの設定
	router := setupRouter(cfg, healthHandler)

	// サーバー起動
	fmt.Printf("サーバーを起動中... ポート: %s\n", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("サーバー起動エラー:", err)
	}
}

func setupRouter(cfg *config.Config, healthHandler *handler.HealthHandler) *gin.Engine {
	gin.SetMode(cfg.GinMode)
	router := gin.New()

	// ミドルウェア設定
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware(cfg))
	router.Use(errorHandlingMiddleware())

	// ヘルスチェックエンドポイント
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/health/valkey", healthHandler.ValkeyHealthCheck)
	router.GET("/health/spanner", healthHandler.SpannerHealthCheck)

	// 404エラーハンドラー
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"status": "error",
			"error":  "Not Found",
		})
	})

	return router
}

func corsMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		
		for _, allowedOrigin := range cfg.CORSOrigins {
			if origin == allowedOrigin {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
				c.Header("Access-Control-Allow-Credentials", "true")
				break
			}
		}
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}

func errorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			c.JSON(500, gin.H{
				"status": "error",
				"error":  err.Error(),
			})
		}
	}
}