FROM mcr.microsoft.com/playwright:v1.64.0-noble
ARG OPENHANDS_SDK_VER=1.53.0
ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
RUN apt-get update && apt-get install -y --no-install-recommends python3 python3-venv git jq curl ca-certificates && \
    apt-get clean && rm -rf /var/lib/apt/lists/*
COPY ui-runner.pip.txt /tmp/constraints.txt
RUN python3 -m venv /opt/mca/venv && \
    /opt/mca/venv/bin/pip install --no-cache-dir -c /tmp/constraints.txt \
      openhands-sdk==${OPENHANDS_SDK_VER} openhands-tools==${OPENHANDS_SDK_VER} && \
    /opt/mca/venv/bin/pip check && \
    /opt/mca/venv/bin/pip install --no-cache-dir openhands-agent-server==${OPENHANDS_SDK_VER} && \
    rm -f /tmp/constraints.txt
COPY playwright-test/package.json playwright-test/package-lock.json /opt/mca/test/
COPY mcp/package.json mcp/package-lock.json /opt/mca/mcp/
RUN cd /opt/mca/test && npm ci --ignore-scripts --no-audit --no-fund && \
    cd /opt/mca/mcp && npm ci --ignore-scripts --no-audit --no-fund && \
    ln -s /opt/mca/test/node_modules/.bin/playwright /usr/local/bin/playwright && \
    ln -s /opt/mca/mcp/node_modules/.bin/playwright-mcp /usr/local/bin/playwright-mcp
COPY mca-browser-check.js /opt/mca/mca-browser-check.js
RUN set -eu; \
    MCP_DIR=/opt/mca/mcp/node_modules/@playwright/mcp; \
    CORE_PKG="$(node -p "require.resolve('playwright-core/package.json', { paths: ['$MCP_DIR'] })")"; \
    PLAYWRIGHT_SKIP_BROWSER_GC=1 node "$(dirname "$CORE_PKG")/cli.js" install chromium; \
    node /opt/mca/mca-browser-check.js
RUN mkdir -p /workspace && chmod 0777 /workspace
COPY mca-worker-ui /usr/local/bin/mca-worker-ui
COPY mca-worker-repair /usr/local/bin/mca-worker-repair
COPY mca-ui-test /usr/local/bin/mca-ui-test
COPY mca-llm-preflight /usr/local/bin/mca-llm-preflight
COPY mca-netpol-gate /usr/local/bin/mca-netpol-gate
RUN chmod 0755 /usr/local/bin/mca-worker-ui /usr/local/bin/mca-worker-repair /usr/local/bin/mca-ui-test /usr/local/bin/mca-llm-preflight /usr/local/bin/mca-netpol-gate
ENV NODE_PATH=/opt/mca/test/node_modules HOME=/tmp PATH=/opt/mca/venv/bin:$PATH
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/mca-worker-ui"]
