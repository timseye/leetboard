# ---- Build stage ----
    FROM golang:1.24.5-alpine AS builder
    WORKDIR /app
    COPY go.mod go.sum ./
    RUN go mod download
    COPY . .
    RUN go build -o 1337b04rd ./cmd/1337b04rd
    
    # ---- Runtime stage ----
    FROM alpine:latest
    RUN apk --no-cache add ca-certificates
    WORKDIR /root/
    COPY --from=builder /app/1337b04rd .
    COPY --from=builder /app/templates ./templates
    # (no static dir to copy)
    CMD ["./1337b04rd"]
    