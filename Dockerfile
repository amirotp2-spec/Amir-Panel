# syntax=docker/dockerfile:1

# ---------- frontend build ----------
FROM node:20-alpine AS frontend
WORKDIR /build
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm install --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# ---------- backend build ----------
FROM golang:1.26-alpine AS backend
WORKDIR /build
COPY backend/go.mod backend/go.sum* ./
RUN go mod download || true
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/amir-panel ./cmd/amir-panel

# ---------- runtime ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates curl unzip tzdata
WORKDIR /app

# Copy the panel binary and the built frontend
COPY --from=backend /out/amir-panel /app/amir-panel
COPY --from=frontend /build/dist /app/web

# Xray binary is downloaded on first start into the persisted volume
# (see docker/entrypoint.sh), keeping the image arch-flexible and small.
COPY docker/entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

ENV AP_ADDR=":8080" \
    AP_DATA_DIR="/data" \
    AP_WEB_DIR="/app/web" \
    AP_XRAY_MANAGE="child" \
    AP_XRAY_BINARY="/data/bin/xray" \
    AP_XRAY_API_PORT="15490"

VOLUME ["/data"]
EXPOSE 8080

ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["/app/amir-panel"]
