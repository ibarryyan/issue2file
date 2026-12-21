# syntax=docker/dockerfile:1

# ---------- 构建阶段 ----------
FROM golang:1.23-alpine AS builder

WORKDIR /src

# 先单独拷贝依赖清单，利用构建缓存：源码变更时不必重新下载依赖
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 产出静态二进制，运行镜像不依赖 libc；
# templates/ 通过 go:embed 打进二进制，运行阶段无需再带模板文件
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/issue2file .

# ---------- 运行阶段 ----------
FROM alpine:3.20

# ca-certificates：访问 GitHub API / AI 接口需要 HTTPS 根证书
# tzdata：保证 issue 时间按本地时区格式化
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/issue2file /app/issue2file

# 命令行导出模式会把 Markdown / dashboard 写到输出目录，预建并交给非 root 用户
RUN mkdir -p /app/output && chown -R app:app /app
USER app

ENV TZ=Asia/Shanghai

EXPOSE 8080
VOLUME ["/app/output"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/issue2file"]

# 默认以 Web 交互模式启动，监听容器内所有网卡；
# 容器内没有浏览器，必须 -noBrowser 避免尝试调用 xdg-open
CMD ["-web", "-noBrowser", "-host", "0.0.0.0", "-port", "8080"]
