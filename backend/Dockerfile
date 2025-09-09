# ビルドステージ
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Goモジュールの初期化（go.modがない場合に備えて）
COPY main.go .
RUN go mod init backend || true

# 依存関係のダウンロードとビルド
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server main.go

# 実行ステージ
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# ビルドステージからバイナリをコピー
COPY --from=builder /app/server .

# ポート8080を公開
EXPOSE 80

# サーバを実行
CMD ["./server"]
