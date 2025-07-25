package config

import (
	"os"
	"strings"
)

// Config はアプリケーション設定を管理する構造体
type Config struct {
	GinMode              string
	Port                 string
	ValkeyHost           string
	ValkeyPort           string
	ValkeyPassword       string
	SpannerEmulatorHost  string
	SpannerProjectID     string
	SpannerInstanceID    string
	SpannerDatabaseID    string
	CORSOrigins          []string
}

// Load は環境変数から設定を読み込む
func Load() *Config {
	config := &Config{
		GinMode:             getEnv("GIN_MODE", "debug"),
		Port:                getEnv("PORT", "8080"),
		ValkeyHost:          getEnv("VALKEY_HOST", "localhost"),
		ValkeyPort:          getEnv("VALKEY_PORT", "6379"),
		ValkeyPassword:      getEnv("VALKEY_PASSWORD", ""),
		SpannerEmulatorHost: getEnv("SPANNER_EMULATOR_HOST", "localhost:9010"),
		SpannerProjectID:    getEnv("SPANNER_PROJECT_ID", "test-project"),
		SpannerInstanceID:   getEnv("SPANNER_INSTANCE_ID", "test-instance"),
		SpannerDatabaseID:   getEnv("SPANNER_DATABASE_ID", "test-database"),
	}
	
	// CORS設定を配列に変換
	corsOriginsStr := getEnv("CORS_ORIGINS", "http://localhost:3000,http://localhost:8080")
	corsOrigins := strings.Split(corsOriginsStr, ",")
	for _, origin := range corsOrigins {
		config.CORSOrigins = append(config.CORSOrigins, strings.TrimSpace(origin))
	}
	
	return config
}

// getEnv は環境変数を取得する（デフォルト値付き）
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}