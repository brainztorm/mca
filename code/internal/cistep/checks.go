package cistep

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	defaultServiceAccountTokenPath = "/var/run/secrets/kubernetes.io/serviceaccount/token"

	syntheticPlatformValues = "platformName: mca\n" +
		"omlxBaseUrl: http://192.0.2.1:8000/v1\n" +
		"omlxAllowCidr: 192.0.2.1/32\n" +
		"nodeNet: 192.0.2.0/24\n" +
		"gatewayNs: kiac-gateway\n"
)

var forbiddenManifestPattern = regexp.MustCompile(`:latest|\{\{[A-Z_]+\}\}`)

func defaultRunCmd(ctx context.Context, dir, name string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	return outBuf.Bytes(), errBuf.Bytes(), err
}

func (r *Runner) runCmd(ctx context.Context, dir, name string, args ...string) ([]byte, []byte, error) {
	if r.RunCmd != nil {
		return r.RunCmd(ctx, dir, name, args...)
	}
	return defaultRunCmd(ctx, dir, name, args...)
}

func (r *Runner) cmdInfraCheck() int {
	ctx := context.Background()
	wd := r.WorkDir
	if wd == "" {
		wd = "."
	}

	verOut, verErr, err := r.runCmd(ctx, wd, "helm", "version", "--short")
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "infra-check: helm version --short: %v\n%s\n", err, string(verErr))
		return ExitFail
	}
	if len(bytes.TrimSpace(verOut)) > 0 {
		_, _ = fmt.Fprintln(r.stdout(), strings.TrimSpace(string(verOut)))
	}

	rootOut, rootErr, err := r.runCmd(ctx, wd, "helm",
		"template", "mca-root", "argocd-apps",
		"--set", "services.repoURL=http://forgejo.mca.local/ci-admin/infra-gitops.git",
		"--set", "services.revision=main",
		"--set", "platformValues.repoURL=http://forgejo.mca.local/ci-admin/platform-values.git",
	)
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "infra-check: helm template mca-root: %v\n%s\n", err, string(rootErr))
		return ExitFail
	}

	tmpFile, err := os.CreateTemp(os.TempDir(), "mca-platform-values-*.yaml")
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "infra-check: création platform-values temporaire: %v\n", err)
		return ExitFail
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmpFile.WriteString(syntheticPlatformValues); err != nil {
		_ = tmpFile.Close()
		_, _ = fmt.Fprintf(r.stderr(), "infra-check: écriture platform-values temporaire: %v\n", err)
		return ExitFail
	}
	if err := tmpFile.Close(); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "infra-check: fermeture platform-values temporaire: %v\n", err)
		return ExitFail
	}

	svcOut, svcErr, err := r.runCmd(ctx, wd, "helm",
		"template", "mca-services", "mca/services",
		"-f", "mca/services/values.yaml",
		"-f", "mca/services/values-published.yaml",
		"-f", tmpPath,
	)
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "infra-check: helm template mca-services: %v\n%s\n", err, string(svcErr))
		return ExitFail
	}

	if len(bytes.TrimSpace(rootOut)) == 0 || len(bytes.TrimSpace(svcOut)) == 0 {
		_, _ = fmt.Fprintln(r.stderr(), "infra-check: un rendu helm est vide")
		return ExitFail
	}
	_, _ = fmt.Fprintln(r.stdout(), "infra-check : les deux graphiques se rendent")
	return ExitOK
}

func (r *Runner) cmdAppsGitopsValidate() int {
	wd := r.WorkDir
	if wd == "" {
		wd = "."
	}

	requiredDirs := []string{"bases", "production", "previews"}
	for _, d := range requiredDirs {
		info, err := os.Stat(filepath.Join(wd, d))
		if err != nil || !info.IsDir() {
			_, _ = fmt.Fprintf(r.stderr(), "apps-gitops-validate: dossier manquant: %s\n", d)
			return ExitFail
		}
	}

	forbiddenFound := false
	for _, d := range []string{"bases", "previews", "production"} {
		root := filepath.Join(wd, d)
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(wd, path)
			if err != nil {
				rel = path
			}
			for i, line := range strings.Split(string(data), "\n") {
				if forbiddenManifestPattern.MatchString(line) {
					_, _ = fmt.Fprintf(r.stdout(), "%s:%d:%s\n", filepath.ToSlash(rel), i+1, line)
					forbiddenFound = true
				}
			}
			return nil
		})
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr(), "apps-gitops-validate: parcours %s: %v\n", d, err)
			return ExitFail
		}
	}
	if forbiddenFound {
		_, _ = fmt.Fprintln(r.stdout(), "latest ou placeholder interdit")
		return ExitFail
	}

	for _, d := range []string{"previews", "production"} {
		root := filepath.Join(wd, d)
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || entry.Name() != "kustomization.yaml" {
				return nil
			}
			if filepath.Base(filepath.Dir(path)) == ".gitkeep" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !strings.Contains(string(data), "digest: sha256:") {
				rel, err := filepath.Rel(wd, path)
				if err != nil {
					rel = path
				}
				_, _ = fmt.Fprintf(r.stdout(), "avertissement: %s sans digest\n", filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			_, _ = fmt.Fprintf(r.stderr(), "apps-gitops-validate: vérification digests %s: %v\n", d, err)
			return ExitFail
		}
	}

	return ExitOK
}

// ProbeTarget décrit une cible sondée par netpol-probe.
type ProbeTarget struct {
	Name               string
	URL                string
	InsecureSkipVerify bool
}

// DefaultProbeTargets retourne les 5 cibles exactes du contrat B2.
func DefaultProbeTargets() []ProbeTarget {
	return []ProbeTarget{
		{Name: "apiserver", URL: "https://kubernetes.default.svc", InsecureSkipVerify: true},
		{Name: "forgejo", URL: "http://forgejo-http.forgejo.svc.cluster.local:3000"},
		{Name: "argocd", URL: "http://argocd-server.argocd.svc.cluster.local"},
		{Name: "woodpecker", URL: "http://woodpecker-server.woodpecker.svc.cluster.local"},
		{Name: "controller-health", URL: "http://mca-controller.mca-system.svc.cluster.local:8000/healthz"},
	}
}

func probeReachable(target ProbeTarget, timeout time.Duration) bool {
	tr := &http.Transport{
		Proxy: nil,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: target.InsecureSkipVerify, //nolint:gosec // Requis pour la sonde TLS apiserver sans CA montée (B2).
		},
	}
	defer tr.CloseIdleConnections()

	client := &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target.URL, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	return true
}

func (r *Runner) cmdNetpolProbe() int {
	targets := r.ProbeTargets
	if len(targets) == 0 {
		targets = DefaultProbeTargets()
	}
	for _, t := range targets {
		if probeReachable(t, 5*time.Second) {
			_, _ = fmt.Fprintf(r.stdout(), "REACHABLE %s\n", t.Name)
		} else {
			_, _ = fmt.Fprintf(r.stdout(), "BLOCKED %s\n", t.Name)
		}
	}

	tokenPath := r.TokenPath
	if tokenPath == "" {
		tokenPath = defaultServiceAccountTokenPath
	}
	if _, err := os.Stat(tokenPath); err == nil {
		_, _ = fmt.Fprintln(r.stdout(), "TOKEN-MOUNTED")
	} else {
		_, _ = fmt.Fprintln(r.stdout(), "NO-TOKEN")
	}
	return ExitOK
}
