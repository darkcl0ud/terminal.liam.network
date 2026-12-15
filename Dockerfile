# ---- Build stage ----
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY app/go.mod app/go.sum ./
RUN go mod download

COPY app ./
RUN ls -la
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -trimpath -o server cmd/sshportfolio/main.go

# ---- Run stage ----
FROM alpine:3.23.4

RUN adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /app/server .
RUN mkdir -p /app/.ssh && chown -R appuser:appuser /app/.ssh

USER appuser

EXPOSE 23234

ENTRYPOINT ["/app/server"]
