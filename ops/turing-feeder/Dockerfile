FROM debian:bookworm-slim

ENV DEBIAN_FRONTEND=noninteractive \
    WINEDEBUG=-all \
    WINEPREFIX=/root/.wine \
    TZ=Asia/Shanghai

RUN apt-get update \
    && apt-get install -y --no-install-recommends wine64 ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY gen-token.cjs refresh.sh /app/
RUN chmod +x /app/refresh.sh

ENTRYPOINT ["/app/refresh.sh"]
