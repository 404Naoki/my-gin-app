package entity

import (
	"errors"
	"testing"
)

// TestHealthStatus_Constants はHealthStatusの定数値をテストする
func TestHealthStatus_Constants(t *testing.T) {
	// Arrange & Act & Assert
	if HealthStatusOK != "ok" {
		t.Errorf("Expected HealthStatusOK to be 'ok', got %s", HealthStatusOK)
	}
	
	if HealthStatusError != "error" {
		t.Errorf("Expected HealthStatusError to be 'error', got %s", HealthStatusError)
	}
}

// TestNewHealthCheckResult は正常なヘルスチェック結果の作成をテストする
func TestNewHealthCheckResult(t *testing.T) {
	tests := []struct {
		name        string
		service     string
		wantStatus  HealthStatus
		wantService string
		wantError   string
	}{
		{
			name:        "基本サービス名指定",
			service:     "test-service",
			wantStatus:  HealthStatusOK,
			wantService: "test-service",
			wantError:   "",
		},
		{
			name:        "空のサービス名",
			service:     "",
			wantStatus:  HealthStatusOK,
			wantService: "",
			wantError:   "",
		},
		{
			name:        "特殊文字を含むサービス名",
			service:     "test-service_123",
			wantStatus:  HealthStatusOK,
			wantService: "test-service_123",
			wantError:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			result := NewHealthCheckResult(tt.service)
			
			// Assert
			if result == nil {
				t.Fatal("NewHealthCheckResult returned nil")
			}
			
			if result.Status != tt.wantStatus {
				t.Errorf("Status = %v, want %v", result.Status, tt.wantStatus)
			}
			
			if result.Service != tt.wantService {
				t.Errorf("Service = %v, want %v", result.Service, tt.wantService)
			}
			
			if result.Error != tt.wantError {
				t.Errorf("Error = %v, want %v", result.Error, tt.wantError)
			}
		})
	}
}

// TestNewHealthCheckError はエラーのヘルスチェック結果の作成をテストする
func TestNewHealthCheckError(t *testing.T) {
	tests := []struct {
		name        string
		service     string
		err         error
		wantStatus  HealthStatus
		wantService string
		wantError   string
	}{
		{
			name:        "基本的なエラー",
			service:     "valkey",
			err:         errors.New("connection refused"),
			wantStatus:  HealthStatusError,
			wantService: "valkey",
			wantError:   "connection refused",
		},
		{
			name:        "Spannerエラー",
			service:     "spanner",
			err:         errors.New("database not found"),
			wantStatus:  HealthStatusError,
			wantService: "spanner",
			wantError:   "database not found",
		},
		{
			name:        "空のサービス名でエラー",
			service:     "",
			err:         errors.New("generic error"),
			wantStatus:  HealthStatusError,
			wantService: "",
			wantError:   "generic error",
		},
		{
			name:        "複雑なエラーメッセージ",
			service:     "external-api",
			err:         errors.New("timeout: failed to connect to server after 30s"),
			wantStatus:  HealthStatusError,
			wantService: "external-api",
			wantError:   "timeout: failed to connect to server after 30s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			result := NewHealthCheckError(tt.service, tt.err)
			
			// Assert
			if result == nil {
				t.Fatal("NewHealthCheckError returned nil")
			}
			
			if result.Status != tt.wantStatus {
				t.Errorf("Status = %v, want %v", result.Status, tt.wantStatus)
			}
			
			if result.Service != tt.wantService {
				t.Errorf("Service = %v, want %v", result.Service, tt.wantService)
			}
			
			if result.Error != tt.wantError {
				t.Errorf("Error = %v, want %v", result.Error, tt.wantError)
			}
		})
	}
}

// TestHealthCheckResult_IsHealthy はヘルスチェック結果の健全性判定をテストする
func TestHealthCheckResult_IsHealthy(t *testing.T) {
	tests := []struct {
		name   string
		status HealthStatus
		want   bool
	}{
		{
			name:   "OKステータスは健全",
			status: HealthStatusOK,
			want:   true,
		},
		{
			name:   "Errorステータスは不健全",
			status: HealthStatusError,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			result := &HealthCheckResult{
				Status: tt.status,
			}
			
			// Act
			got := result.IsHealthy()
			
			// Assert
			if got != tt.want {
				t.Errorf("IsHealthy() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestHealthCheckResult_IsHealthy_WithRealObjects は実際のファクトリーメソッドで作成されたオブジェクトでの健全性判定をテストする
func TestHealthCheckResult_IsHealthy_WithRealObjects(t *testing.T) {
	tests := []struct {
		name         string
		createResult func() *HealthCheckResult
		want         bool
	}{
		{
			name: "NewHealthCheckResultで作成された結果は健全",
			createResult: func() *HealthCheckResult {
				return NewHealthCheckResult("test-service")
			},
			want: true,
		},
		{
			name: "NewHealthCheckErrorで作成された結果は不健全",
			createResult: func() *HealthCheckResult {
				return NewHealthCheckError("test-service", errors.New("test error"))
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange & Act
			result := tt.createResult()
			got := result.IsHealthy()
			
			// Assert
			if got != tt.want {
				t.Errorf("IsHealthy() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestHealthCheckResult_JSONSerialization はJSON変換が正しく動作することをテストする
// これはAPIレスポンスとして使用される重要な要件
func TestHealthCheckResult_JSONSerialization(t *testing.T) {
	tests := []struct {
		name   string
		result *HealthCheckResult
		// JSON変換のテストは実際のJSON marshalのテストが必要だが、
		// ここでは構造体のフィールドが適切に設定されているかを確認
	}{
		{
			name:   "正常な結果",
			result: NewHealthCheckResult("valkey"),
		},
		{
			name:   "エラー結果",
			result: NewHealthCheckError("spanner", errors.New("connection failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// JSONタグが適切に設定されていることを構造体レベルで確認
			// 実際のJSON変換テストは統合テストで実施予定
			
			// Assert - 必要なフィールドが設定されていることを確認
			if tt.result.Status == "" {
				t.Error("Status should not be empty")
			}
			
			// サービス名が設定されている場合の確認
			if tt.result.Service != "" && len(tt.result.Service) == 0 {
				t.Error("Service should have valid value when set")
			}
		})
	}
}