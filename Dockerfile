# syntax=docker/dockerfile:1

# Stage 1: Frontend assets (React 19 + TypeScript + Vite Plus + Tailwind v4)
FROM node:24-alpine AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY resources ./resources
COPY public ./public
COPY tsconfig.json vite.config.ts ./
RUN npm run build

# Stage 2: Go static binary with SemVer ldflags
FROM golang:1.27-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /app/public/build ./public/build

ARG VERSION=1.0.0-rc.1
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -trimpath \
    -ldflags="-s -w -X app/version.Version=${VERSION} -X app/version.Commit=${COMMIT} -X app/version.BuiltAt=${BUILD_DATE}" \
    -o /out/omnia-clinical .

# Stage 3: Minimal production runtime
FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates tzdata postgresql17-client curl \
    && addgroup -S omnia && adduser -S -G omnia omnia

WORKDIR /srv/omnia-clinical
COPY --from=builder /out/omnia-clinical ./omnia-clinical
COPY --from=builder /app/public ./public
COPY --from=builder /app/resources/views ./resources/views

RUN mkdir -p /srv/omnia-clinical/storage && chown -R omnia:omnia /srv/omnia-clinical/storage

USER omnia
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/api/healthz || exit 1

ENTRYPOINT ["./omnia-clinical"]
CMD ["serve", "--host=0.0.0.0", "--port=8080"]
