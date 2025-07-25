# Multi-stage Dockerfile for Go application
# Stage 1: Build stage
FROM golang:1.24.0-alpine AS builder

# 作業ディレクトリを設定
WORKDIR /app

# セキュリティとビルドに必要なパッケージをインストール
RUN apk add --no-cache \
    git \
    ca-certificates \
    tzdata \
    upx

# go.modとgo.sumをコピー（依存関係の最適化）
COPY go.mod go.sum ./

# 依存関係をダウンロード
RUN go mod download && go mod verify

# ソースコードをコピー
COPY . .

# アプリケーションをビルド（最適化フラグ付き）
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o main ./cmd/api

# バイナリを圧縮（オプション）
RUN upx --best --lzma main

# Stage 2: Runtime stage
FROM alpine:latest

# セキュリティパッケージとタイムゾーンデータをインストール
RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    wget

# 非rootユーザーを作成（セキュリティ強化）
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# 作業ディレクトリを設定
WORKDIR /app

# ビルドしたバイナリをコピー
COPY --from=builder /app/main .

# ファイルの所有権を変更
RUN chown -R appuser:appgroup /app

# 非rootユーザーに切り替え
USER appuser

# 環境変数のデフォルト値を設定
ENV GIN_MODE=release
ENV PORT=8080

# ポートを公開
EXPOSE 8080

# ヘルスチェック用の設定
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# アプリケーションを実行
CMD ["./main"]