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
RUN apk add --no-cache ca-certificates=20261020-r0 libcap=2.78-r1
COPY --from=caddy /usr/bin/caddy /usr/local/bin/caddy
COPY --from=builder /build/kaji /usr/local/bin/kaji
RUN setcap cap_net_bind_service=+ep /usr/local/bin/caddy
RUN addgroup -S -g 1000 kaji && adduser -S -u 1000 -G kaji kaji
RUN mkdir -p /etc/caddy /data /config /etc/caddy-gui /var/log/caddy \
    && chown -R kaji:kaji /etc/caddy /data /config /etc/caddy-gui /var/log/caddy
ENV CADDY_GUI_MODE=docker
ENV XDG_DATA_HOME=/data
ENV XDG_CONFIG_HOME=/config
EXPOSE 80 443 8080
USER 1000:1000
ENTRYPOINT ["kaji"]
