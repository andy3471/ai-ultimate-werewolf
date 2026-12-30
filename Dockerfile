FROM node:22-alpine AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /app/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=linux go build -o app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates ffmpeg
WORKDIR /app
COPY --from=builder /app/app /app/app
COPY --from=builder /app/public /app/public
COPY --from=builder /app/storage /app/storage
COPY --from=builder /app/start-container.sh /app/start-container.sh
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=80 \
    APP_BASE_PATH=/app
EXPOSE 80 8080
CMD ["/app/start-container.sh"]
