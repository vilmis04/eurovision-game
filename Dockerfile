# syntax=docker/dockerfile:1.7

FROM node:26-alpine AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY . .
# VITE_* values are compiled into the bundle; mark them "build variable" in Coolify.
ARG VITE_POSTHOG_KEY
ARG VITE_POSTHOG_HOST
RUN npm run build

FROM golang:1.27-alpine AS binary
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.25 AS runtime
RUN addgroup -S app && adduser -S -G app -H app
WORKDIR /app
COPY --from=binary /out/app ./app
COPY --from=assets /app/public ./public
COPY --chown=app:app storage ./storage
COPY --chmod=755 docker-entrypoint.sh ./docker-entrypoint.sh
USER app
# The server's Content Security Policy allows the PostHog host the bundle was built with.
ARG VITE_POSTHOG_KEY
ARG VITE_POSTHOG_HOST
ENV VITE_POSTHOG_KEY=${VITE_POSTHOG_KEY} \
    VITE_POSTHOG_HOST=${VITE_POSTHOG_HOST} \
    APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s \
    CMD wget -qO- http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["./docker-entrypoint.sh"]
