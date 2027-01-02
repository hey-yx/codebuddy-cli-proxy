FROM golang:1.22-alpine AS builder
ARG VERSION=0.1.0
ARG COMMIT=dev
ARG BUILD_DATE=""
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X workbuddy2api-pure/internal/buildinfo.Version=${VERSION} -X workbuddy2api-pure/internal/buildinfo.Commit=${COMMIT} -X workbuddy2api-pure/internal/buildinfo.BuildDate=${BUILD_DATE}" \
    -o /out/workbuddy2api-pure .

FROM alpine:3.20
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk add --no-cache ca-certificates tzdata nodejs
ENV TZ=Asia/Shanghai WBP_DATA_DIR=/data WBP_LISTEN_ADDR=0.0.0.0:8790
WORKDIR /app
COPY --from=builder /out/workbuddy2api-pure /app/workbuddy2api-pure
VOLUME ["/data"]
EXPOSE 8790
ENTRYPOINT ["/app/workbuddy2api-pure"]
