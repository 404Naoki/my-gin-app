package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/yourname/my-gin-app/internal/application"
	"github.com/yourname/my-gin-app/internal/domain/entity"
	"github.com/yourname/my-gin-app/internal/domain/repository"
)

// MockHealthRepository はHealthRepositoryのモック実装
type MockHealthRepository struct {
	valkeyResult  *entity.HealthCheckResult
	spannerResult *entity.HealthCheckResult
}

// インターフェースの実装を保証
var _ repository.HealthRepository = (*MockHealthRepository)(nil)

func (m *MockHealthRepository) CheckValkey(ctx context.Context) *entity.HealthCheckResult {
	return m.valkeyResult
}

func (m *MockHealthRepository) CheckSpanner(ctx context.Context) *entity.HealthCheckResult {
	return m.spannerResult
}

// TestNewHealthService はHealthServiceのコンストラクタをテストする
func TestNewHealthService(t *testing.T) {
	// Arrange
	mockRepo := &MockHealthRepository{}

	// Act
	service := NewHealthService(mockRepo)

	// Assert
	if service == nil {
		t.Fatal("NewHealthService returned nil")
	}

	// インターフェースが実装されていることを確認
	var _ application.HealthService = service

	// 型アサーションで実際の実装を確認
	healthService, ok := service.(*healthService)
	if !ok {
		t.Fatal("NewHealthService did not return *healthService")
	}

	if healthService.healthRepo != mockRepo {
		t.Error("healthRepo was not set correctly")
	}
}

// TestHealthService_BasicHealthCheck は基本ヘルスチェックをテストする
func TestHealthService_BasicHealthCheck(t *testing.T) {
	// Arrange
	mockRepo := &MockHealthRepository{}
	service := NewHealthService(mockRepo)
	ctx := context.Background()

	// Act
	result := service.BasicHealthCheck(ctx)

	// Assert
	if result == nil {
		t.Fatal("BasicHealthCheck returned nil")
	}

	if result.Status != entity.HealthStatusOK {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusOK, result.Status)
	}

	if result.Service != "" {
		t.Errorf("Expected empty service, got %s", result.Service)
	}

	if result.Error != "" {
		t.Errorf("Expected no error, got %s", result.Error)
	}

	if !result.IsHealthy() {
		t.Error("BasicHealthCheck should always return healthy result")
	}
}

// TestHealthService_ValkeyHealthCheck_Success はValkeyヘルスチェック成功ケースをテストする
func TestHealthService_ValkeyHealthCheck_Success(t *testing.T) {
	// Arrange
	expectedResult := entity.NewHealthCheckResult("valkey")
	mockRepo := &MockHealthRepository{
		valkeyResult: expectedResult,
	}
	service := NewHealthService(mockRepo)
	ctx := context.Background()

	// Act
	result := service.ValkeyHealthCheck(ctx)

	// Assert
	if result == nil {
		t.Fatal("ValkeyHealthCheck returned nil")
	}

	if result != expectedResult {
		t.Error("ValkeyHealthCheck should return the same result as repository")
	}

	if result.Status != entity.HealthStatusOK {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusOK, result.Status)
	}

	if result.Service != "valkey" {
		t.Errorf("Expected service 'valkey', got %s", result.Service)
	}

	if !result.IsHealthy() {
		t.Error("Expected healthy result")
	}
}

// TestHealthService_ValkeyHealthCheck_Error はValkeyヘルスチェックエラーケースをテストする
func TestHealthService_ValkeyHealthCheck_Error(t *testing.T) {
	// Arrange
	expectedError := errors.New("valkey connection failed")
	expectedResult := entity.NewHealthCheckError("valkey", expectedError)
	mockRepo := &MockHealthRepository{
		valkeyResult: expectedResult,
	}
	service := NewHealthService(mockRepo)
	ctx := context.Background()

	// Act
	result := service.ValkeyHealthCheck(ctx)

	// Assert
	if result == nil {
		t.Fatal("ValkeyHealthCheck returned nil")
	}

	if result != expectedResult {
		t.Error("ValkeyHealthCheck should return the same result as repository")
	}

	if result.Status != entity.HealthStatusError {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusError, result.Status)
	}

	if result.Service != "valkey" {
		t.Errorf("Expected service 'valkey', got %s", result.Service)
	}

	if result.Error != expectedError.Error() {
		t.Errorf("Expected error %s, got %s", expectedError.Error(), result.Error)
	}

	if result.IsHealthy() {
		t.Error("Expected unhealthy result")
	}
}

// TestHealthService_SpannerHealthCheck_Success はSpannerヘルスチェック成功ケースをテストする
func TestHealthService_SpannerHealthCheck_Success(t *testing.T) {
	// Arrange
	expectedResult := entity.NewHealthCheckResult("spanner")
	mockRepo := &MockHealthRepository{
		spannerResult: expectedResult,
	}
	service := NewHealthService(mockRepo)
	ctx := context.Background()

	// Act
	result := service.SpannerHealthCheck(ctx)

	// Assert
	if result == nil {
		t.Fatal("SpannerHealthCheck returned nil")
	}

	if result != expectedResult {
		t.Error("SpannerHealthCheck should return the same result as repository")
	}

	if result.Status != entity.HealthStatusOK {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusOK, result.Status)
	}

	if result.Service != "spanner" {
		t.Errorf("Expected service 'spanner', got %s", result.Service)
	}

	if !result.IsHealthy() {
		t.Error("Expected healthy result")
	}
}

// TestHealthService_SpannerHealthCheck_Error はSpannerヘルスチェックエラーケースをテストする
func TestHealthService_SpannerHealthCheck_Error(t *testing.T) {
	// Arrange
	expectedError := errors.New("spanner database not found")
	expectedResult := entity.NewHealthCheckError("spanner", expectedError)
	mockRepo := &MockHealthRepository{
		spannerResult: expectedResult,
	}
	service := NewHealthService(mockRepo)
	ctx := context.Background()

	// Act
	result := service.SpannerHealthCheck(ctx)

	// Assert
	if result == nil {
		t.Fatal("SpannerHealthCheck returned nil")
	}

	if result != expectedResult {
		t.Error("SpannerHealthCheck should return the same result as repository")
	}

	if result.Status != entity.HealthStatusError {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusError, result.Status)
	}

	if result.Service != "spanner" {
		t.Errorf("Expected service 'spanner', got %s", result.Service)
	}

	if result.Error != expectedError.Error() {
		t.Errorf("Expected error %s, got %s", expectedError.Error(), result.Error)
	}

	if result.IsHealthy() {
		t.Error("Expected unhealthy result")
	}
}

// TestHealthService_ContextPropagation はコンテキストの伝播をテストする
func TestHealthService_ContextPropagation(t *testing.T) {
	// Arrange
	mockRepo := &MockHealthRepository{
		valkeyResult:  entity.NewHealthCheckResult("valkey"),
		spannerResult: entity.NewHealthCheckResult("spanner"),
	}
	service := NewHealthService(mockRepo)

	// キャンセル済みコンテキストでテスト
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act & Assert - コンテキストが適切に伝播されることを確認
	// 実際のテストではmockがコンテキストを受け取ることを確認

	basicResult := service.BasicHealthCheck(ctx)
	if basicResult == nil {
		t.Error("BasicHealthCheck should handle cancelled context gracefully")
	}

	valkeyResult := service.ValkeyHealthCheck(ctx)
	if valkeyResult == nil {
		t.Error("ValkeyHealthCheck should handle cancelled context gracefully")
	}

	spannerResult := service.SpannerHealthCheck(ctx)
	if spannerResult == nil {
		t.Error("SpannerHealthCheck should handle cancelled context gracefully")
	}
}

// TestHealthService_AllMethods は全メソッドの存在を確認する
func TestHealthService_AllMethods(t *testing.T) {
	// Arrange
	mockRepo := &MockHealthRepository{
		valkeyResult:  entity.NewHealthCheckResult("valkey"),
		spannerResult: entity.NewHealthCheckResult("spanner"),
	}
	service := NewHealthService(mockRepo)
	ctx := context.Background()

	// Act & Assert - 全メソッドが実装されていることを確認
	tests := []struct {
		name   string
		method func() *entity.HealthCheckResult
	}{
		{
			name:   "BasicHealthCheck",
			method: func() *entity.HealthCheckResult { return service.BasicHealthCheck(ctx) },
		},
		{
			name:   "ValkeyHealthCheck",
			method: func() *entity.HealthCheckResult { return service.ValkeyHealthCheck(ctx) },
		},
		{
			name:   "SpannerHealthCheck",
			method: func() *entity.HealthCheckResult { return service.SpannerHealthCheck(ctx) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.method()
			if result == nil {
				t.Errorf("%s returned nil", tt.name)
			}
		})
	}
}

// TestHealthService_NilRepository はnilリポジトリでのテストをする
func TestHealthService_NilRepository(t *testing.T) {
	// Act & Assert - nilリポジトリでパニックが発生する可能性を確認
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil repository: %v", r)
		}
	}()

	// この呼び出しがパニックを引き起こす可能性がある
	service := NewHealthService(nil)
	if service == nil {
		t.Fatal("NewHealthService returned nil")
	}

	// 実際のメソッド呼び出しでパニックが発生する可能性
	ctx := context.Background()
	
	// BasicHealthCheckは安全（リポジトリを使用しない）
	basicResult := service.BasicHealthCheck(ctx)
	if basicResult == nil {
		t.Error("BasicHealthCheck should work even with nil repository")
	}
}

// TestHealthService_Interface はHealthServiceインターフェースの実装を確認する
func TestHealthService_Interface(t *testing.T) {
	// Arrange
	mockRepo := &MockHealthRepository{
		valkeyResult:  entity.NewHealthCheckResult("valkey"),
		spannerResult: entity.NewHealthCheckResult("spanner"),
	}
	service := NewHealthService(mockRepo)

	// Act & Assert - インターフェースが実装されていることを確認
	var _ application.HealthService = service

	// すべてのメソッドが定義されていることをコンパイル時にチェック
	ctx := context.Background()
	
	// メソッドの存在確認
	if service.BasicHealthCheck(ctx) == nil {
		t.Error("BasicHealthCheck method not properly implemented")
	}
	
	if service.ValkeyHealthCheck(ctx) == nil {
		t.Error("ValkeyHealthCheck method not properly implemented")
	}
	
	if service.SpannerHealthCheck(ctx) == nil {
		t.Error("SpannerHealthCheck method not properly implemented")
	}
}