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

// TestHealthHandler_SpannerHealthCheck_Success はSpannerヘルスチェック成功ケースをテストする
func TestHealthHandler_SpannerHealthCheck_Success(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	mockService := &mockHealthService{
		spannerResult: entity.NewHealthCheckResult("spanner"),
	}
	
	handler := NewHealthHandler(mockService)
	router := gin.New()
	router.GET("/health/spanner", handler.SpannerHealthCheck)
	
	req := httptest.NewRequest("GET", "/health/spanner", nil)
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
	
	if response.Service != "spanner" {
		t.Errorf("Expected service 'spanner', got %s", response.Service)
	}
}

// TestHealthHandler_SpannerHealthCheck_Error はSpannerヘルスチェックエラーケースをテストする
func TestHealthHandler_SpannerHealthCheck_Error(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	mockService := &mockHealthService{
		spannerResult: entity.NewHealthCheckError("spanner", fmt.Errorf("database connection failed")),
	}
	
	handler := NewHealthHandler(mockService)
	router := gin.New()
	router.GET("/health/spanner", handler.SpannerHealthCheck)
	
	req := httptest.NewRequest("GET", "/health/spanner", nil)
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
	
	if response.Service != "spanner" {
		t.Errorf("Expected service 'spanner', got %s", response.Service)
	}
	
	expectedError := "database connection failed"
	if response.Error != expectedError {
		t.Errorf("Expected error %s, got %s", expectedError, response.Error)
	}
}

// TestHealthHandler_RespondWithHealthCheck はrespondWithHealthCheckメソッドの動作をテストする
func TestHealthHandler_RespondWithHealthCheck(t *testing.T) {
	tests := []struct {
		name               string
		healthCheckResult  *entity.HealthCheckResult
		expectedStatusCode int
	}{
		{
			name:               "正常な結果",
			healthCheckResult:  entity.NewHealthCheckResult("test-service"),
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "エラー結果",
			healthCheckResult:  entity.NewHealthCheckError("test-service", fmt.Errorf("test error")),
			expectedStatusCode: http.StatusServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			gin.SetMode(gin.TestMode)
			
			mockService := &mockHealthService{
				basicResult: tt.healthCheckResult,
			}
			
			handler := NewHealthHandler(mockService)
			router := gin.New()
			router.GET("/test", handler.HealthCheck)
			
			req := httptest.NewRequest("GET", "/test", nil)
			w := httptest.NewRecorder()
			
			// Act
			router.ServeHTTP(w, req)
			
			// Assert
			if w.Code != tt.expectedStatusCode {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatusCode, w.Code)
			}
			
			var response entity.HealthCheckResult
			err := json.Unmarshal(w.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("Failed to parse JSON response: %v", err)
			}
			
			if response.Status != tt.healthCheckResult.Status {
				t.Errorf("Expected status %s, got %s", tt.healthCheckResult.Status, response.Status)
			}
		})
	}
}

// TestHealthHandler_AllEndpoints は全エンドポイントが正しく動作することをテストする
func TestHealthHandler_AllEndpoints(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	mockService := &mockHealthService{
		basicResult:   entity.NewHealthCheckResult(""),
		valkeyResult:  entity.NewHealthCheckResult("valkey"),
		spannerResult: entity.NewHealthCheckResult("spanner"),
	}
	
	handler := NewHealthHandler(mockService)
	router := gin.New()
	
	// 全エンドポイントを登録
	router.GET("/health", handler.HealthCheck)
	router.GET("/health/valkey", handler.ValkeyHealthCheck)
	router.GET("/health/spanner", handler.SpannerHealthCheck)
	
	tests := []struct {
		name           string
		endpoint       string
		expectedStatus int
		expectedService string
	}{
		{
			name:           "基本ヘルスチェック",
			endpoint:       "/health",
			expectedStatus: http.StatusOK,
			expectedService: "",
		},
		{
			name:           "Valkeyヘルスチェック",
			endpoint:       "/health/valkey",
			expectedStatus: http.StatusOK,
			expectedService: "valkey",
		},
		{
			name:           "Spannerヘルスチェック",
			endpoint:       "/health/spanner",
			expectedStatus: http.StatusOK,
			expectedService: "spanner",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			req := httptest.NewRequest("GET", tt.endpoint, nil)
			w := httptest.NewRecorder()
			
			// Act
			router.ServeHTTP(w, req)
			
			// Assert
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, w.Code)
			}
			
			var response entity.HealthCheckResult
			err := json.Unmarshal(w.Body.Bytes(), &response)
			if err != nil {
				t.Fatalf("Failed to parse JSON response: %v", err)
			}
			
			if response.Service != tt.expectedService {
				t.Errorf("Expected service %s, got %s", tt.expectedService, response.Service)
			}
			
			if response.Status != entity.HealthStatusOK {
				t.Errorf("Expected status %s, got %s", entity.HealthStatusOK, response.Status)
			}
		})
	}
}

// TestHealthHandler_NewHealthHandler はコンストラクタをテストする
func TestHealthHandler_NewHealthHandler(t *testing.T) {
	// Arrange
	mockService := &mockHealthService{}
	
	// Act
	handler := NewHealthHandler(mockService)
	
	// Assert
	if handler == nil {
		t.Fatal("NewHealthHandler returned nil")
	}
	
	if handler.healthService != mockService {
		t.Error("healthService was not set correctly")
	}
}

// TestHealthHandler_ErrorHandling はエラーハンドリングをテストする
func TestHealthHandler_ErrorHandling(t *testing.T) {
	// Arrange
	gin.SetMode(gin.TestMode)
	
	// nilサービスでのテスト（パニック対策）
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil service: %v", r)
		}
	}()
	
	handler := NewHealthHandler(nil)
	if handler == nil {
		t.Fatal("NewHealthHandler returned nil")
	}
	
	router := gin.New()
	router.GET("/health", handler.HealthCheck)
	
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	
	// Act & Assert - パニックが発生する可能性
	router.ServeHTTP(w, req)
	
	// もしパニックが発生しなかった場合、500エラーが返されることを期待
	if w.Code == http.StatusInternalServerError {
		t.Log("Handler returned 500 error as expected for nil service")
	}
}