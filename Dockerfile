FROM golang:1.27.5-bookworm AS builder

WORKDIR /app
COPY go.mod ./
COPY go.sum ./
COPY main.go ./
COPY bundlefx/ ./bundlefx/
COPY cli/ ./cli/
COPY common/ ./common/
COPY playwright/ ./playwright/
COPY rest/ ./rest/
COPY speedtest/ ./speedtest/

ENV GOSUMDB=off
ENV GOPROXY=direct

RUN go mod tidy && go build -o /speedtest-web .

# Install driver & browser Chromium sesuai versi v0.6401.0
RUN go run github.com/mxschmitt/playwright-go/cmd/playwright@v0.6401.0 install --with-deps chromium

FROM debian:bookworm-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libnss3 \
    libnspr4 \
    libatk1.0-0 \
    libatk-bridge2.0-0 \
    libcups2 \
    libdrm2 \
    libdbus-1-3 \
    libxkbcommon0 \
    libxcomposite1 \
    libxdamage1 \
    libxfixes3 \
    libxrandr2 \
    libgbm1 \
    libasound2 \
    libpango-1.0-0 \
    libcairo2 \
    fonts-liberation \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /speedtest-web /usr/local/bin/speedtest
COPY --from=builder /root/.cache/ms-playwright /root/.cache/ms-playwright
COPY --from=builder /root/.cache/ms-playwright-go /root/.cache/ms-playwright-go

RUN mkdir -p /data
ENV SPEEDTEST_COOKIE_FILE=/data/speedtest_cookies.txt
ENV PLAYWRIGHT_BROWSERS_PATH=/root/.cache/ms-playwright

ENTRYPOINT ["sleep", "infinity"]