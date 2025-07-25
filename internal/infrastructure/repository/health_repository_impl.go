package repository

import (
	"context"
	"fmt"
	"time"
	
	"cloud.google.com/go/spanner"
	"github.com/redis/go-redis/v9"
	"github.com/yourname/my-gin-app/internal/domain/entity"
	"github.com/yourname/my-gin-app/internal/domain/repository"
)

// healthRepository はHealthRepositoryインターフェースの実装
type healthRepository struct {
	valkeyClient  *redis.Client
	spannerClient *spanner.Client
}

// NewHealthRepository はHealthRepositoryの新しいインスタンスを作成する
func NewHealthRepository(valkeyClient *redis.Client, spannerClient *spanner.Client) repository.HealthRepository {
	return &healthRepository{
		valkeyClient:  valkeyClient,
		spannerClient: spannerClient,
	}
}

// CheckValkey はValkeyの接続状態を確認する
func (h *healthRepository) CheckValkey(ctx context.Context) *entity.HealthCheckResult {
	// タイムアウト付きのコンテキストを作成
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	
	// PINGコマンドで接続確認
	_, err := h.valkeyClient.Ping(ctx).Result()
	if err != nil {
		return entity.NewHealthCheckError("valkey", err)
	}
	
	return entity.NewHealthCheckResult("valkey")
}

// CheckSpanner はSpannerの接続状態を確認する
func (h *healthRepository) CheckSpanner(ctx context.Context) *entity.HealthCheckResult {
	// Spannerクライアントがnilの場合
	if h.spannerClient == nil {
		return entity.NewHealthCheckError("spanner", fmt.Errorf("spanner client is not initialized"))
	}
	
	// タイムアウト付きのコンテキストを作成
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	
	// 簡単なクエリでテスト（SELECT 1）
	stmt := spanner.Statement{SQL: "SELECT 1"}
	iter := h.spannerClient.Single().Query(ctx, stmt)
	defer iter.Stop()
	
	_, err := iter.Next()
	if err != nil {
		return entity.NewHealthCheckError("spanner", err)
	}
	
	return entity.NewHealthCheckResult("spanner")
}