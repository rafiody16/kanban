
# Stage 1: Build
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/server cmd/server/main.go
 
# Stage 2: Run (minimal image ~15MB)
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/bin/server ./server
COPY --from=builder /app/web ./web
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
CMD ["./server"]