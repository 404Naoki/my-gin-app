package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/yourname/my-gin-app/internal/application"
	"github.com/yourname/my-gin-app/internal/domain/entity"
)

// モックのHealthService
type mockHealthService struct {
	basicResult   *entity.HealthCheckResult
	valkeyResult  *entity.HealthCheckResult
	spannerResult *entity.HealthCheckResult
}

// applicationインターフェースの実装を保証
var _ application.HealthService = (*mockHealthService)(nil)

func (m *mockHealthService) BasicHealthCheck(ctx context.Context) *entity.HealthCheckResult {
	return m.basicResult
}

func (m *mockHealthService) ValkeyHealthCheck(ctx context.Context) *entity.HealthCheckResult {
	return m.valkeyResult
}

func (m *mockHealthService) SpannerHealthCheck(ctx context.Context) *entity.HealthCheckResult {
	return m.spannerResult
}

func TestHealthHandler_HealthCheck_Success(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	mockService := &mockHealthService{
		basicResult: entity.NewHealthCheckResult(""),
	}
	
	handler := NewHealthHandler(mockService)
	router := gin.New()
	router.GET("/health", handler.HealthCheck)
	
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	
	// Act
	router.ServeHTTP(w, req)
	
	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	var response entity.HealthCheckResult
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}
	
	if response.Status != entity.HealthStatusOK {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusOK, response.Status)
	}
}

func TestHealthHandler_ValkeyHealthCheck_Success(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	mockService := &mockHealthService{
		valkeyResult: entity.NewHealthCheckResult("valkey"),
	}
	
	handler := NewHealthHandler(mockService)
	router := gin.New()
	router.GET("/health/valkey", handler.ValkeyHealthCheck)
	
	req := httptest.NewRequest("GET", "/health/valkey", nil)
	w := httptest.NewRecorder()
	
	// Act
	router.ServeHTTP(w, req)
	
	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
	
	var response entity.HealthCheckResult
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}
	
	if response.Status != entity.HealthStatusOK {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusOK, response.Status)
	}
	
	if response.Service != "valkey" {
		t.Errorf("Expected service 'valkey', got %s", response.Service)
	}
}

func TestHealthHandler_ValkeyHealthCheck_Error(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	mockService := &mockHealthService{
		valkeyResult: entity.NewHealthCheckError("valkey", fmt.Errorf("connection refused")),
	}
	
	handler := NewHealthHandler(mockService)
	router := gin.New()
	router.GET("/health/valkey", handler.ValkeyHealthCheck)
	
	req := httptest.NewRequest("GET", "/health/valkey", nil)
	w := httptest.NewRecorder()
	
	// Act
	router.ServeHTTP(w, req)
	
	// Assert
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status code %d, got %d", http.StatusServiceUnavailable, w.Code)
	}
	
	var response entity.HealthCheckResult
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}
	
	if response.Status != entity.HealthStatusError {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusError, response.Status)
	}
}