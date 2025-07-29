package config

import (
	"os"
	"reflect"
	"testing"
)

// TestLoad_DefaultValues はデフォルト値での設定読み込みをテストする
func TestLoad_DefaultValues(t *testing.T) {
	// Arrange - 環境変数をクリア（テスト環境の確保）
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	// Act
	config := Load()

	// Assert
	if config == nil {
		t.Fatal("Load returned nil")
	}

	// デフォルト値の検証
	expectedDefaults := map[string]interface{}{
		"GinMode":              "debug",
		"Port":                 "8080",
		"ValkeyHost":           "localhost",
		"ValkeyPort":           "6379",
		"ValkeyPassword":       "",
		"SpannerEmulatorHost":  "localhost:9010",
		"SpannerProjectID":     "test-project",
		"SpannerInstanceID":    "test-instance",
		"SpannerDatabaseID":    "test-database",
	}

	configValue := reflect.ValueOf(config).Elem()
	configType := configValue.Type()

	for i := 0; i < configValue.NumField(); i++ {
		field := configType.Field(i)
		fieldValue := configValue.Field(i)

		if expectedValue, exists := expectedDefaults[field.Name]; exists {
			if field.Name == "CORSOrigins" {
				// CORSOriginsは特別処理
				continue
			}

			actualValue := fieldValue.String()
			if actualValue != expectedValue {
				t.Errorf("Field %s: expected %v, got %v", field.Name, expectedValue, actualValue)
			}
		}
	}

	// CORSOriginsのデフォルト値検証
	expectedCORSOrigins := []string{"http://localhost:3000", "http://localhost:8080"}
	if !reflect.DeepEqual(config.CORSOrigins, expectedCORSOrigins) {
		t.Errorf("CORSOrigins: expected %v, got %v", expectedCORSOrigins, config.CORSOrigins)
	}
}

// TestLoad_EnvironmentVariables は環境変数での設定読み込みをテストする
func TestLoad_EnvironmentVariables(t *testing.T) {
	// Arrange - 環境変数をクリア
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	// テスト用環境変数を設定
	testEnvs := map[string]string{
		"GIN_MODE":               "release",
		"PORT":                   "9090",
		"VALKEY_HOST":            "redis.example.com",
		"VALKEY_PORT":            "6380",
		"VALKEY_PASSWORD":        "secret123",
		"SPANNER_EMULATOR_HOST":  "spanner.example.com:9011",
		"SPANNER_PROJECT_ID":     "prod-project",
		"SPANNER_INSTANCE_ID":    "prod-instance",
		"SPANNER_DATABASE_ID":    "prod-database",
		"CORS_ORIGINS":           "https://example.com,https://api.example.com,http://localhost:3001",
	}

	for key, value := range testEnvs {
		os.Setenv(key, value)
	}

	// Act
	config := Load()

	// Assert
	if config == nil {
		t.Fatal("Load returned nil")
	}

	// 環境変数値の検証
	if config.GinMode != "release" {
		t.Errorf("GinMode: expected 'release', got %s", config.GinMode)
	}

	if config.Port != "9090" {
		t.Errorf("Port: expected '9090', got %s", config.Port)
	}

	if config.ValkeyHost != "redis.example.com" {
		t.Errorf("ValkeyHost: expected 'redis.example.com', got %s", config.ValkeyHost)
	}

	if config.ValkeyPort != "6380" {
		t.Errorf("ValkeyPort: expected '6380', got %s", config.ValkeyPort)
	}

	if config.ValkeyPassword != "secret123" {
		t.Errorf("ValkeyPassword: expected 'secret123', got %s", config.ValkeyPassword)
	}

	if config.SpannerEmulatorHost != "spanner.example.com:9011" {
		t.Errorf("SpannerEmulatorHost: expected 'spanner.example.com:9011', got %s", config.SpannerEmulatorHost)
	}

	if config.SpannerProjectID != "prod-project" {
		t.Errorf("SpannerProjectID: expected 'prod-project', got %s", config.SpannerProjectID)
	}

	if config.SpannerInstanceID != "prod-instance" {
		t.Errorf("SpannerInstanceID: expected 'prod-instance', got %s", config.SpannerInstanceID)
	}

	if config.SpannerDatabaseID != "prod-database" {
		t.Errorf("SpannerDatabaseID: expected 'prod-database', got %s", config.SpannerDatabaseID)
	}

	// CORSOrigins の検証
	expectedCORSOrigins := []string{
		"https://example.com",
		"https://api.example.com",
		"http://localhost:3001",
	}
	if !reflect.DeepEqual(config.CORSOrigins, expectedCORSOrigins) {
		t.Errorf("CORSOrigins: expected %v, got %v", expectedCORSOrigins, config.CORSOrigins)
	}
}

// TestLoad_CORSOrigins_VariousFormats はCORSOrigins設定の様々な形式をテストする
func TestLoad_CORSOrigins_VariousFormats(t *testing.T) {
	tests := []struct {
		name           string
		corsOriginsEnv string
		expected       []string
	}{
		{
			name:           "単一オリジン",
			corsOriginsEnv: "https://example.com",
			expected:       []string{"https://example.com"},
		},
		{
			name:           "複数オリジン（カンマ区切り）",
			corsOriginsEnv: "https://example.com,http://localhost:3000",
			expected:       []string{"https://example.com", "http://localhost:3000"},
		},
		{
			name:           "スペース含みカンマ区切り",
			corsOriginsEnv: "https://example.com, http://localhost:3000 , https://api.example.com",
			expected:       []string{"https://example.com", "http://localhost:3000", "https://api.example.com"},
		},
		{
			name:           "空の値（デフォルト値が使用される）",
			corsOriginsEnv: "",
			expected:       []string{"http://localhost:3000", "http://localhost:8080"},
		},
		{
			name:           "カンマのみ",
			corsOriginsEnv: ",",
			expected:       []string{"", ""},
		},
		{
			name:           "複数カンマ",
			corsOriginsEnv: "https://example.com,,http://localhost:3000",
			expected:       []string{"https://example.com", "", "http://localhost:3000"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			originalEnvs := clearAllTestEnvironmentVariables()
			defer restoreEnvironmentVariables(originalEnvs)

			os.Setenv("CORS_ORIGINS", tt.corsOriginsEnv)

			// Act
			config := Load()

			// Assert
			if !reflect.DeepEqual(config.CORSOrigins, tt.expected) {
				t.Errorf("CORSOrigins: expected %v, got %v", tt.expected, config.CORSOrigins)
			}
		})
	}
}

// TestGetEnv_DefaultValue はgetEnv関数のデフォルト値動作をテストする
func TestGetEnv_DefaultValue(t *testing.T) {
	// Arrange
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	testKey := "TEST_NONEXISTENT_KEY"
	expectedDefault := "default_value"

	// 環境変数が存在しないことを確認
	os.Unsetenv(testKey)

	// Act
	result := getEnv(testKey, expectedDefault)

	// Assert
	if result != expectedDefault {
		t.Errorf("getEnv: expected %s, got %s", expectedDefault, result)
	}
}

// TestGetEnv_EnvironmentValue はgetEnv関数の環境変数値取得をテストする
func TestGetEnv_EnvironmentValue(t *testing.T) {
	// Arrange
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	testKey := "TEST_EXISTING_KEY"
	testValue := "environment_value"
	defaultValue := "default_value"

	os.Setenv(testKey, testValue)

	// Act
	result := getEnv(testKey, defaultValue)

	// Assert
	if result != testValue {
		t.Errorf("getEnv: expected %s, got %s", testValue, result)
	}
}

// TestGetEnv_EmptyEnvironmentValue は空の環境変数値の処理をテストする
func TestGetEnv_EmptyEnvironmentValue(t *testing.T) {
	// Arrange
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	testKey := "TEST_EMPTY_KEY"
	defaultValue := "default_value"

	os.Setenv(testKey, "")

	// Act
	result := getEnv(testKey, defaultValue)

	// Assert
	// 空文字列の場合はデフォルト値が返される
	if result != defaultValue {
		t.Errorf("getEnv with empty value: expected %s, got %s", defaultValue, result)
	}
}

// TestConfig_StructureIntegrity は設定構造体の整合性をテストする
func TestConfig_StructureIntegrity(t *testing.T) {
	// Arrange
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	// Act
	config := Load()

	// Assert
	if config == nil {
		t.Fatal("Load returned nil")
	}

	// 構造体のフィールドが適切に初期化されていることを確認
	configValue := reflect.ValueOf(config).Elem()
	configType := configValue.Type()

	for i := 0; i < configValue.NumField(); i++ {
		field := configType.Field(i)
		fieldValue := configValue.Field(i)

		// すべてのフィールドが初期化されている（ゼロ値でない、またはCORSOriginsの場合は配列が初期化されている）ことを確認
		if field.Name == "CORSOrigins" {
			if fieldValue.Len() == 0 {
				t.Errorf("Field %s should be initialized with default values", field.Name)
			}
		} else {
			if fieldValue.String() == "" && field.Name != "ValkeyPassword" {
				t.Errorf("Field %s should have a non-empty default value", field.Name)
			}
		}
	}
}

// TestLoad_PartialEnvironmentVariables は一部の環境変数のみ設定された場合をテストする
func TestLoad_PartialEnvironmentVariables(t *testing.T) {
	// Arrange
	originalEnvs := clearAllTestEnvironmentVariables()
	defer restoreEnvironmentVariables(originalEnvs)

	// 一部の環境変数のみ設定
	os.Setenv("GIN_MODE", "release")
	os.Setenv("VALKEY_PASSWORD", "partial_secret")

	// Act
	config := Load()

	// Assert
	if config == nil {
		t.Fatal("Load returned nil")
	}

	// 設定された環境変数は反映されている
	if config.GinMode != "release" {
		t.Errorf("GinMode: expected 'release', got %s", config.GinMode)
	}

	if config.ValkeyPassword != "partial_secret" {
		t.Errorf("ValkeyPassword: expected 'partial_secret', got %s", config.ValkeyPassword)
	}

	// 設定されていない環境変数はデフォルト値
	if config.Port != "8080" {
		t.Errorf("Port: expected '8080', got %s", config.Port)
	}

	if config.ValkeyHost != "localhost" {
		t.Errorf("ValkeyHost: expected 'localhost', got %s", config.ValkeyHost)
	}
}

// ヘルパー関数: テスト用の環境変数をクリア
func clearAllTestEnvironmentVariables() map[string]string {
	originalEnvs := make(map[string]string)
	
	testKeys := []string{
		"GIN_MODE", "PORT", "VALKEY_HOST", "VALKEY_PORT", "VALKEY_PASSWORD",
		"SPANNER_EMULATOR_HOST", "SPANNER_PROJECT_ID", "SPANNER_INSTANCE_ID",
		"SPANNER_DATABASE_ID", "CORS_ORIGINS",
	}

	for _, key := range testKeys {
		if value, exists := os.LookupEnv(key); exists {
			originalEnvs[key] = value
		}
		os.Unsetenv(key)
	}

	return originalEnvs
}

// ヘルパー関数: 環境変数を復元
func restoreEnvironmentVariables(originalEnvs map[string]string) {
	// まず全ての関連環境変数をクリア
	testKeys := []string{
		"GIN_MODE", "PORT", "VALKEY_HOST", "VALKEY_PORT", "VALKEY_PASSWORD",
		"SPANNER_EMULATOR_HOST", "SPANNER_PROJECT_ID", "SPANNER_INSTANCE_ID",
		"SPANNER_DATABASE_ID", "CORS_ORIGINS",
	}

	for _, key := range testKeys {
		os.Unsetenv(key)
	}

	// 元の値を復元
	for key, value := range originalEnvs {
		os.Setenv(key, value)
	}
}