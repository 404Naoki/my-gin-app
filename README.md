# my-gin-app

Go言語でTDD（テスト駆動開発）により実装された、Clean Architecture準拠のモダンWebアプリケーション

## 🚀 概要

このプロジェクトは、以下の特徴を持つGin Webアプリケーションです：

- **Clean Architecture** による層分離設計
- **TDD（テスト駆動開発）** による品質重視の開発手法
- **Docker** による環境統一とデプロイメント簡素化
- **Valkey（Redis互換）** による高速キャッシング
- **Google Cloud Spanner** によるスケーラブルなデータベース

## 🛠 技術スタック

### コア技術
- **Go 1.24.0** - メインプログラミング言語
- **Gin** - 高性能HTTPフレームワーク
- **Clean Architecture** - ドメイン駆動設計による層分離

### データストレージ
- **Valkey** - Redis互換のオープンソースキャッシュシステム
- **Google Cloud Spanner** - 分散型ACID準拠データベース

### 開発・運用
- **Docker + docker-compose** - コンテナ化とローカル開発環境
- **testify** - Goテスティングライブラリ
- **Makefile** - タスク自動化

## 📁 プロジェクト構造

```
my-gin-app/
├── cmd/api/main.go                 # アプリケーションエントリーポイント
├── internal/                       # プライベートアプリケーションコード
│   ├── adapter/                    # 外部インターフェース層
│   │   └── handler/                # HTTPハンドラー
│   ├── application/                # アプリケーションサービス層
│   ├── domain/                     # ドメイン層（ビジネスロジック）
│   │   ├── entity/                 # エンティティ
│   │   └── repository/             # リポジトリインターフェース
│   ├── infrastructure/             # インフラストラクチャ層
│   │   ├── cache/                  # キャッシュ（Valkey）
│   │   ├── config/                 # 設定管理
│   │   ├── database/               # データベース（Spanner）
│   │   └── repository/             # リポジトリ実装
│   └── usecase/                    # ユースケース層
├── configs/                        # 環境別設定ファイル
├── deployments/                    # Docker関連ファイル
├── docs/                           # プロジェクトドキュメント
├── scripts/                        # 運用スクリプト
└── pkg/                            # 共有ライブラリ
```

### Clean Architecture層の説明

1. **Domain層** (`internal/domain/`): ビジネスルール・エンティティ
2. **Application層** (`internal/application/`): アプリケーションロジック
3. **Infrastructure層** (`internal/infrastructure/`): 外部システム接続
4. **Adapter層** (`internal/adapter/`): 外部インターフェース

## 🚀 セットアップ

### 前提条件

- **Docker** & **docker-compose**: コンテナ環境
- **Go 1.24.0+**: ローカル開発用
- **gcloud CLI**: Spannerエミュレーター初期化用

### 1. リポジトリクローン

```bash
git clone <repository-url>
cd my-gin-app
```

### 2. 環境変数設定

```bash
# .envファイルをコピー
cp .env.example .env

# 必要に応じて.envファイルを編集
nano .env
```

### 3. Docker環境起動

```bash
# 全サービス起動（Valkey + Spanner + アプリケーション）
make dev-docker

# または手動実行
docker-compose -f deployments/docker-compose.yml up --build
```

### 4. Spannerエミュレーター初期化（重要！）

アプリケーション使用前に、Spannerインスタンスとデータベースの初期化が必要です：

#### 自動初期化（推奨）
```bash
make spanner-init
```

#### 手動初期化
```bash
# 環境変数設定
export SPANNER_EMULATOR_HOST=localhost:9010

# gcloud設定
gcloud config configurations activate emulator || gcloud config configurations create emulator
gcloud config set auth/disable_credentials true
gcloud config set project test-project
gcloud config set api_endpoint_overrides/spanner http://localhost:9020/

# インスタンス作成
gcloud spanner instances create test-instance \
  --config=emulator-config \
  --description="Local Development Instance" \
  --nodes=1

# データベース作成
gcloud spanner databases create test-database \
  --instance=test-instance

# 確認
gcloud spanner instances list
gcloud spanner databases list --instance=test-instance
```

### 5. 動作確認

```bash
# ヘルスチェック
curl http://localhost:8080/health

# 各サービスの状態確認
curl http://localhost:8080/health/valkey
curl http://localhost:8080/health/spanner
```

## 📋 利用可能なコマンド

Makefileで定義された便利なコマンド群：

### 開発関連
```bash
make dev              # ローカル開発サーバー起動
make dev-docker       # Docker環境で開発サーバー起動
make build            # アプリケーションビルド
make deps             # 依存関係インストール
```

### テスト関連
```bash
make test             # 全テスト実行
make test-coverage    # カバレッジ計測
make test-integration # 統合テスト実行
```

### コード品質
```bash
make lint             # リンティング実行
make fmt              # コードフォーマット
make vet              # 静的解析
```

### Docker操作
```bash
make docker-up        # Docker環境起動
make docker-down      # Docker環境停止
make docker-logs      # ログ表示
make clean-docker     # Dockerリソース削除
```

## 🌐 APIエンドポイント

### ヘルスチェック
- `GET /health` - 基本ヘルスチェック（アプリケーション全体）
- `GET /health/valkey` - Valkey接続確認
- `GET /health/spanner` - Spanner接続確認

### レスポンス例
```json
{
  "status": "healthy",
  "service": "basic"
}
```

エラー時（503 Service Unavailable）:
```json
{
  "status": "unhealthy",
  "service": "spanner",
  "error": "connection failed"
}
```

## 🧪 TDD開発ワークフロー

このプロジェクトは **t-wada氏のTDD原則** に従って開発されています。

### Red-Green-Refactorサイクル

1. **🔴 Red**: 失敗するテストを書く
2. **🟢 Green**: テストを通す最小限の実装
3. **🔵 Refactor**: コードを改善する

### TDD実践手順

```bash
# 1. テストリスト作成
# TEST_LIST.md に実装予定機能をリストアップ

# 2. テスト実装（Red）
go test -v ./internal/adapter/handler/
# テスト失敗を確認

# 3. 最小実装（Green）
# プロダクトコードを実装してテストを通す
go test -v ./internal/adapter/handler/

# 4. リファクタリング（Refactor）
go fmt ./...
go vet ./...
make test
```

### テスト実行

```bash
# 全テスト実行
make test

# 詳細表示
go test -v ./...

# カバレッジ確認
make test-coverage
open coverage.html

# 特定パッケージのテスト
go test -v ./internal/adapter/handler/
```

## 🐛 トラブルシューティング

### よくある問題と解決方法

#### 1. Spannerエラー: "Instance not found"
```bash
# 解決方法
make spanner-init
```

#### 2. Valkeyエラー: "Connection refused"
```bash
# Valkeyコンテナ状態確認
docker-compose -f deployments/docker-compose.yml logs valkey

# コンテナ再起動
make docker-down
make docker-up
```

#### 3. Dockerビルドエラー
```bash
# Docker環境のクリーンアップ
make clean-docker

# 再ビルド
make dev-docker
```

#### 4. ポート競合エラー
```bash
# 使用中のポート確認
lsof -i :8080
lsof -i :6379
lsof -i :9010

# プロセス終了後、再起動
make dev-docker
```

#### 5. Go依存関係エラー
```bash
# 依存関係の更新
go mod tidy
go mod download
```

## 📝 開発ガイドライン

### 新機能の追加

1. **テストリスト作成**: 実装予定機能をTEST_LIST.mdに記載
2. **テスト実装**: `*_test.go`ファイルにテストを作成
3. **実装**: TDDサイクルに従って機能を実装
4. **リファクタリング**: コード品質の向上

### コード規約

- **Go標準**: `go fmt`、`go vet`準拠
- **Clean Architecture**: 層間の依存関係を遵守
- **テストカバレッジ**: 80%以上を目標
- **ドキュメント**: 公開関数・構造体にコメント記載

### ブランチ戦略

```bash
# 機能開発
git checkout -b feature/new-feature
git commit -m "feat: add new feature"

# バグ修正
git checkout -b bugfix/fix-issue
git commit -m "fix: resolve connection issue"
```

## 📚 参考資料

- **TDD詳細**: `CLAUDE.md` - TDD実践ガイドライン
- **アーキテクチャ**: `docs/architecture.md` - システム設計詳細
- **Clean Architecture**: Robert C. Martin著「Clean Architecture」
- **Go公式**: https://golang.org/doc/
- **Gin Framework**: https://gin-gonic.com/

## 🤝 コントリビューション

1. このリポジトリをフォーク
2. 機能ブランチを作成
3. TDDに従って機能を実装
4. テストを確認（`make test`）
5. プルリクエストを作成

## 📄 ライセンス

このプロジェクトは [MIT License](LICENSE) の下で公開されています。

---

**Happy Coding! 🎉**

何か問題や質問がありましたら、Issueを作成してください。