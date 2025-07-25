# Makefile for my-gin-app
# Go アプリケーション用の標準的なタスク定義

# 変数定義
APP_NAME := my-gin-app
CMD_DIR := ./cmd/api
BUILD_DIR := ./build
DOCKER_IMAGE := $(APP_NAME):latest
GO_VERSION := 1.24.0

# デフォルトターゲット
.DEFAULT_GOAL := help

# ヘルプ表示
.PHONY: help
help: ## このヘルプメッセージを表示
	@echo "利用可能なコマンド:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 開発環境
.PHONY: dev
dev: ## ローカル開発サーバーを起動
	@echo "ローカル開発サーバーを起動中..."
	go run $(CMD_DIR)/main.go

.PHONY: dev-docker
dev-docker: ## Docker環境で開発サーバーを起動
	@echo "Docker環境で開発サーバーを起動中..."
	@echo "既存のコンテナを停止・削除します..."
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose -f deployments/docker-compose.yml down --remove-orphans; \
		docker-compose -f deployments/docker-compose.yml up --build; \
	elif command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then \
		docker compose -f deployments/docker-compose.yml down --remove-orphans; \
		docker compose -f deployments/docker-compose.yml up --build; \
	else \
		echo "Error: docker-compose または docker compose が見つかりません"; \
		echo "Dockerをインストールするか、以下のコマンドを手動実行してください:"; \
		echo "docker compose -f deployments/docker-compose.yml down --remove-orphans"; \
		echo "docker compose -f deployments/docker-compose.yml up --build"; \
		exit 1; \
	fi

# ビルド
.PHONY: build
build: ## アプリケーションをビルド
	@echo "アプリケーションをビルド中..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux go build -ldflags='-w -s' -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)

.PHONY: build-docker
build-docker: ## Dockerイメージをビルド
	@echo "Dockerイメージをビルド中..."
	docker build -f deployments/docker/Dockerfile -t $(DOCKER_IMAGE) .

# テスト
.PHONY: test
test: ## 全テストを実行
	@echo "テストを実行中..."
	go test -v -race ./...

.PHONY: test-coverage
test-coverage: ## テストカバレッジを計測
	@echo "テストカバレッジを計測中..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "カバレッジレポート: coverage.html"

.PHONY: test-integration
test-integration: ## 統合テストを実行
	@echo "統合テストを実行中..."
	go test -v -tags=integration ./test/integration/...

# コード品質
.PHONY: lint
lint: ## コードリンティング
	@echo "リンティングを実行中..."
	golangci-lint run

.PHONY: fmt
fmt: ## コードフォーマット
	@echo "コードをフォーマット中..."
	go fmt ./...

.PHONY: vet
vet: ## コード静的解析
	@echo "静的解析を実行中..."
	go vet ./...

.PHONY: mod-tidy
mod-tidy: ## go.modを整理
	@echo "go.modを整理中..."
	go mod tidy

# クリーンアップ
.PHONY: clean
clean: ## ビルド成果物を削除
	@echo "ビルド成果物を削除中..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

.PHONY: clean-docker
clean-docker: ## Dockerリソースを削除
	@echo "Dockerリソースを削除中..."
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose -f deployments/docker-compose.yml down --remove-orphans --volumes; \
	else \
		docker compose -f deployments/docker-compose.yml down --remove-orphans --volumes; \
	fi
	docker system prune -f
	docker volume prune -f

# 依存関係
.PHONY: deps
deps: ## 依存関係をインストール
	@echo "依存関係をインストール中..."
	go mod download
	go mod verify

# デプロイ準備
.PHONY: release
release: clean deps test lint build ## リリース用ビルド（全チェック実行）
	@echo "リリース準備完了: $(BUILD_DIR)/$(APP_NAME)"

# Docker操作
.PHONY: docker-up
docker-up: ## Docker環境を起動
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose -f deployments/docker-compose.yml up -d; \
	else \
		docker compose -f deployments/docker-compose.yml up -d; \
	fi

.PHONY: docker-down
docker-down: ## Docker環境を停止
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose -f deployments/docker-compose.yml down; \
	else \
		docker compose -f deployments/docker-compose.yml down; \
	fi

.PHONY: docker-logs
docker-logs: ## Docker環境のログを表示
	@if command -v docker-compose >/dev/null 2>&1; then \
		docker-compose -f deployments/docker-compose.yml logs -f; \
	else \
		docker compose -f deployments/docker-compose.yml logs -f; \
	fi

# データベース操作
.PHONY: spanner-init
spanner-init: ## Spannerエミュレーターを初期化
	@echo "Spannerエミュレーターを初期化中..."
	@./scripts/init-spanner.sh

# 開発ツール
.PHONY: install-tools
install-tools: ## 開発ツールをインストール
	@echo "開発ツールをインストール中..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/swaggo/swag/cmd/swag@latest

# 情報表示
.PHONY: version
version: ## Go バージョンを表示
	@go version

.PHONY: env
env: ## 環境情報を表示
	@echo "Go version: $(shell go version)"
	@echo "App name: $(APP_NAME)"
	@echo "Build dir: $(BUILD_DIR)"
	@echo "Docker image: $(DOCKER_IMAGE)"