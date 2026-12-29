FROM golang:1.22-alpine AS builder
ARG VERSION=0.1.0
ARG COMMIT=dev
ARG BUILD_DATE=""
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X codebuddy-cli-proxy/internal/buildinfo.Version=${VERSION} -X codebuddy-cli-proxy/internal/buildinfo.Commit=${COMMIT} -X codebuddy-cli-proxy/internal/buildinfo.BuildDate=${BUILD_DATE}" \
    -o /out/codebuddy-cli-proxy .

FROM alpine:3.20
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk add --no-cache ca-certificates tzdata nodejs
ENV TZ=Asia/Shanghai CCP_DATA_DIR=/data CCP_LISTEN_ADDR=0.0.0.0:8790
WORKDIR /app
COPY --from=builder /out/codebuddy-cli-proxy /app/codebuddy-cli-proxy
VOLUME ["/data"]
EXPOSE 8790
ENTRYPOINT ["/app/codebuddy-cli-proxy"]
