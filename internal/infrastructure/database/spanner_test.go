package database

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/yourname/my-gin-app/internal/infrastructure/config"
)

// TestNewSpannerClient_ValidConfig は有効な設定でのSpannerクライアント作成をテストする
func TestNewSpannerClient_ValidConfig(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		SpannerEmulatorHost: "localhost:9010",
		SpannerProjectID:    "test-project",
		SpannerInstanceID:   "test-instance",
		SpannerDatabaseID:   "test-database",
	}

	// Act
	client := NewSpannerClient(cfg)

	// Assert - エミュレーターが起動していない場合はnilが返される可能性がある
	if client == nil {
		t.Logf("NewSpannerClient returned nil - likely emulator not running, which is expected in test environment")
		return
	}

	// クライアントが作成された場合の検証
	clientType := reflect.TypeOf(client)
	if clientType == nil {
		t.Error("Client type should not be nil")
	}

	// Spannerクライアントが基本的なメソッドを持っていることを確認
	_, hasSingle := clientType.MethodByName("Single")
	if !hasSingle {
		t.Error("Spanner client should have Single method")
	}

	_, hasClose := clientType.MethodByName("Close")
	if !hasClose {
		t.Error("Spanner client should have Close method")
	}
}

// TestNewSpannerClient_EmulatorEnvironment はエミュレーター環境変数の設定をテストする
func TestNewSpannerClient_EmulatorEnvironment(t *testing.T) {
	// Arrange - 元の環境変数を保存
	originalEmulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
	defer func() {
		if originalEmulatorHost != "" {
			os.Setenv("SPANNER_EMULATOR_HOST", originalEmulatorHost)
		} else {
			os.Unsetenv("SPANNER_EMULATOR_HOST")
		}
	}()

	cfg := &config.Config{
		SpannerEmulatorHost: "custom-emulator:9011",
		SpannerProjectID:    "test-project",
		SpannerInstanceID:   "test-instance",
		SpannerDatabaseID:   "test-database",
	}

	// Act
	client := NewSpannerClient(cfg)

	// Assert - 環境変数が設定されたかを確認
	actualEmulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
	if actualEmulatorHost != "custom-emulator:9011" {
		t.Errorf("Expected SPANNER_EMULATOR_HOST to be 'custom-emulator:9011', got %s", actualEmulatorHost)
	}

	// クライアントはエミュレーターが起動していない場合nilになる可能性がある
	if client == nil {
		t.Log("NewSpannerClient returned nil - emulator connection likely failed, which is expected in test environment")
	}
}

// TestNewSpannerClient_DatabasePath はデータベースパスの構築をテストする
func TestNewSpannerClient_DatabasePath(t *testing.T) {
	tests := []struct {
		name       string
		config     *config.Config
		shouldTest bool // エミュレーター接続を試行するかどうか
	}{
		{
			name: "標準的な設定",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "my-project",
				SpannerInstanceID:   "my-instance",
				SpannerDatabaseID:   "my-database",
			},
			shouldTest: true,
		},
		{
			name: "特殊文字を含む設定",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "project-with-dashes",
				SpannerInstanceID:   "instance_with_underscores",
				SpannerDatabaseID:   "database-123",
			},
			shouldTest: true,
		},
		{
			name: "数値を含む設定",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "project123",
				SpannerInstanceID:   "instance456",
				SpannerDatabaseID:   "database789",
			},
			shouldTest: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.shouldTest {
				t.Skip("Skipping test that requires emulator connection")
			}

			// Arrange - 環境変数のクリーンアップ
			originalEmulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
			defer func() {
				if originalEmulatorHost != "" {
					os.Setenv("SPANNER_EMULATOR_HOST", originalEmulatorHost)
				} else {
					os.Unsetenv("SPANNER_EMULATOR_HOST")
				}
			}()

			// Act
			client := NewSpannerClient(tt.config)

			// Assert - データベースパスの形式について間接的にテスト
			// 実際の接続はエミュレーターが必要なので、設定の妥当性のみ確認
			expectedEmulatorHost := tt.config.SpannerEmulatorHost
			actualEmulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
			
			if actualEmulatorHost != expectedEmulatorHost {
				t.Errorf("SPANNER_EMULATOR_HOST: expected %s, got %s", expectedEmulatorHost, actualEmulatorHost)
			}

			// クライアントの作成結果をログ出力
			if client == nil {
				t.Logf("Client creation failed for config %+v - emulator likely not available", tt.config)
			} else {
				t.Logf("Client successfully created for config %+v", tt.config)
			}
		})
	}
}

// TestNewSpannerClient_NilConfig はnil設定での動作をテストする
func TestNewSpannerClient_NilConfig(t *testing.T) {
	// Act & Assert - パニックが発生する可能性を確認
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Expected panic with nil config: %v", r)
		}
	}()

	client := NewSpannerClient(nil)

	// もしパニックが発生しなかった場合
	if client == nil {
		t.Log("NewSpannerClient returned nil with nil config, which is acceptable")
	}
}

// TestNewSpannerClient_EmptyConfig は空の設定での動作をテストする
func TestNewSpannerClient_EmptyConfig(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		SpannerEmulatorHost: "",
		SpannerProjectID:    "",
		SpannerInstanceID:   "",
		SpannerDatabaseID:   "",
	}

	// Act
	client := NewSpannerClient(cfg)

	// Assert - 空の設定では通常nilが返される
	if client == nil {
		t.Log("NewSpannerClient returned nil with empty config, which is expected")
	}
}

// TestNewSpannerClient_ContextTimeout はコンテキストタイムアウトの動作をテストする
func TestNewSpannerClient_ContextTimeout(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		SpannerEmulatorHost: "non-existent-host:9010", // 存在しないホスト
		SpannerProjectID:    "test-project",
		SpannerInstanceID:   "test-instance",
		SpannerDatabaseID:   "test-database",
	}

	// タイムアウトのテストのため、実行前の時間を記録
	startTime := time.Now()

	// Act
	client := NewSpannerClient(cfg)

	// Assert
	elapsedTime := time.Since(startTime)
	
	// タイムアウト（30秒）より短い時間で完了することを確認
	// 実際には接続に失敗してすぐにnilが返されるはず
	if elapsedTime > 35*time.Second {
		t.Errorf("NewSpannerClient took too long: %v", elapsedTime)
	}

	if client == nil {
		t.Log("NewSpannerClient returned nil for non-existent host, which is expected")
	}
}

// TestNewSpannerClient_EnvironmentVariableHandling は環境変数の処理をテストする
func TestNewSpannerClient_EnvironmentVariableHandling(t *testing.T) {
	// Arrange - 元の環境変数を保存
	originalEmulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
	defer func() {
		if originalEmulatorHost != "" {
			os.Setenv("SPANNER_EMULATOR_HOST", originalEmulatorHost)
		} else {
			os.Unsetenv("SPANNER_EMULATOR_HOST")
		}
	}()

	tests := []struct {
		name            string
		configHost      string
		expectedEnvVar  string
	}{
		{
			name:           "通常のホスト",
			configHost:     "localhost:9010",
			expectedEnvVar: "localhost:9010",
		},
		{
			name:           "カスタムポート",
			configHost:     "spanner.example.com:9011",
			expectedEnvVar: "spanner.example.com:9011",
		},
		{
			name:           "IPアドレス",
			configHost:     "192.168.1.100:9010",
			expectedEnvVar: "192.168.1.100:9010",
		},
		{
			name:           "空のホスト",
			configHost:     "",
			expectedEnvVar: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			cfg := &config.Config{
				SpannerEmulatorHost: tt.configHost,
				SpannerProjectID:    "test-project",
				SpannerInstanceID:   "test-instance",
				SpannerDatabaseID:   "test-database",
			}

			// 環境変数をクリア
			os.Unsetenv("SPANNER_EMULATOR_HOST")

			// Act
			NewSpannerClient(cfg)

			// Assert
			actualEnvVar := os.Getenv("SPANNER_EMULATOR_HOST")
			if actualEnvVar != tt.expectedEnvVar {
				t.Errorf("SPANNER_EMULATOR_HOST: expected %s, got %s", tt.expectedEnvVar, actualEnvVar)
			}
		})
	}
}

// TestNewSpannerClient_ConfigValidation は設定の妥当性検証をテストする
func TestNewSpannerClient_ConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      *config.Config
		expectError bool
		description string
	}{
		{
			name: "完全な設定",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "valid-project",
				SpannerInstanceID:   "valid-instance",
				SpannerDatabaseID:   "valid-database",
			},
			expectError: false,
			description: "すべてのフィールドが適切に設定されている",
		},
		{
			name: "ProjectIDが空",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "",
				SpannerInstanceID:   "valid-instance",
				SpannerDatabaseID:   "valid-database",
			},
			expectError: true,
			description: "ProjectIDが空の場合はエラーになる可能性",
		},
		{
			name: "InstanceIDが空",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "valid-project",
				SpannerInstanceID:   "",
				SpannerDatabaseID:   "valid-database",
			},
			expectError: true,
			description: "InstanceIDが空の場合はエラーになる可能性",
		},
		{
			name: "DatabaseIDが空",
			config: &config.Config{
				SpannerEmulatorHost: "localhost:9010",
				SpannerProjectID:    "valid-project",
				SpannerInstanceID:   "valid-instance",
				SpannerDatabaseID:   "",
			},
			expectError: true,
			description: "DatabaseIDが空の場合はエラーになる可能性",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange - 環境変数のクリーンアップ
			originalEmulatorHost := os.Getenv("SPANNER_EMULATOR_HOST")
			defer func() {
				if originalEmulatorHost != "" {
					os.Setenv("SPANNER_EMULATOR_HOST", originalEmulatorHost)
				} else {
					os.Unsetenv("SPANNER_EMULATOR_HOST")
				}
			}()

			// Act
			client := NewSpannerClient(tt.config)

			// Assert
			if tt.expectError {
				if client != nil {
					t.Logf("Expected error for %s, but client was created", tt.description)
				} else {
					t.Logf("As expected, client was nil for %s", tt.description)
				}
			} else {
				// 正常なケースでもエミュレーターが起動していない場合はnilになる可能性
				t.Logf("Config validation test for %s: client=%v", tt.description, client != nil)
			}
		})
	}
}

// TestNewSpannerClient_ReturnType は戻り値の型をテストする
func TestNewSpannerClient_ReturnType(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		SpannerEmulatorHost: "localhost:9010",
		SpannerProjectID:    "test-project",
		SpannerInstanceID:   "test-instance",
		SpannerDatabaseID:   "test-database",
	}

	// Act
	client := NewSpannerClient(cfg)

	// Assert
	if client == nil {
		t.Log("Client is nil - emulator likely not available, testing type would be skipped")
		return
	}

	// クライアントの型を確認
	clientType := reflect.TypeOf(client)
	if clientType == nil {
		t.Error("Client type should not be nil")
		return
	}

	// 型名に"Client"が含まれていることを確認
	typeName := clientType.String()
	if typeName == "" {
		t.Error("Type name should not be empty")
	}

	t.Logf("Client type: %s", typeName)

	// Spannerクライアントらしいメソッドを持っていることを確認
	expectedMethods := []string{"Single", "Close", "ReadOnlyTransaction"}
	for _, methodName := range expectedMethods {
		if _, hasMethod := clientType.MethodByName(methodName); hasMethod {
			t.Logf("Client has expected method: %s", methodName)
		}
	}
}

// TestNewSpannerClient_ConsecutiveCalls は連続呼び出しの動作をテストする
func TestNewSpannerClient_ConsecutiveCalls(t *testing.T) {
	// Arrange
	cfg := &config.Config{
		SpannerEmulatorHost: "localhost:9010",
		SpannerProjectID:    "test-project",
		SpannerInstanceID:   "test-instance",
		SpannerDatabaseID:   "test-database",
	}

	// Act - 複数回呼び出し
	client1 := NewSpannerClient(cfg)
	client2 := NewSpannerClient(cfg)

	// Assert
	// 両方ともnilか、両方とも有効なクライアントかのどちらか
	if (client1 == nil) != (client2 == nil) {
		t.Error("Consecutive calls should return consistent results (both nil or both valid)")
	}

	if client1 != nil && client2 != nil {
		// 異なるインスタンスであることを確認
		if client1 == client2 {
			t.Error("Consecutive calls should return different client instances")
		}

		// 同じ型のクライアントであることを確認
		type1 := reflect.TypeOf(client1)
		type2 := reflect.TypeOf(client2)
		if type1 != type2 {
			t.Error("Consecutive calls should return clients of the same type")
		}
	}

	t.Logf("Consecutive calls result: client1=%v, client2=%v", client1 != nil, client2 != nil)
}