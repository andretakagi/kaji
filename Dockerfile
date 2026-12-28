# Stage 1: Build Caddy with xcaddy (includes cloudflare DNS module)
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS caddy
ARG TARGETARCH
COPY .caddy-version /tmp/.caddy-version
COPY .cloudflare-dns-version /tmp/.cloudflare-dns-version
RUN CADDY_VERSION=$(cat /tmp/.caddy-version) \
    && CLOUDFLARE_DNS_VERSION=$(cat /tmp/.cloudflare-dns-version) \
    && go install github.com/caddyserver/xcaddy/cmd/xcaddy@v0.4.7 \
    && CGO_ENABLED=0 GOOS=linux GOARCH="${TARGETARCH}" xcaddy build "v${CADDY_VERSION}" \
        --with "github.com/caddy-dns/cloudflare@v${CLOUDFLARE_DNS_VERSION}" \
        --replace golang.org/x/net=golang.org/x/net@v0.65.0 \
        --replace golang.org/x/crypto=golang.org/x/crypto@v0.62.0 \
        --replace github.com/klauspost/compress=github.com/klauspost/compress@v1.20.2 \
        --replace go.opentelemetry.io/otel/sdk=go.opentelemetry.io/otel/sdk@v1.48.0 \
        --replace go.opentelemetry.io/otel/sdk/log=go.opentelemetry.io/otel/sdk/log@v1.48.0 \
        --replace go.opentelemetry.io/otel/trace=go.opentelemetry.io/otel/trace@v1.48.0 \
        --output /usr/bin/caddy \
    && rm -rf /go/pkg/mod /root/.cache/go-build

# Stage 2: Build frontend
FROM --platform=$BUILDPLATFORM oven/bun:1.5.0 AS frontend
WORKDIR /build
COPY frontend/package.json frontend/bun.lock ./
RUN bun install --frozen-lockfile
COPY frontend/ .
RUN bun run build

# Stage 3: Build Go binary
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS builder
ARG TARGETARCH
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /dist ./dist
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -ldflags "-X main.version=${VERSION}" -o kaji .

# Stage 4: Final image
FROM alpine:3.25.1
RUN addgroup -S -g 101 kaji && adduser -S -u 100 -G kaji kaji
RUN apk add --no-cache ca-certificates=20261020-r0 libcap=2.78-r1 \
    busybox=1.38.0-r13 busybox-binsh=1.38.0-r13 ssl_client=1.38.0-r13
COPY --from=caddy /usr/bin/caddy /usr/local/bin/caddy
COPY --from=builder /build/kaji /usr/local/bin/kaji
RUN setcap cap_net_bind_service=+ep /usr/local/bin/caddy
RUN mkdir -p /etc/caddy /data /config /etc/caddy-gui /var/log/caddy \
    && chown -R kaji:kaji /etc/caddy /data /config /etc/caddy-gui /var/log/caddy
ENV CADDY_GUI_MODE=docker
ENV XDG_DATA_HOME=/data
ENV XDG_CONFIG_HOME=/config
EXPOSE 80 443 8080
USER 100:101
ENTRYPOINT ["kaji"]
