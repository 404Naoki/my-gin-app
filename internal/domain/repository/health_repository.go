package repository

import (
	"context"
	"github.com/yourname/my-gin-app/internal/domain/entity"
)

// HealthRepository はヘルスチェック関連のリポジトリインターフェース
type HealthRepository interface {
	// CheckValkey はValkeyの接続状態を確認する
	CheckValkey(ctx context.Context) *entity.HealthCheckResult
	
	// CheckSpanner はSpannerの接続状態を確認する
	CheckSpanner(ctx context.Context) *entity.HealthCheckResult
}