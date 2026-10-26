# syntax=docker/dockerfile:1

# 1. the Ionic PWA
FROM docker.io/library/node:24-alpine AS app
WORKDIR /src
COPY app/package.json app/package-lock.json ./
RUN npm ci --ignore-scripts
COPY app/ ./
RUN npm run build

# 2. Laravel dependencies
FROM docker.io/library/composer:2 AS vendor
WORKDIR /src
COPY api/composer.json api/composer.lock ./
RUN composer install --no-dev --no-scripts --no-autoloader --prefer-dist --no-interaction
COPY api/ ./
RUN composer dump-autoload --optimize --no-dev --no-scripts

# 3. FrankenPHP (Caddy + PHP) serving both, in classic mode for now; Octane worker mode can come later
FROM docker.io/dunglas/frankenphp:1-php8.4
RUN install-php-extensions pdo_pgsql redis pcntl gd opcache gmp
WORKDIR /app
COPY --from=vendor /src /app
COPY --from=app /src/dist /srv/spa
COPY deploy/Caddyfile /etc/frankenphp/Caddyfile

# plain http inside the container; Tailscale serve terminates TLS in front of it
ENV SERVER_NAME=:80

# no `config:cache`: the app reads LL2/SNAPI/VAPID settings with env(), which returns null once config is cached
CMD ["sh", "-c", "php artisan migrate --force && frankenphp run --config /etc/frankenphp/Caddyfile"]
