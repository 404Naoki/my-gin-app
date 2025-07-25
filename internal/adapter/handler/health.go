package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/yourname/my-gin-app/internal/application"
	"github.com/yourname/my-gin-app/internal/domain/entity"
)

// HealthHandler はヘルスチェック関連のHTTPハンドラー
type HealthHandler struct {
	healthService application.HealthService
}

// NewHealthHandler はHealthHandlerの新しいインスタンスを作成する
func NewHealthHandler(healthService application.HealthService) *HealthHandler {
	return &HealthHandler{
		healthService: healthService,
	}
}

// respondWithHealthCheck はヘルスチェック結果に基づいて適切なHTTPレスポンスを返す
func (h *HealthHandler) respondWithHealthCheck(c *gin.Context, result *entity.HealthCheckResult) {
	if result.IsHealthy() {
		c.JSON(http.StatusOK, result)
	} else {
		c.JSON(http.StatusServiceUnavailable, result)
	}
}

// HealthCheck は基本的なヘルスチェックエンドポイント
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	result := h.healthService.BasicHealthCheck(c.Request.Context())
	h.respondWithHealthCheck(c, result)
}

// ValkeyHealthCheck はValkeyヘルスチェックエンドポイント
func (h *HealthHandler) ValkeyHealthCheck(c *gin.Context) {
	result := h.healthService.ValkeyHealthCheck(c.Request.Context())
	h.respondWithHealthCheck(c, result)
}

// SpannerHealthCheck はSpannerヘルスチェックエンドポイント
func (h *HealthHandler) SpannerHealthCheck(c *gin.Context) {
	result := h.healthService.SpannerHealthCheck(c.Request.Context())
	h.respondWithHealthCheck(c, result)
}