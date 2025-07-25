#!/bin/bash

# Spannerエミュレーター初期化スクリプト
# このスクリプトはローカル開発環境でのSpannerエミュレーター設定を自動化します

set -e

echo "=== Spannerエミュレーター初期化 ==="

# 環境変数設定
export SPANNER_EMULATOR_HOST=localhost:9010

# カラー定義
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 関数定義
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# gcloudコマンドの存在確認
check_gcloud() {
    if ! command -v gcloud &> /dev/null; then
        print_error "gcloud CLI がインストールされていません"
        print_error "https://cloud.google.com/sdk/docs/install からインストールしてください"
        exit 1
    fi
    print_status "gcloud CLI が見つかりました"
}

# Spannerエミュレーターの起動確認
check_emulator() {
    print_status "Spannerエミュレーターの起動を確認中..."
    
    # gRPCポート(9010)の確認
    if ! nc -z localhost 9010 2>/dev/null; then
        print_error "Spannerエミュレーター(gRPC)が起動していません"
        print_error "docker-compose up でエミュレーターを起動してください"
        exit 1
    fi
    
    # RESTポート(9020)の確認
    if ! nc -z localhost 9020 2>/dev/null; then
        print_warning "Spannerエミュレーター(REST)への接続に問題があります"
        print_warning "Docker内から初期化を試行します..."
        use_docker_exec=true
    else
        use_docker_exec=false
    fi
    
    print_status "Spannerエミュレーターが起動しています"
}

# gcloud設定
setup_gcloud() {
    print_status "gcloud設定を実行中..."
    
    # エミュレーター用設定の作成・有効化
    gcloud config configurations create emulator --no-activate 2>/dev/null || true
    gcloud config configurations activate emulator
    
    # 認証を無効化（エミュレーターでは不要）
    gcloud config set auth/disable_credentials true
    
    # プロジェクト設定
    gcloud config set project test-project
    
    # Spannerエミュレーターのエンドポイント設定
    gcloud config set api_endpoint_overrides/spanner http://localhost:9020/
    
    print_status "gcloud設定完了"
}

# インスタンス作成
create_instance() {
    print_status "Spannerインスタンスを作成中..."
    
    # 既存インスタンスの確認
    if gcloud spanner instances describe test-instance 2>/dev/null; then
        print_warning "インスタンス 'test-instance' は既に存在します"
        return 0
    fi
    
    # インスタンス作成
    gcloud spanner instances create test-instance \
        --config=emulator-config \
        --description="Local Development Instance" \
        --nodes=1
        
    print_status "インスタンス 'test-instance' を作成しました"
}

# データベース作成
create_database() {
    print_status "Spannerデータベースを作成中..."
    
    # 既存データベースの確認
    if gcloud spanner databases describe test-database --instance=test-instance 2>/dev/null; then
        print_warning "データベース 'test-database' は既に存在します"
        return 0
    fi
    
    # データベース作成
    gcloud spanner databases create test-database \
        --instance=test-instance
        
    print_status "データベース 'test-database' を作成しました"
}

# 確認
verify_setup() {
    print_status "セットアップの確認中..."
    
    echo ""
    echo "=== インスタンス一覧 ==="
    gcloud spanner instances list
    
    echo ""
    echo "=== データベース一覧 ==="
    gcloud spanner databases list --instance=test-instance
    
    echo ""
    print_status "Spannerエミュレーターの初期化が完了しました！"
}

# メイン処理
main() {
    print_status "Spannerエミュレーター初期化を開始します"
    
    check_gcloud
    check_emulator
    setup_gcloud
    create_instance
    create_database
    verify_setup
    
    echo ""
    print_status "次のコマンドでアプリケーションを起動できます:"
    echo "  make dev-docker"
    echo "  または"
    echo "  go run cmd/api/main.go"
}

# エラーハンドリング
trap 'print_error "スクリプトが異常終了しました"; exit 1' ERR

# スクリプト実行
main "$@"