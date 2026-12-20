ARG GO_VERSION=1.26
FROM golang:${GO_VERSION}-bookworm

ENV DEBIAN_FRONTEND=noninteractive
ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright
ENV NODE_PATH=/usr/lib/node_modules

RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    curl \
    ripgrep \
    jq \
    ca-certificates \
    python3 \
    bash \
    && curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*

# Match exact local pi version (@earendil-works/pi-coding-agent@1.9.0) + Playwright Chromium
RUN npm install -g playwright @earendil-works/pi-coding-agent@1.9.0 \
    && mkdir -p "${PLAYWRIGHT_BROWSERS_PATH}" \
    && npx playwright install --with-deps chromium \
    && chmod -R a+rX "${PLAYWRIGHT_BROWSERS_PATH}"

RUN useradd -m -s /bin/bash agent \
    && mkdir -p /opt/sandbox /workspace \
    && ln -s /usr/lib/node_modules /opt/sandbox/node_modules \
    && chown -R agent:agent /workspace

COPY verify_web.mjs /opt/sandbox/verify_web.mjs
COPY replay_plan.mjs /opt/sandbox/replay_plan.mjs
COPY run_pi_in_sandbox.sh /opt/sandbox/run_pi_in_sandbox.sh
RUN chmod +x /opt/sandbox/run_pi_in_sandbox.sh

ENV GOPROXY=off
ENV PI_OFFLINE=1

WORKDIR /workspace
USER agent

# Pre-warm Go standard library + race detector build cache as non-root agent user
RUN mkdir -p /tmp/go-warmup && cd /tmp/go-warmup \
    && printf 'module warmup\n\ngo 1.24\n' > go.mod \
    && printf 'package warmup\nimport ("net/http"; "testing")\nfunc TestWarm(t *testing.T){ _ = http.StatusOK }\n' > warm_test.go \
    && go test -race ./... \
    && rm -rf /tmp/go-warmup
