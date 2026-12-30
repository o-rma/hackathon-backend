# ビルド用ステージ（手元の go.mod のバージョンに合わせて変更してください）
FROM golang:1.27-alpine AS build

WORKDIR /app

# 依存関係のダウンロード
COPY go.mod go.sum ./
RUN go mod download

# ソースコードをコピーしてビルド
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# 実行用ステージ
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=build /app/server .

# Cloud Run のデフォルトポート
EXPOSE 8080

CMD ["./server"]