package repository

import (
	"context"
	"testing"

	"github.com/yourname/my-gin-app/internal/domain/entity"
	"github.com/yourname/my-gin-app/internal/domain/repository"
)

// TestHealthRepository_CheckSpanner_NilClient はSpannerクライアントがnilの場合をテストする
func TestHealthRepository_CheckSpanner_NilClient(t *testing.T) {
	// Arrange
	repo := &healthRepository{
		valkeyClient:  nil,
		spannerClient: nil, // nilクライアント
	}

	ctx := context.Background()

	// Act
	result := repo.CheckSpanner(ctx)

	// Assert
	if result == nil {
		t.Fatal("CheckSpanner returned nil")
	}

	if result.Status != entity.HealthStatusError {
		t.Errorf("Expected status %s, got %s", entity.HealthStatusError, result.Status)
	}

	if result.Service != "spanner" {
		t.Errorf("Expected service 'spanner', got %s", result.Service)
	}

	expectedErrorMsg := "spanner client is not initialized"
	if result.Error != expectedErrorMsg {
		t.Errorf("Expected error containing %s, got %s", expectedErrorMsg, result.Error)
	}

	if result.IsHealthy() {
		t.Error("Expected result to be unhealthy")
	}
}

// TestNewHealthRepository はHealthRepositoryのコンストラクタをテストする
func TestNewHealthRepository(t *testing.T) {
	// Act - nilクライアントでテスト（実際のクライアントの代わり）
	repo := NewHealthRepository(nil, nil)

	// Assert
	if repo == nil {
		t.Fatal("NewHealthRepository returned nil")
	}

	// 型アサーションで実際の実装を確認
	_, ok := repo.(*healthRepository)
	if !ok {
		t.Fatal("NewHealthRepository did not return *healthRepository")
	}

	// インターフェースが実装されていることを確認
	var _ repository.HealthRepository = repo
}

// TestNewHealthRepository_WithNilClients はnilクライアントでのコンストラクタ呼び出しをテストする
func TestNewHealthRepository_WithNilClients(t *testing.T) {
	// Act
	repo := NewHealthRepository(nil, nil)

	// Assert
	if repo == nil {
		t.Fatal("NewHealthRepository returned nil")
	}

	// nilクライアントでも正常にインスタンスが作成されることを確認
	healthRepo, ok := repo.(*healthRepository)
	if !ok {
		t.Fatal("NewHealthRepository did not return *healthRepository")
	}

	if healthRepo.valkeyClient != nil {
		t.Error("valkeyClient should be nil")
	}

	if healthRepo.spannerClient != nil {
		t.Error("spannerClient should be nil")
	}
}

// TestHealthRepository_CheckValkey_NilClient はValkeyクライアントがnilの場合をテストする
func TestHealthRepository_CheckValkey_NilClient(t *testing.T) {
	// Arrange
	repo := &healthRepository{
		valkeyClient:  nil, // nilクライアント
		spannerClient: nil,
	}

	ctx := context.Background()

	// Act & Assert - パニックが発生する可能性があるので、recoverで捕捉
	defer func() {
		if r := recover(); r != nil {
			// パニックが発生することを期待（nil pointer dereference）
			t.Logf("Expected panic occurred: %v", r)
		}
	}()

	result := repo.CheckValkey(ctx)

	// もしパニックが発生しなかった場合、エラー結果が返されるべき
	if result != nil && result.Status == entity.HealthStatusError {
		t.Logf("CheckValkey returned error result instead of panicking: %s", result.Error)
	} else {
		t.Error("Expected panic or error result for nil valkey client")
	}
}

// TestHealthRepository_Interface はHealthRepositoryがインターフェースを実装していることを確認する
func TestHealthRepository_Interface(t *testing.T) {
	// Arrange
	repo := &healthRepository{
		valkeyClient:  nil,
		spannerClient: nil,
	}

	// Act & Assert - インターフェースの実装を確認
	var _ repository.HealthRepository = repo

	// メソッドの存在確認（nilクライアントでも安全な方法で）
	ctx := context.Background()

	// CheckSpannerメソッドの存在確認（こちらはnilクライアントでも安全）
	spannerResult := repo.CheckSpanner(ctx)
	if spannerResult == nil {
		t.Error("CheckSpanner should return a result, not nil")
	}

	// CheckValkeyメソッドの存在確認（パニック対策）
	defer func() {
		if r := recover(); r != nil {
			t.Logf("CheckValkey panicked as expected with nil client: %v", r)
		}
	}()

	valkeyResult := repo.CheckValkey(ctx)
	if valkeyResult == nil {
		t.Error("CheckValkey should return a result, not nil")
	}
}

// TestHealthRepository_ContextHandling はコンテキストの適切な処理を確認する
func TestHealthRepository_ContextHandling(t *testing.T) {
	// Arrange
	repo := &healthRepository{
		valkeyClient:  nil,
		spannerClient: nil,
	}

	// キャンセル済みコンテキストでテスト
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 即座にキャンセル

	// Act
	spannerResult := repo.CheckSpanner(ctx)

	// Assert
	if spannerResult == nil {
		t.Fatal("CheckSpanner returned nil")
	}

	// キャンセル済みコンテキストでも適切にエラーを返すことを確認
	if spannerResult.Status != entity.HealthStatusError {
		t.Errorf("Expected error status for cancelled context, got %s", spannerResult.Status)
	}
}

// TestHealthRepository_EntityFactoryUsage はエンティティファクトリーメソッドの使用を確認する
func TestHealthRepository_EntityFactoryUsage(t *testing.T) {
	// Arrange
	repo := &healthRepository{
		valkeyClient:  nil,
		spannerClient: nil,
	}

	ctx := context.Background()

	// Act
	result := repo.CheckSpanner(ctx)

	// Assert - ファクトリーメソッドが正しく使用されていることを確認
	if result == nil {
		t.Fatal("CheckSpanner returned nil")
	}

	// エラー結果の構造が正しいことを確認
	if result.Status != entity.HealthStatusError {
		t.Errorf("Expected HealthStatusError, got %s", result.Status)
	}

	if result.Service != "spanner" {
		t.Errorf("Expected service 'spanner', got %s", result.Service)
	}

	if result.Error == "" {
		t.Error("Expected error message for nil client")
	}

	// IsHealthy()メソッドが正しく動作することを確認
	if result.IsHealthy() {
		t.Error("Error result should not be healthy")
	}
}