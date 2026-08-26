# 使用多阶段构建，产出跨架构（ARM/x86）可用的纯 Go 静态二进制。
# modernc.org/sqlite 为纯 Go 实现，无需 CGO 与外部 C 编译器。

FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/retaincore ./cmd/retaincore

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/retaincore /app/retaincore
EXPOSE 8080
ENTRYPOINT ["/app/retaincore"]
