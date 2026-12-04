# syntax=docker/dockerfile:1

# 1. Assets do Vite. As variáveis VITE_* entram no bundle, então chegam como build args.
FROM node:24-alpine AS assets
WORKDIR /src
ARG VITE_REVERB_APP_KEY=helpdesk-key
ARG VITE_REVERB_HOST=localhost
ARG VITE_REVERB_PORT=8080
ARG VITE_REVERB_SCHEME=http
ENV VITE_REVERB_APP_KEY=$VITE_REVERB_APP_KEY VITE_REVERB_HOST=$VITE_REVERB_HOST \
    VITE_REVERB_PORT=$VITE_REVERB_PORT VITE_REVERB_SCHEME=$VITE_REVERB_SCHEME
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
RUN npm run build

# 2. Binário Go. O pgx é Go puro, então dá para compilar sem CGO.
FROM golang:1.27-alpine AS app
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# 3. Runtime mínimo: binário + public/ + storage/, rodando como usuário sem privilégios.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 helpdesk
WORKDIR /app
COPY --from=app /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=helpdesk:helpdesk storage ./storage
USER helpdesk
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 LOG_CHANNEL=stderr
EXPOSE 8000 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=5 CMD wget -qO- http://127.0.0.1:8000/up >/dev/null || exit 1
ENTRYPOINT ["./app"]
