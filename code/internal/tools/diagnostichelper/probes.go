package diagnostichelper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/oci"
)

type probeRunner struct {
	diagnostic   *Diagnostic
	layer, ident string
}

const diagnosticKubeCacheDir = "/tmp/mca-kubecache"

// Le rapport et ses sondes utilisent les réglages publics du même dossier.
// La liste suit les variables exportées par diag_main dans le kit de référence.
func loadReportSettings(env map[string]string) error {
	root := env["MCA_DIAG_ROOT"]
	if root == "" {
		return nil
	}
	if env["MCA_DIAG_RECEIPT"] == "" {
		env["MCA_DIAG_RECEIPT"] = filepath.Join(root, ".local", "state", "platform-installation.json")
	}
	publicEnv := maps.Clone(env)
	publicEnv["SECRETS_FILE"] = os.DevNull
	cfg, err := day0.LoadConfig(&day0.Options{Mode: day0.ModeVerify, RootDir: root, Platform: day0.PlatformMacOSKiac, PlatformExplicit: true}, publicEnv)
	if err != nil {
		return err
	}
	for _, key := range []string{
		"MAC_FREE_WARN_GB", "PHANTOM_WARN_GB", "OMLX_BASE_URL", "OMLX_CODE_MODEL",
		"PLATEFORME_ATTENTE_PRETS_SECONDES", "PLATEFORME_ATTENTE_ARGO_SECONDES",
		"MCA_MAC_HOSTS_FILE", "CONTAINER_DATA_DIR", "MCA_STATE_FILE",
	} {
		if value, ok := cfg.Env[key]; ok {
			env[key] = value
		}
	}
	env["CLUSTER_NAME"] = cfg.ClusterName
	env["KUBE_CONTEXT"] = cfg.KubeContext
	env["OMLX_API_KEY_FILE"] = cfg.OMLXAPIKeyFile
	env["WOODPECKER_TOKEN_FILE"] = cfg.WoodpeckerTokenFile
	env["IMAGES_DIR"] = cfg.ImagesDir
	env["MANIFEST"] = cfg.Manifest
	for key, defaultValue := range map[string]string{
		"FORGEJO_HOST": cfg.ForgejoHost, "WOODPECKER_HOST": cfg.WoodpeckerHost,
		"SONARQUBE_HOST": cfg.SonarQubeHost, "ARGOCD_HOST": cfg.ArgoCDHost,
		"ADMIN_USER": cfg.AdminUser, "MCA_KUBE_CACHE_DIR": diagnosticKubeCacheDir,
	} {
		if env[key] == "" {
			env[key] = defaultValue
		}
	}
	return nil
}

func (p probeRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	return p.RunStdin(ctx, nil, name, args...)
}
func (p probeRunner) RunStdin(ctx context.Context, input io.Reader, name string, args ...string) (string, string, error) {
	remaining := time.Until(p.diagnostic.Budget.Deadline).Seconds()
	if deadline, ok := ctx.Deadline(); ok {
		remaining = min(remaining, time.Until(deadline).Seconds())
	}
	if remaining <= 0 {
		return "", "", context.DeadlineExceeded
	}
	var stdin *string
	if input != nil {
		raw, err := io.ReadAll(input)
		if err != nil {
			return "", "", err
		}
		v := string(raw)
		stdin = &v
	}
	res := p.diagnostic.RunCmd(p.layer, p.ident, append([]string{name}, args...), remaining, stdin, false, mapToEnvSlice(p.diagnostic.Env))
	if res.Code != 0 {
		return res.Out, res.Err, fmt.Errorf("%s : code %d", name, res.Code)
	}
	return res.Out, res.Err, nil
}

func (d *Diagnostic) probe(layer, id, probe string, args []string, timeout float64) CmdResult {
	if d.BridgeFn != nil {
		return d.BridgeFn(layer, id, probe, args, timeout)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout*float64(time.Second)))
	defer cancel()
	r := probeRunner{d, layer, id}
	data := d.envGet("CONTAINER_DATA_DIR", filepath.Join(d.Env["HOME"], "Library", "Application Support", "com.apple.container"))
	if probe == "libre" {
		raw, _, err := r.Run(ctx, "df", "-k", data)
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if err == nil && len(lines) > 1 {
			if fields := strings.Fields(lines[1]); len(fields) > 3 {
				if k, err := strconv.ParseInt(fields[3], 10, 64); err == nil {
					return CmdResult{Out: fmt.Sprint(k * 1024 / 1_000_000_000)}
				}
			}
		}
		return CmdResult{Code: 1, Err: "espace libre illisible"}
	}
	env := maps.Clone(d.Env)
	env["SECRETS_FILE"] = os.DevNull
	cfg, err := day0.LoadConfig(&day0.Options{Mode: day0.ModeVerify, RootDir: d.Root, Platform: day0.PlatformMacOSKiac, PlatformExplicit: true}, env)
	if err != nil {
		return CmdResult{Code: 1, Err: err.Error()}
	}
	cfg.ClusterName = d.Name
	cfg.KubeContext = d.Context
	cfg.KubeCacheDir = d.envGet("MCA_KUBE_CACHE_DIR", diagnosticKubeCacheDir)
	var out, errs strings.Builder
	code := 0
	switch probe {
	case "owner":
		code = day0.CheckOwner(ctx, cfg, r, "read", &errs)
	case "voisines":
		code = day0.RunPlatformsCheck(ctx, cfg, r, &out, &errs)
	case "depot":
		raw, e := day0.FollowedImageValues(ctx, cfg, r)
		err = e
		out.WriteString(raw)
	case "images":
		err = diagnosticImageRows(ctx, cfg, &out)
	case "fantome":
		for _, node := range args {
			path := filepath.Join(data, "containers", node, "rootfs.ext4")
			if _, err = os.Stat(path); err != nil {
				break
			}
			raw, _, e := r.Run(ctx, "stat", "-f", "%b", path)
			if e != nil {
				err = e
				break
			}
			blocks, e := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
			if e != nil {
				err = e
				break
			}
			raw, _, e = r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "--raw", "/api/v1/nodes/"+node+"/proxy/stats/summary")...)
			var stats struct {
				Node struct {
					FS struct {
						Used *int64 `json:"usedBytes"`
					}
				}
			}
			if e != nil || json.Unmarshal([]byte(raw), &stats) != nil || stats.Node.FS.Used == nil {
				err = errors.New("mesure de disque indisponible")
				break
			}
			_, _ = fmt.Fprintf(&out, "%s\t%d\n", node, max(int64(0), blocks*512-*stats.Node.FS.Used)/(1<<30))
		}
	default:
		err = fmt.Errorf("sonde inconnue : %s", probe)
	}
	if err != nil {
		code = 1
		errs.WriteString(err.Error())
	}
	return CmdResult{Code: code, Out: out.String(), Err: errs.String()}
}

func diagnosticImageRows(ctx context.Context, cfg *day0.Config, out io.Writer) error {
	lock, err := os.ReadFile(filepath.Join(cfg.ImagesDir, "versions.lock"))
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(cfg.Manifest)
	if err != nil {
		return err
	}
	type archive struct{ name, digest string }
	entries := map[string]archive{}
	for _, line := range strings.Split(string(raw), "\n") {
		v := strings.Split(line, "\t")
		if len(v) != 3 {
			continue
		}
		if _, dup := entries[v[0]]; dup {
			return fmt.Errorf("référence ambiguë dans images.txt : %s", v[0])
		}
		entries[v[0]] = archive{v[1], v[2]}
	}
	enc := json.NewEncoder(out)
	for _, line := range strings.Split(string(lock), "\n") {
		if err := ctx.Err(); err != nil {
			return err
		}
		v := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		if len(v) != 3 || v[0] != "LOCALIMAGE" {
			continue
		}
		role, ref := v[1], v[2]
		e, ok := entries[ref]
		if !ok || filepath.Base(e.name) != e.name || !strings.HasSuffix(e.name, ".tar") {
			return fmt.Errorf("archive non identifiée pour %s", ref)
		}
		row := ImageRow{Role: role, Ref: ref, Manifeste: e.digest, SourceCode: json.RawMessage("1"), ArchiveCode: json.RawMessage("1"), DigestCode: json.RawMessage("1")}
		expected, files, err := oci.SourceRecord(string(lock), ref)
		if err == nil {
			if current, err := oci.HashSourceFiles(cfg.RootDir, files); err == nil && current == expected {
				row.SourceCode = json.RawMessage("0")
			}
		}
		if archive, err := oci.ReadOCIDigests(filepath.Join(cfg.ImagesDir, e.name), "arm64"); err == nil {
			row.DigestCode = json.RawMessage("0")
			row.Digest = archive.ManifestDigest
			row.ConfigDigest = archive.ConfigDigest
			if expected != "" && expected == archive.SrcHashLabel {
				row.ArchiveCode = json.RawMessage("0")
			}
		}
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return nil
}
