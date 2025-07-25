package application

import (
	"context"
	"github.com/yourname/my-gin-app/internal/domain/entity"
)

// HealthService はヘルスチェック機能のアプリケーションサービスインターフェース
type HealthService interface {
	// BasicHealthCheck は基本的なヘルスチェックを実行する
	BasicHealthCheck(ctx context.Context) *entity.HealthCheckResult
	
	// ValkeyHealthCheck はValkeyのヘルスチェックを実行する
	ValkeyHealthCheck(ctx context.Context) *entity.HealthCheckResult
	
	// SpannerHealthCheck はSpannerのヘルスチェックを実行する
	SpannerHealthCheck(ctx context.Context) *entity.HealthCheckResult
}