package oci

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const embeddedDockerfilePrefix = "@dockerfile/"

var imageBinarySource = regexp.MustCompile(`^@go/linux-(arm64|amd64)/(mca-[a-z0-9-]+)$`)

// ImageBinarySource identifie une source du kit sans inscrire de chemin externe dans versions.lock.
func ImageBinarySource(targetArch, binName string) string {
	if targetArch == "" {
		targetArch = "arm64"
	}
	return "@go/linux-" + targetArch + "/" + binName
}

// FindImageBinary retrouve un binaire du kit sans compiler ni modifier la plateforme.
func FindImageBinary(root, targetArch, binName string) string {
	if targetArch == "" {
		targetArch = "arm64"
	}
	archDir := "linux-" + targetArch
	nonEmpty := func(path string) bool {
		st, err := os.Stat(path)
		return err == nil && st.Mode().IsRegular() && st.Size() > 0
	}
	fromKit := func(dir string) string {
		if dir != "" {
			path := filepath.Join(dir, archDir, binName)
			if nonEmpty(path) {
				return path
			}
		}
		return ""
	}
	if path := fromKit(strings.TrimSpace(os.Getenv("MCA_GO_DIR"))); path != "" {
		return path
	}
	if path := fromKit(filepath.Join(root, ".local", "bin", "mca-go")); path != "" {
		return path
	}
	if nonEmpty(filepath.Join(root, "code", "go.mod")) {
		return ""
	}
	if path := fromKit(strings.TrimSpace(os.Getenv("MCA_CONTRACT_GO_DIR"))); path != "" {
		return path
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if realExe, err := filepath.EvalSymlinks(exe); err == nil {
		exe = realExe
	}
	return fromKit(filepath.Dir(filepath.Dir(exe)))
}

// ReadImageDockerfile lit la recette active et renvoie la source à inscrire dans versions.lock.
func ReadImageDockerfile(root, rel string) ([]byte, string, error) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err == nil {
		return raw, rel, nil
	}
	if fallback := fallbackDockerfiles[rel]; os.IsNotExist(err) && fallback != "" {
		return []byte(fallback), embeddedDockerfilePrefix + rel, nil
	}
	return nil, "", fmt.Errorf("lecture du Dockerfile %s : %w", rel, err)
}

func readImageSource(root, source string) ([]byte, error) {
	if rel, embedded := strings.CutPrefix(source, embeddedDockerfilePrefix); embedded {
		if fallbackDockerfiles[rel] == "" {
			return nil, fmt.Errorf("recette Dockerfile embarquée inconnue : %s", rel)
		}
		raw, _, err := ReadImageDockerfile(root, rel)
		return raw, err
	}
	if strings.HasPrefix(source, "@go/") {
		parts := imageBinarySource.FindStringSubmatch(source)
		if parts == nil {
			return nil, fmt.Errorf("source du kit interdite : %s", source)
		}
		path := FindImageBinary(root, parts[1], parts[2])
		if path == "" {
			return nil, fmt.Errorf("fichier source manquant : %s", source)
		}
		return os.ReadFile(path)
	}
	if !filepath.IsLocal(source) {
		return nil, fmt.Errorf("source interdite : %s", source)
	}
	return os.ReadFile(filepath.Join(root, filepath.FromSlash(source)))
}

var fallbackDockerfiles = map[string]string{
	"code/cmd/mca-controller/Dockerfile":    fallbackDockerfileController,
	"code/cmd/mca-restore/Dockerfile":       fallbackDockerfileRestore,
	"code/cmd/mca-osv-refresh/Dockerfile":   fallbackDockerfileRenovate,
	"code/cmd/mca-sonar-gate/Dockerfile":    fallbackDockerfileSonarGate,
	"code/cmd/mca-ci-step/Dockerfile":       fallbackDockerfileCITools,
	"code/cmd/mca-worker-repair/Dockerfile": fallbackDockerfileWorkerRepair,
	"code/cmd/mca-worker-ui/Dockerfile":     fallbackDockerfileWorkerUI,
}

// Dockerfiles Go autonomes de secours lorsque le dossier de travail ne contient pas code/cmd/
// (ex. copie de travail minimale hors arborescence source Go). Aucun fichier de script MCA.
const (
	fallbackDockerfileController = `FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache git ca-certificates wget && \
    adduser -D -u 10001 -s /sbin/nologin mca && \
    mkdir -p /gobin /app && chown mca:mca /app
COPY mca-controller /usr/local/bin/mca-controller
COPY mca-netpol-gate /usr/local/bin/mca-netpol-gate
COPY mca-sonar-gate /usr/local/bin/mca-sonar-gate
RUN chmod 0755 /usr/local/bin/mca-controller /usr/local/bin/mca-netpol-gate /usr/local/bin/mca-sonar-gate && \
    ln -sf /usr/local/bin/mca-controller /gobin/mca-controller && \
    ln -sf /usr/local/bin/mca-netpol-gate /gobin/mca-netpol-gate && \
    ln -sf /usr/local/bin/mca-sonar-gate /gobin/mca-sonar-gate
WORKDIR /app
USER 10001
ENV HOME=/tmp
ENTRYPOINT ["/usr/local/bin/mca-controller"]
`
	fallbackDockerfileRestore = `FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache ca-certificates && \
    adduser -D -u 10001 -s /sbin/nologin mca && \
    mkdir -p /app && chown mca:mca /app
COPY mca-restore /usr/local/bin/mca-restore
RUN chmod 0755 /usr/local/bin/mca-restore
WORKDIR /app
USER 10001
ENV HOME=/tmp
ENTRYPOINT ["/usr/local/bin/mca-restore"]
`
	fallbackDockerfileRenovate = `FROM ghcr.io/renovatebot/renovate:44.264.1
USER 0
COPY mca-osv-refresh /usr/local/bin/mca-osv-refresh
RUN chmod 0755 /usr/local/bin/mca-osv-refresh
USER 12021
`
	fallbackDockerfileSonarGate = `FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache ca-certificates && \
    adduser -D -u 10001 -s /sbin/nologin mca && \
    mkdir -p /app && chown mca:mca /app
COPY mca-sonar-gate /usr/local/bin/mca-sonar-gate
RUN chmod 0755 /usr/local/bin/mca-sonar-gate
WORKDIR /app
USER 10001
ENV HOME=/tmp
ENTRYPOINT ["/usr/local/bin/mca-sonar-gate"]
`
	fallbackDockerfileWorkerRepair = `FROM docker.io/library/python:3.12-bookworm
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
`
	fallbackDockerfileWorkerUI = `FROM mcr.microsoft.com/playwright:v1.64.0-noble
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
`
)

const fallbackDockerfileCITools = `FROM docker.io/library/alpine:3.19.1
RUN apk add --no-cache git ca-certificates helm
COPY mca-ci-step /usr/local/bin/mca-ci-step
RUN chmod 0755 /usr/local/bin/mca-ci-step
ENTRYPOINT ["/usr/local/bin/mca-ci-step"]
`
