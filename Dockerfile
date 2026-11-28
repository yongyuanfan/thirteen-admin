ARG GO_VERSION=1.25.11
ARG ALPINE_VERSION=3.24

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS builder

ARG TARGETOS
ARG TARGETARCH

ENV GOPROXY=https://goproxy.cn,direct \
    GOSUMDB=sum.golang.org \
    CGO_ENABLED=0

WORKDIR /src

# 1) 仅拷贝模块清单，单独一层缓存依赖下载
COPY go.mod go.sum* /src

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# 2) 仅拷贝编译所需源码，避免 public/config 变更触发重编
COPY app/ /src/app/
COPY cmd/ /src/cmd/
COPY internal/ /src/internal/
COPY main.go /src/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build,id=thirteen-admin-gobuild-${TARGETOS}-${TARGETARCH} \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/thirteen-admin-server ./main.go

# 运行时使用官方 Alpine，非 root、可审计、带健康检查
FROM alpine:${ALPINE_VERSION} AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app -u 10001 app \
    && mkdir -p /app/runtime/logs /app/runtime/cache /app/profile \
    && chown -R app:app /app

WORKDIR /app

COPY --from=builder --chown=app:app --chmod=0755 /out/thirteen-admin-server /app/thirteen-admin-server
COPY --chown=app:app ./.env.example /app/.env.example
COPY --chown=app:app ./config/settings.container.yml /app/config/settings.yml
COPY --chown=app:app ./public/ /app/public/
COPY --chown=app:app ./docs/ /app/docs/

USER app

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD ["/app/thirteen-admin-server", "healthcheck"]

CMD ["/app/thirteen-admin-server", "server", "-c", "/app/config/settings.yml"]
