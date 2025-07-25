package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/yourname/my-gin-app/internal/infrastructure/config"
)

// NewSpannerClient はSpannerクライアントを作成する
func NewSpannerClient(cfg *config.Config) *spanner.Client {
	// エミュレーター設定
	if cfg.SpannerEmulatorHost != "" {
		os.Setenv("SPANNER_EMULATOR_HOST", cfg.SpannerEmulatorHost)
	}

	// タイムアウト付きのコンテキストを作成
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// データベースパスを構築
	databasePath := fmt.Sprintf("projects/%s/instances/%s/databases/%s",
		cfg.SpannerProjectID, cfg.SpannerInstanceID, cfg.SpannerDatabaseID)

	// Spannerクライアントを作成
	client, err := spanner.NewClient(ctx, databasePath)
	if err != nil {
		fmt.Printf("Spanner client creation failed: %v\n", err)
		fmt.Printf("Database path: %s\n", databasePath)
		return nil
	}

	return client
}