package projects

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/brainztorm/mca/code/internal/tools/etatformat"
)

// ExitCodeError transporte un code de sortie explicite (ex. 2 pour refus de propriété).
type ExitCodeError struct {
	Code    int
	Printed bool
	Err     error
}

func (e *ExitCodeError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *ExitCodeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func parseSimpleEnvFile(path string) map[string]string {
	out := map[string]string{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" {
			continue
		}
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		out[k] = v
	}
	return out
}

func loadPlatformEnv(root string) map[string]string {
	merged := map[string]string{}
	if root == "" {
		return merged
	}
	for _, rel := range []string{
		filepath.Join("config", "mca.env"),
		filepath.Join(".local", "secrets", "mca.secrets.env"),
		filepath.Join("config", "mca.secrets.env"),
	} {
		for k, v := range parseSimpleEnvFile(filepath.Join(root, rel)) {
			merged[k] = v
		}
	}
	return merged
}

func cfgEnvOr(fileVals map[string]string, key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if v := fileVals[key]; v != "" {
		return v
	}
	return fallback
}

func cfgIntOr(fileVals map[string]string, key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	if v := strings.TrimSpace(fileVals[key]); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// statusGatewayTransport applique l’équivalent de curl --resolve en conservant
// le nom d’hôte HTTP attendu par les routes Traefik.
func (d *Deps) statusGatewayTransport() *http.Transport {
	var forgejo, woodpecker string
	if d.Config.ForgejoBaseURL == "" {
		forgejo = net.JoinHostPort(d.Config.ForgejoHost, "80")
	}
	if d.Config.WoodpeckerBaseURL == "" {
		woodpecker = net.JoinHostPort(d.Config.WoodpeckerHost, "80")
	}
	if forgejo == "" && woodpecker == "" {
		return nil
	}

	base := d.HTTPClient.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	transport, ok := base.(*http.Transport)
	if !ok {
		return nil
	}

	ip := strings.TrimSpace(envOr("TRAEFIK_LB_IP", d.Config.TraefikLBIP))
	if ip == "" {
		ns := envOr("GATEWAY_NS", "kiac-gateway")
		out, err := d.RunKubectl("--request-timeout=5s", "-n", ns, "get", "service", "traefik",
			"-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")
		if err != nil {
			return nil
		}
		ip = strings.TrimSpace(out)
	}
	if net.ParseIP(ip) == nil {
		return nil
	}

	next := transport.Clone()
	if proxy := next.Proxy; proxy != nil {
		next.Proxy = func(req *http.Request) (*url.URL, error) {
			port := req.URL.Port()
			if port == "" {
				port = "80"
			}
			target := net.JoinHostPort(req.URL.Hostname(), port)
			if req.URL.Scheme == "http" && (target == forgejo || target == woodpecker) {
				return nil, nil
			}
			return proxy(req)
		}
	}
	dial := next.DialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	addr := net.JoinHostPort(ip, "80")
	next.DialContext = func(ctx context.Context, network, target string) (net.Conn, error) {
		if target == forgejo || target == woodpecker {
			target = addr
		}
		return dial(ctx, network, target)
	}
	return next
}

func canonicalDir(p string) string {
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real
	}
	return filepath.Clean(p)
}

func (d *Deps) defaultOwnerCheck(mode string, stderr io.Writer) int {
	raw, err := d.RunKubectl("-n", "mca-system", "get", "configmap", "mca-installation", "--ignore-not-found", "-o", "json")
	if err != nil || strings.TrimSpace(raw) == "" {
		return 0
	}
	var cm struct {
		Data struct {
			Directory      string `json:"directory"`
			Platform       string `json:"platform"`
			Context        string `json:"context"`
			InstallationID string `json:"installation_id"`
			SourceCommit   string `json:"source_commit"`
			CreatedAt      string `json:"created_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &cm); err != nil {
		return 0
	}
	if cm.Data.Directory == "" && cm.Data.Platform == "" && cm.Data.Context == "" && cm.Data.InstallationID == "" {
		return 0
	}
	matches := canonicalDir(cm.Data.Directory) == canonicalDir(d.Config.Root) &&
		cm.Data.Platform == d.Config.ClusterName &&
		cm.Data.Context == d.Config.KubeContext &&
		cm.Data.InstallationID != "" &&
		cm.Data.SourceCommit != "" &&
		cm.Data.CreatedAt != ""
	if matches {
		return 0
	}
	dir := cm.Data.Directory
	if dir == "" {
		dir = "inconnu"
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	if mode == "read" {
		_, _ = fmt.Fprintf(stderr, "Attention : plateforme installée depuis %s ; lecture depuis %s.\n", dir, d.Config.Root)
		return 0
	}
	_, _ = fmt.Fprintf(stderr, "Refus : plateforme %s, dossier courant %s ; installée depuis %s. Relancez depuis le dossier indiqué.\n",
		d.Config.ClusterName, d.Config.Root, dir)
	return 2
}

func (d *Deps) observeNodes() *etatformat.RawNodes {
	raw, err := d.RunKubectl("get", "nodes", "-o", "json")
	if err != nil || strings.TrimSpace(raw) == "" {
		return nil
	}
	var list struct {
		Items []struct {
			Status struct {
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	ready := int64(0)
	for _, item := range list.Items {
		for _, c := range item.Status.Conditions {
			if c.Type == "Ready" && c.Status == "True" {
				ready++
				break
			}
		}
	}
	return &etatformat.RawNodes{
		Prets:    etatformat.NewScalarInt(ready),
		Total:    etatformat.NewScalarInt(int64(len(list.Items))),
		NonEmpty: true,
	}
}

func (d *Deps) observePreviews() []string {
	previews := []string{}
	raw, err := d.RunKubectl("get", "ns", "-o", "name")
	if err != nil {
		return previews
	}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "preview") {
			continue
		}
		previews = append(previews, strings.TrimPrefix(line, "namespace/"))
	}
	return previews
}

func (d *Deps) observePlateforme() *etatformat.RawPlateforme {
	raw, err := d.RunKubectl("-n", "mca-system", "get", "configmap", "mca-plateforme-etat", "-o", "json")
	if err != nil || strings.TrimSpace(raw) == "" {
		return nil
	}
	var cm struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &cm); err != nil {
		return nil
	}
	etat := strings.TrimSpace(cm.Data["etat"])
	pf := &etatformat.RawPlateforme{
		Etat:     etatformat.NewScalarString(etat),
		NonEmpty: true,
	}
	if n, err := strconv.ParseInt(strings.TrimSpace(cm.Data["depuis"]), 10, 64); err == nil {
		pf.Depuis = etatformat.NewScalarInt(n)
	}
	return pf
}

func (d *Deps) observeRenovateJob(_ string) *etatformat.RawRenovateJob {
	raw, err := d.RunKubectl("-n", "mca-system", "get", "jobs", "--sort-by=.metadata.creationTimestamp", "-o", "json")
	if err != nil || strings.TrimSpace(raw) == "" {
		return nil
	}
	var list struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Status struct {
				Succeeded      int    `json:"succeeded"`
				Failed         int    `json:"failed"`
				CompletionTime string `json:"completionTime"`
				StartTime      string `json:"startTime"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	var chosen *etatformat.RawRenovateJob
	for _, it := range list.Items {
		if !strings.HasPrefix(it.Metadata.Name, "renovate") {
			continue
		}
		st := "en cours"
		if it.Status.Succeeded > 0 {
			st = "réussi"
		} else if it.Status.Failed > 0 {
			st = "ÉCHEC"
		}
		tm := it.Status.CompletionTime
		if tm == "" {
			tm = it.Status.StartTime
		}
		nCopy, stCopy, tmCopy := it.Metadata.Name, st, tm
		chosen = &etatformat.RawRenovateJob{
			Name:     &nCopy,
			Status:   &stCopy,
			Time:     &tmCopy,
			NonEmpty: true,
		}
	}
	return chosen
}

func (d *Deps) observeRepairJobs(projectName string) string {
	raw, err := d.RunKubectl("-n", "mca-workers", "get", "jobs", "--no-headers")
	if err != nil || strings.TrimSpace(raw) == "" {
		return ""
	}
	needle := "repair-" + projectName + "-"
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		if strings.Contains(line, needle) {
			lines = append(lines, strings.TrimRight(line, "\r"))
		}
	}
	return strings.Join(lines, "\n")
}
