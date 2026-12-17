# syntax=docker/dockerfile:1
ARG GO_VERSION=1.27.5
FROM m.daocloud.io/docker.io/library/golang:${GO_VERSION} AS builder

WORKDIR /src
ENV GOPROXY=https://goproxy.cn,direct
COPY go.mod go.sum ./
# aliyun-openapi-runtime 通过本地路径 replace,go mod download 解析模块图时需先读到它的 go.mod/go.sum
COPY aliyun-openapi-runtime/go.mod aliyun-openapi-runtime/go.sum ./aliyun-openapi-runtime/
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .

ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go generate ./bundledmeta && \
    CGO_ENABLED=0 GOOS=linux go build -tags aliyun_cli_packed_meta \
      -trimpath -ldflags "-s -w -X github.com/aliyun/aliyun-cli/v3/cli.Version=${VERSION}" \
      -o /out/aliyun ./main

FROM m.daocloud.io/gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/aliyun /usr/local/bin/aliyun
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/aliyun"]
CMD ["utils", "mcp", "stream", "--host", "0.0.0.0", "--port", "8080"]
