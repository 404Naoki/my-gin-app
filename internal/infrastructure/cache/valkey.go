package cache

import (
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/yourname/my-gin-app/internal/infrastructure/config"
)

// NewValkeyClient はValkeyクライアントを作成する
func NewValkeyClient(cfg *config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.ValkeyHost, cfg.ValkeyPort),
		Password: cfg.ValkeyPassword,
		DB:       0, // デフォルトDB
	})
}