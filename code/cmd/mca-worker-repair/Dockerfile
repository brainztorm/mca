FROM docker.io/library/python:3.12-bookworm
COPY --from=docker.io/library/node:20.12.2-bookworm-slim /usr/local/bin/node /usr/local/bin/node
COPY --from=docker.io/library/node:20.12.2-bookworm-slim /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s /usr/local/lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm && \
    ln -s /usr/local/lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx && \
    node --version && npm --version
COPY repair-node.pip.txt /tmp/constraints.txt
ARG OPENHANDS_SDK_VER=1.53.0
RUN pip install --no-cache-dir -c /tmp/constraints.txt \
      openhands-sdk==${OPENHANDS_SDK_VER} openhands-tools==${OPENHANDS_SDK_VER} && \
    pip install --no-cache-dir openhands-agent-server==${OPENHANDS_SDK_VER} && \
    rm -f /tmp/constraints.txt
RUN mkdir -p /opt/mca /workspace && chmod 0777 /workspace
COPY mca-worker-repair /usr/local/bin/mca-worker-repair
COPY mca-llm-preflight /usr/local/bin/mca-llm-preflight
COPY mca-netpol-gate /usr/local/bin/mca-netpol-gate
RUN chmod 0755 /usr/local/bin/mca-worker-repair /usr/local/bin/mca-llm-preflight /usr/local/bin/mca-netpol-gate
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 HOME=/tmp
WORKDIR /workspace
ENTRYPOINT ["/usr/local/bin/mca-worker-repair"]
