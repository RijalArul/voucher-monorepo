# --- build stage ---
FROM golang:1.26-alpine AS build

WORKDIR /src

# Cache deps first for faster rebuilds.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0: modernc.org/sqlite is pure Go, so we get a static binary
# that runs on a minimal image without libc.
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server .

# --- runtime stage ---
FROM alpine:3.20

WORKDIR /app

# Non-root user for the runtime.
RUN adduser -D -u 10001 appuser

COPY --from=build /app/server /app/server

# DB lives here; the compose volume mounts over this path so data persists.
ENV DB_PATH=/data/vouchers.db
RUN mkdir -p /data && chown appuser:appuser /data

USER appuser

EXPOSE 8080

CMD ["/app/server"]
