# 后端镜像：多阶段构建，产物为轻量 alpine 运行镜像
FROM golang:1.24-alpine AS builder

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# 可选扩展构建：--build-arg BUILD_TAGS=ext，需包含 ext/ 目录；不传该参数时不启用扩展
ARG BUILD_TAGS=""
RUN if [ -n "$BUILD_TAGS" ]; then \
      go build -ldflags="-s -w" -tags "$BUILD_TAGS" -o /out/devops-server ./cmd/server; \
    else \
      go build -ldflags="-s -w" -o /out/devops-server ./cmd/server; \
    fi

FROM alpine:3.20

# 流水线任务需要 git / bash / docker-cli 等运行时工具
RUN apk add --no-cache ca-certificates tzdata git bash docker-cli curl

ENV TZ=Asia/Shanghai
WORKDIR /app

COPY --from=builder /out/devops-server /app/devops-server
COPY configs /app/configs

RUN mkdir -p /app/workspace

EXPOSE 8080
CMD ["/app/devops-server", "-config", "configs/config.yaml"]
