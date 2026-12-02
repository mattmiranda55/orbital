# syntax=docker/dockerfile:1

# 1. the Ionic PWA
FROM docker.io/library/node:24-alpine AS app
WORKDIR /src
COPY app/package.json app/package-lock.json ./
RUN npm ci --ignore-scripts
COPY app/ ./
RUN npm run build

# 2. the Laravel for Go API; every dependency is pure Go, so no cgo
FROM docker.io/library/golang:1.27 AS api
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -o /out/app .

FROM docker.io/library/caddy:2 AS caddy

# 3. one image for every service: Caddy serves the PWA and proxies the API, the binary runs the API, worker and scheduler
FROM docker.io/library/debian:stable-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata && rm -rf /var/lib/apt/lists/*
COPY --from=caddy /usr/bin/caddy /usr/bin/caddy
WORKDIR /app
COPY --from=api /out/app /app/app
COPY --from=app /src/dist /srv/spa
COPY deploy/Caddyfile /etc/caddy/Caddyfile

CMD ["./app"]
