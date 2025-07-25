package usecase

import (
	"context"
	"github.com/yourname/my-gin-app/internal/application"
	"github.com/yourname/my-gin-app/internal/domain/entity"
	"github.com/yourname/my-gin-app/internal/domain/repository"
)

// healthService はHealthServiceインターフェースの実装
type healthService struct {
	healthRepo repository.HealthRepository
}

// NewHealthService はHealthServiceの新しいインスタンスを作成する
func NewHealthService(healthRepo repository.HealthRepository) application.HealthService {
	return &healthService{
		healthRepo: healthRepo,
	}
}

// BasicHealthCheck は基本的なヘルスチェックを実行する
func (h *healthService) BasicHealthCheck(ctx context.Context) *entity.HealthCheckResult {
	return entity.NewHealthCheckResult("")
}

// ValkeyHealthCheck はValkeyのヘルスチェックを実行する
func (h *healthService) ValkeyHealthCheck(ctx context.Context) *entity.HealthCheckResult {
	return h.healthRepo.CheckValkey(ctx)
}

// SpannerHealthCheck はSpannerのヘルスチェックを実行する
func (h *healthService) SpannerHealthCheck(ctx context.Context) *entity.HealthCheckResult {
	return h.healthRepo.CheckSpanner(ctx)
}