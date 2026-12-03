package day0

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	familyCluster     = "mca-verify"
	familyContext     = familyCluster + "-context"
	familyNode        = "kiac-" + familyCluster + "-control-plane"
	familyNeighbor    = familyCluster + "-clone"
	familyIP          = "192.0.2.10"
	familyPeerIP      = "192.0.2.11"
	familyMaster      = "mca-master"
	familyPublished   = "mca/services/values-published.yaml"
	familyInternetURL = "https://registry.npmjs.org/vary"
	familyAlpine      = "docker.io/library/alpine:3.19.1"
	familySHA         = "1111111111111111111111111111111111111111"
)

type verifyFamilyImage struct {
	ref, manifestDigest, configDigest string
	archive                           []byte
	manifest, config                  string
}

type verifyFamilyFixture struct {
	t                                                              *testing.T
	cfg                                                            *Config
	runner                                                         *fakeOpsRunner
	images                                                         map[string]verifyFamilyImage
	controllerRef                                                  string
	published, followed                                            string
	neighbor, portPublished, lanLeak, listenerAbsent, npmDown bool
	drift                                                          string
	networkRun                                                     []string
	livePod, createdPod, cleanedPod                                string
}

// Le scénario autonome n’utilise ni Git, ni un cluster, ni un fichier de configuration du poste.
func newVerifyFamilyFixture(t *testing.T) *verifyFamilyFixture {
	t.Helper()
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	// CollectLan consulte le nom local hors Runner. Un PATH vide de binaires empêche toute invocation sur le Mac.
	t.Setenv("PATH", root)
	configPath := filepath.Join(root, "config", "mca.env")
	writeVerifyFamilyFile(t, configPath, []byte("CLUSTER_NAME="+familyCluster+"\n"))
	writeVerifyFamilyFile(t, filepath.Join(root, "config", "projects.yaml"), []byte("projects: []\n"))
	hosts := filepath.Join(root, "hosts")
	writeVerifyFamilyFile(t, hosts, []byte(familyIP+" forgejo.mca.local woodpecker.mca.local sonarqube.mca.local argocd.mca.local\n"))
	woodpecker := filepath.Join(root, "woodpecker.token")
	writeVerifyFamilyFile(t, woodpecker, []byte("fake-woodpecker-token\n"))
	rootfs := filepath.Join(root, "container-data", "containers", familyNode, "rootfs.ext4")
	writeVerifyFamilyFile(t, rootfs, []byte("witness\n"))
	cfg, err := LoadConfig(&Options{Mode: ModeVerify, RootDir: root, Platform: PlatformMacOSKiac, PlatformExplicit: true}, map[string]string{
		"HOME": root, "KUBE_CONTEXT": familyContext, "TRAEFIK_LB_IP": familyIP,
		"MCA_MAC_HOSTS_FILE": hosts, "WOODPECKER_TOKEN_FILE": woodpecker,
		"CONTAINER_DATA_DIR": filepath.Join(root, "container-data"), "SKIP_LLM_PREFLIGHT": "1",
		"PLATEFORME_PAS_SECONDES": "0",
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg.InfraApps = []string{"mca-root"}
	f := &verifyFamilyFixture{t: t, cfg: cfg, images: map[string]verifyFamilyImage{}}
	f.runner = &fakeOpsRunner{fn: f.run}
	f.seedImages()
	return f
}

func writeVerifyFamilyFile(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func makeVerifyFamilyImage(t *testing.T, ref, sourceHash string) verifyFamilyImage {
	t.Helper()
	image := verifyFamilyImage{ref: ref}
	image.config = fmt.Sprintf(`{"os":"linux","architecture":"arm64","config":{"Labels":{"org.mca.src-hash":%q}}}`, sourceHash)
	image.configDigest = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(image.config)))
	image.manifest = fmt.Sprintf(`{"schemaVersion":2,"config":{"digest":%q}}`, image.configDigest)
	image.manifestDigest = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(image.manifest)))
	index := fmt.Sprintf(`{"schemaVersion":2,"manifests":[{"digest":%q,"platform":{"os":"linux","architecture":"arm64"}}]}`, image.manifestDigest)
	var blob bytes.Buffer
	tw := tar.NewWriter(&blob)
	for _, entry := range [][2]string{
		{"index.json", index},
		{"blobs/sha256/" + strings.TrimPrefix(image.manifestDigest, "sha256:"), image.manifest},
		{"blobs/sha256/" + strings.TrimPrefix(image.configDigest, "sha256:"), image.config},
	} {
		if err := tw.WriteHeader(&tar.Header{Name: entry[0], Size: int64(len(entry[1])), Mode: 0o600}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(entry[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	image.archive = blob.Bytes()
	return image
}

func (f *verifyFamilyFixture) seedImages() {
	f.t.Helper()
	var lock, manifest, sums, values strings.Builder
	values.WriteString("images:\n")
	for _, role := range [][2]string{
		{"controller-go", "controller"},
		{"ci-tools-go", "ciTools"},
		{"repair-node-go", "repairNode"},
		{"sonar-scanner-go", "sonarScanner"},
		{"ui-runner-go", "uiRunner"},
		{"renovate-go", "renovate"},
		{"restore-go", "restore"},
		{"sonar-gate-go", "sonarGate"},
	} {
		source := "code/" + role[0] + ".go"
		body := []byte("package witness // " + role[0] + "\n")
		writeVerifyFamilyFile(f.t, filepath.Join(f.cfg.RootDir, source), body)
		hash := fmt.Sprintf("%x", sha256.Sum256(append([]byte(source+"\n"), body...)))[:16]
		ref := "docker.io/local/mca-" + role[0] + ":src-" + hash
		image := makeVerifyFamilyImage(f.t, ref, hash)
		f.images[ref] = image
		archive := role[0] + ".tar"
		writeVerifyFamilyFile(f.t, filepath.Join(f.cfg.ImagesDir, archive), image.archive)
		fmt.Fprintf(&lock, "LOCALIMAGE\t%s\t%s\nSRC\t%s\t%s\nSRCFILE\t%s\t%s\n", role[0], ref, ref, hash, ref, source)
		fmt.Fprintf(&manifest, "%s\t%s\t%s\n", ref, archive, image.manifestDigest)
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(image.archive), archive)
		fmt.Fprintf(&values, "  %s: %q\n", role[1], ref)
		if role[1] == "controller" {
			f.controllerRef = ref
		}
	}
	fmt.Fprintf(&values, "  alpine: %q\n", familyAlpine)
	writeVerifyFamilyFile(f.t, filepath.Join(f.cfg.ImagesDir, "versions.lock"), []byte(lock.String()))
	writeVerifyFamilyFile(f.t, filepath.Join(f.cfg.ImagesDir, "images.txt"), []byte(manifest.String()))
	writeVerifyFamilyFile(f.t, filepath.Join(f.cfg.ImagesDir, "SHA256SUMS"), []byte(sums.String()))
	f.published = values.String()
	f.followed = f.published
}

func familyOutput(out string) (string, string, error) { return out, "", nil }

func (f *verifyFamilyFixture) run(name string, args ...string) (string, string, error) {
	line := strings.Join(args, " ")
	switch name {
	case "kubectl":
		return f.kube(args, line)
	case "container":
		return f.container(args, line)
	case "curl":
		return familyOutput(f.curl(args))
	case "git":
		if slices.Contains(args, "clone") {
			dest := args[len(args)-1]
			path, err := filepath.Rel(f.cfg.RootDir, dest)
			if err != nil || path == ".." || strings.HasPrefix(path, ".."+string(os.PathSeparator)) {
				return "", "", fmt.Errorf("destination Git hors du cas")
			}
			// , []byte(`command: ["/usr/local/bin/mca-osv-refresh"]`))
			// , []byte(`command: ["/usr/local/bin/mca-sonar-gate"]`))
			writeVerifyFamilyFile(f.t, filepath.Join(dest, familyPublished), []byte(f.followed))
			return familyOutput("")
		}
		if slices.Contains(args, "ls-files") {
			return familyOutput("")
		}
		if slices.Contains(args, "show") {
			return familyOutput(f.followed)
		}
		return familyOutput(familySHA)
	case "kiac":
		inventory := "NAME NODES STATE\n" + familyCluster + " 1/1 running\n"
		if f.neighbor {
			inventory += familyNeighbor + " 0/1 stopped\n"
		}
		return familyOutput(inventory)
	case "df":
		return familyOutput("Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/disk1 300000000 50000000 250000000 17% /\n")
	case "stat":
		return familyOutput("8\n")
	case "lsof":
		if f.portPublished {
			return familyOutput("p123\nccontainer-apiserver\n")
		}
		return "", "", errors.New("aucun écouteur")
	case "scutil":
		return familyOutput("VerifyMac\n")
	}
	return "", "", fmt.Errorf("commande non doublée : %s %s", name, line)
}

func (f *verifyFamilyFixture) kube(args []string, line string) (string, string, error) {
	switch {
	case strings.Contains(line, familyInternetURL):
		i := slices.Index(args, "run")
		if i < 0 || i+1 == len(args) {
			return "", "", errors.New("sonde npm attendue dans un pod")
		}
		f.networkRun = slices.Clone(args)
		f.createdPod, f.livePod = args[i+1], args[i+1]
		if f.npmDown {
			return "", "npm indisponible depuis le pod", errors.New("wget en échec")
		}
		return familyOutput("")
	case strings.Contains(line, "delete") && f.livePod != "" &&
		(slices.Contains(args, f.livePod) || slices.Contains(args, "pod/"+f.livePod)):
		f.cleanedPod, f.livePod = f.livePod, ""
		return familyOutput("")
	case strings.Contains(line, "get-contexts"):
		return familyOutput(familyContext + "\n")
	case strings.Contains(line, "get namespace") || strings.Contains(line, "get ns") || strings.Contains(line, "/readyz"):
		return familyOutput("ok\n")
	case strings.Contains(line, "/stats/summary"):
		return familyOutput(`{"node":{"fs":{"usedBytes":4096}}}`)
	case strings.Contains(line, "get nodes") && strings.Contains(line, "InternalIP"):
		return familyOutput(familyIP + "\n")
	case strings.Contains(line, "get nodes --no-headers"):
		return familyOutput(familyNode + " Ready control-plane 1d v1")
	case strings.Contains(line, "get nodes"):
		if slices.Contains(args, "json") {
			return familyOutput(fmt.Sprintf(`{"items":[{"metadata":{"name":%q},"status":{"addresses":[{"type":"InternalIP","address":%q}]}}]}`, familyNode, familyIP))
		}
		return familyOutput(familyNode + "\n")
	case strings.Contains(line, "get configmap mca-projects"):
		return familyOutput("")
	case strings.Contains(line, "get configmap mca-plateforme-etat") && strings.Contains(line, "governance_peers"):
		return familyOutput(fmt.Sprintf(`{%q:%q}`, familyMaster, familyPeerIP))
	case strings.Contains(line, "get configmap mca-installation"):
		return familyOutput(f.cfg.RootDir)
	case strings.Contains(line, "get secret mca-registry-token"):
		return familyOutput("ZmFrZS10b2tlbg==")
	case strings.Contains(line, "get jobs"):
		return familyOutput(`{"items":[{"metadata":{"name":"renovate-1"},"status":{"succeeded":1}}]}`)
	case strings.Contains(line, "mca-controller") && strings.Contains(line, "/api/state") && strings.Contains(line, "/healthz"):
		return familyOutput("{\"status\":\"ok\",\"signature_key\":true,\"woodpecker_token\":true}\n{\"halted\":{},\"security_debt\":{}}\n7200\n60\n1800000000\n")
	case strings.Contains(line, "mca-controller") && strings.Contains(line, "/api/state"):
		return familyOutput(`{"halted":{},"security_debt":{}}`)
	case strings.Contains(line, "get application mca-root"):
		return familyOutput(fmt.Sprintf(`{"spec":{"source":{"helm":{"parameters":[{"name":"services.repoURL","value":%q}]}}}}`, f.followedURL()))
	case strings.Contains(line, "get applications "):
		return familyOutput(fmt.Sprintf(`{"items":[{"metadata":{"name":"mca-root"},"spec":{"source":{"repoURL":%q}},"status":{"sync":{"status":"Synced","revision":%q},"health":{"status":"Healthy"}}}]}`, f.followedURL(), familySHA))
	case (strings.Contains(line, "get svc traefik") || strings.Contains(line, "get service traefik")):
		return familyOutput(familyIP)
	case strings.Contains(line, "traefik") && (slices.Contains(args, "deploy") || slices.Contains(args, "deployment")):
		arg := "--entrypoints.lan.address=:30080"
		if f.listenerAbsent {
			arg = "--entrypoints.web.address=:80/tcp"
		}
		return familyOutput(fmt.Sprintf(`{"spec":{"template":{"spec":{"containers":[{"name":"traefik","args":[%q]}]}}}}`, arg))
	case strings.Contains(line, "get pods -A --no-headers"):
		return familyOutput("mca-system controller-fixture 1/1 Running 0 5m\n")
	case strings.Contains(line, "get pods") && strings.Contains(line, "mca-controller"):
		ref := f.controllerRef
		imageID := f.images[ref].configDigest
		if f.drift == "pod" {
			imageID = "sha256:" + strings.Repeat("8", 64)
		}
		return familyOutput(fmt.Sprintf(`{"items":[{"metadata":{"name":"controller-fixture"},"spec":{"containers":[{"name":"controller","image":%q}]},"status":{"phase":"Running","conditions":[{"type":"Ready","status":"True"}],"containerStatuses":[{"name":"controller","ready":true,"image":%q,"imageID":%q}]}}]}`, ref, ref, "containerd://"+imageID))
	case strings.Contains(line, "get deploy") && strings.Contains(line, "mca-controller"):
		ref := f.controllerRef
		if f.drift == "deployment" {
			ref += "-ancien"
		}
		if strings.Contains(line, "jsonpath=") {
			if strings.Contains(line, "env") {
				return familyOutput("")
			}
			return familyOutput(ref)
		}
		return familyOutput(fmt.Sprintf(`{"spec":{"template":{"spec":{"containers":[{"name":"controller","image":%q}]}}}}`, ref))
	case strings.Contains(line, "get job mca-llm-preflight -o json"):
		return familyOutput(`{"status":{"succeeded":1}}`)
	case strings.Contains(line, "get pod mca-pulltest-"):
		return familyOutput(`{"status":{"phase":"Succeeded"}}`)
	case strings.Contains(line, "logs job/mca-netpol-test"):
		return familyOutput("BLOCKED apiserver\nBLOCKED forgejo\nBLOCKED argocd\nBLOCKED woodpecker\nREACHABLE controller-health\nNO-TOKEN\n")
	}
	return familyOutput("")
}

func (f *verifyFamilyFixture) followedURL() string {
	return "http://forgejo.mca.local/ci-admin/infra-gitops.git"
}

func (f *verifyFamilyFixture) container(args []string, line string) (string, string, error) {
	switch {
	case slices.Contains(args, "ls") && !slices.Contains(args, "exec") && !slices.Contains(args, "image"),
		slices.Contains(args, "list") && !slices.Contains(args, "image"):
		return familyOutput(familyNode + "\n")
	case strings.Contains(line, "image list") || strings.Contains(line, "image ls"):
		var rows []string
		for ref, image := range f.images {
			rows = append(rows, fmt.Sprintf(`{"configuration":{"name":%q},"variants":[{"digest":%q,"platform":{"os":"linux","architecture":"arm64"}}]}`, ref, image.manifestDigest))
		}
		return familyOutput("[" + strings.Join(rows, ",") + "]")
	case strings.Contains(line, "image save"):
		image, ok := f.images[args[len(args)-1]]
		idx := slices.Index(args, "--output")
		if !ok || idx < 0 || idx+1 == len(args) {
			return "", "", errors.New("export magasin non doublé")
		}
		path, err := filepath.Rel(f.cfg.RootDir, args[idx+1])
		if err != nil || path == ".." || strings.HasPrefix(path, ".."+string(os.PathSeparator)) {
			return "", "", errors.New("destination de l'export magasin hors du cas")
		}
		if f.drift == "store" && image.ref == f.controllerRef {
			image = makeVerifyFamilyImage(f.t, image.ref, "different-store-label")
		}
		writeVerifyFamilyFile(f.t, args[idx+1], image.archive)
		return familyOutput("")
	case strings.Contains(line, "images ls"):
		ref := strings.TrimPrefix(args[len(args)-1], "name==")
		image, ok := f.images[ref]
		if !ok || (f.drift == "node" && ref == f.controllerRef) {
			return familyOutput("REF TYPE DIGEST SIZE PLATFORMS LABELS\n")
		}
		return familyOutput(fmt.Sprintf("REF TYPE DIGEST SIZE PLATFORMS LABELS\n%s application/vnd.oci.image.manifest.v1+json %s 1MiB linux/arm64 -\n", ref, image.manifestDigest))
	case strings.Contains(line, "content get"):
		digest := args[len(args)-1]
		for _, image := range f.images {
			if image.manifestDigest == digest {
				return familyOutput(image.manifest)
			}
			if image.configDigest == digest {
				return familyOutput(image.config)
			}
		}
		return "", "", errors.New("blob absent")
	case strings.Contains(line, "images push"):
		return familyOutput("")
	}
	return "", "", fmt.Errorf("container inattendu : %s", line)
}

func (f *verifyFamilyFixture) curl(args []string) string {
	rawURL := args[len(args)-1]
	parsed, _ := url.Parse(rawURL)
	path := parsed.Path
	code, body := 200, "{}"
	switch {
	case strings.HasSuffix(path, "/branch_protections/main"):
		body = `{"enable_push":false,"enable_merge_whitelist":true,"merge_whitelist_usernames":["ci-admin"],"enable_status_check":true,"status_check_contexts":["ci/woodpecker/pr/infra-check"],"required_approvals":0,"apply_to_admins":true}`
	case strings.HasSuffix(path, "/hooks"):
		body = `[{"active":true,"config":{"url":"http://woodpecker.mca.local/hook"}}]`
	case strings.Contains(path, "/repos/lookup/"):
		repo := strings.TrimPrefix(path, "/api/repos/lookup/")
		body = fmt.Sprintf(`{"id":1,"full_name":%q,"active":true,"forge_remote_id":"1"}`, repo)
	case parsed.Port() == "30080" && slices.Contains(args, "-X"):
		code = 404
	case strings.HasSuffix(path, "/branches/main"):
		body = fmt.Sprintf(`{"commit":{"id":%q,"message":"verification\n\nMca-Commit: 1234567"}}`, familySHA)
	case strings.HasSuffix(path, "/"+familyPublished):
		body = f.published
	case strings.HasSuffix(path, "/raw/sonarqube/resources/quality-gate.yaml"):
		body = "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: sonar-quality-gate\ndata:\n  gate.json: |\n    {\"name\":\"MCA\",\"default\":true,\"conditions\":[{\"metric\":\"bugs\",\"op\":\"GT\",\"error\":\"0\"}]}\n"
	case strings.HasSuffix(path, "/api/qualitygates/list"):
		body = `{"qualitygates":[{"name":"MCA","isDefault":true}]}`
	case strings.HasSuffix(path, "/api/qualitygates/show"):
		body = `{"name":"MCA","conditions":[{"metric":"bugs","op":"GT","error":"0"}]}`
	case parsed.Port() == "30080":
		allowed := (path == "/ci-admin/infra-gitops.git/info/refs" && parsed.Query().Get("service") == "git-upload-pack") ||
			strings.HasSuffix(path, "/version")
		leak := f.lanLeak && parsed.Query().Get("service") == "git-receive-pack"
		if !allowed && !leak {
			code = 404
		}
	case strings.HasSuffix(path, "/api/user") || path == "/api/v1/user":
		body = `{"login":"ci-admin"}`
	default:
		body = `{"id":1}`
	}
	if i := slices.Index(args, "-w"); i >= 0 && i+1 < len(args) {
		return bodyWithVerifyHTTPCode(args[i+1], body, code)
	}
	return body
}

func bodyWithVerifyHTTPCode(format, body string, code int) string {
	if format == "%{http_code}" {
		return fmt.Sprint(code)
	}
	return body + "\n" + fmt.Sprint(code) + "\n"
}

func (f *verifyFamilyFixture) verify() (int, string) {
	f.t.Helper()
	var stdout, stderr bytes.Buffer
	code := Verify(context.Background(), f.cfg, f.runner, &stdout, &stderr)
	return code, stdout.String() + "\n" + stderr.String()
}

func requireVerifyFamily(t *testing.T, report, mark string, words ...string) {
	t.Helper()
	_, summary, _ := strings.Cut(report, "=== Résumé ===")
	for _, line := range strings.Split(summary, "\n") {
		line = strings.ToLower(strings.TrimSpace(line))
		if mark == "✖" && strings.HasPrefix(line, "✗ échec — ") {
			line = "✖ " + strings.TrimPrefix(line, "✗ échec — ")
		}
		if !strings.HasPrefix(line, mark+" ") {
			continue
		}
		all := true
		for _, word := range words {
			all = all && strings.Contains(line, strings.ToLower(word))
		}
		if all {
			return
		}
	}
	t.Fatalf("ligne %s pour %v absente du résumé :\n%s", mark, words, report)
}

// V06 — Bash 6090–6096. Un conflit de préfixe kiac est un échec même si le voisin est arrêté.
func TestVerifyV06NeighboringPlatforms(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		t.Run(fmt.Sprintf("conflict=%t", conflict), func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			f.neighbor = conflict
			code, report := f.verify()
			if conflict {
				requireVerifyFamily(t, report, "✖", "plateformes du Mac", familyNeighbor)
				if code != 1 {
					t.Fatalf("conflit attendu en échec, code %d :\n%s", code, report)
				}
			} else {
				requireVerifyFamily(t, report, "✔", "plateformes du Mac")
				if code != 0 {
					t.Fatalf("plateformes compatibles, code %d :\n%s", code, report)
				}
			}
			if !slices.Contains(f.runner.calls, "kiac get clusters") {
				t.Fatal("inventaire des plateformes voisines non relu")
			}
			for _, call := range f.runner.calls {
				if strings.HasPrefix(call, "kiac ") && call != "kiac get clusters" {
					t.Fatalf("commande kiac autre que la lecture d'inventaire : %s", call)
				}
			}
		})
	}
}

// V07 — Bash 4008–4050. Le cache, le magasin, le nœud, les deux dépôts,
// le Deployment et le pod sont doublés séparément. Le pod Go justifie son image par le digest de configuration OCI.
func TestVerifyV07LocalImagesAlignment(t *testing.T) {
	for _, tc := range []struct{ drift, layer string }{
		{"", ""}, {"sources", "sources"}, {"cache", "cache"}, {"store", "magasin"}, {"node", familyNode},
		{"own", "dépôt propre"}, {"followed", "dépôt suivi"}, {"deployment", "Deployment"}, {"pod", "pod"},
	} {
		t.Run("drift="+tc.drift, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			f.drift = tc.drift
			switch tc.drift {
			case "sources":
				writeVerifyFamilyFile(t, filepath.Join(f.cfg.RootDir, "code", "controller-go.go"), []byte("package changed\n"))
			case "cache":
				writeVerifyFamilyFile(t, filepath.Join(f.cfg.ImagesDir, "controller-go.tar"), []byte("archive tronquée\n"))
			case "own":
				f.published = strings.Replace(f.published, f.controllerRef, f.controllerRef+"-ancien", 1)
			case "followed":
				f.followed = strings.Replace(f.followed, f.controllerRef, f.controllerRef+"-ancien", 1)
			}
			code, report := f.verify()
			if tc.drift == "" {
				requireVerifyFamily(t, report, "✔", "images", "align")
				if code != 0 {
					t.Fatalf("images alignées, code %d :\n%s", code, report)
				}
			} else {
				requireVerifyFamily(t, report, "✖", "images", tc.layer)
				if code != 1 {
					t.Fatalf("dérive de la couche %s, code %d :\n%s", tc.layer, code, report)
				}
			}
			if tc.drift != "" {
				return
			}
			for _, reading := range []string{
				"container image list", "container image save", familyNode + " ctr",
				"/raw/" + familyPublished, "infra-gitops.git",
				"mca-controller -o json", "app=mca-controller",
			} {
				if !strings.Contains(strings.Join(f.runner.calls, "\n"), reading) {
					t.Errorf("preuve de lecture absente : %s", reading)
				}
			}
		})
	}
}

func TestVerifyV07MissingRequiredReferenceAndDiagnostics(t *testing.T) {
	for _, role := range []string{"ci-tools", "ui-runner"} {
		t.Run("référence requise absente "+role, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			if role == "ui-runner" {
				writeVerifyFamilyFile(t, f.cfg.ProjectsConfigFile, []byte("projects: [{name: demo-app, repo: ci-admin/demo-app, ui: {}}]\n"))
			}
			path := filepath.Join(f.cfg.ImagesDir, "versions.lock")
			lock, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var lines []string
			for _, line := range strings.Split(string(lock), "\n") {
				if ref, found := strings.CutPrefix(line, "LOCALIMAGE\t"+role+"-go\t"); found {
					f.published = strings.ReplaceAll(f.published, ref, "")
					f.followed = f.published
					continue
				}
				lines = append(lines, line)
			}
			writeVerifyFamilyFile(t, path, []byte(strings.Join(lines, "\n")))
			code, report := f.verify()
			if code != 1 {
				t.Errorf("référence %s absente : code=%d, attendu=1", role, code)
			}
			requireVerifyFamily(t, report, "✖", "images", "référence de l'image locale '"+role+"' absente", "versions.lock")
		})
	}
	t.Run("dépôt illisible", func(t *testing.T) {
		f := newVerifyFamilyFixture(t)
		original := f.runner.fn
		f.runner.fn = func(tool string, args ...string) (string, string, error) {
			if tool == "curl" && strings.Contains(args[len(args)-1], "/raw/"+familyPublished) {
				return familyOutput("{}\n503\n")
			}
			return original(tool, args...)
		}
		code, report := f.verify()
		if code != 1 {
			t.Errorf("dépôt propre illisible : code=%d, attendu=1", code)
		}
		requireVerifyFamily(t, report, "✖", "images", "dépôt propre illisible (HTTP 503)")
	})
}



// V09 — Bash 6114–6116. La doublure laisse le pod présent même après wget.
// Chaque issue doit déclencher un nettoyage explicite du pod qui vient d'être créé.
func TestVerifyV09InternetAndPodCleanup(t *testing.T) {
	for _, down := range []bool{false, true} {
		t.Run(fmt.Sprintf("npm-down=%t", down), func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			f.npmDown = down
			code, report := f.verify()
			mark, wantCode := "✔", 0
			if down {
				mark, wantCode = "✖", 1
			}
			requireVerifyFamily(t, report, mark, "accès Internet sortant", "registre npm")
			if code != wantCode {
				t.Fatalf("code=%d attendu=%d :\n%s", code, wantCode, report)
			}
			args := strings.Join(f.networkRun, " ")
			for _, want := range []string{"run verify-net-", "--rm", "-i", "--restart=Never", "--quiet", "--image=" + familyAlpine, "-- wget -q -O /dev/null -T 8 " + familyInternetURL} {
				if !strings.Contains(args, want) {
					t.Errorf("commande du pod : %q manquant dans %q", want, args)
				}
			}
			if f.createdPod == "" || f.cleanedPod != f.createdPod || f.livePod != "" {
				t.Fatalf("nettoyage : créé=%q, supprimé=%q, encore présent=%q", f.createdPod, f.cleanedPod, f.livePod)
			}
		})
	}
}


func TestVerifyDebtWarningsKeepSuccessfulExit(t *testing.T) {
	f := newVerifyFamilyFixture(t)
	f.runner.fn = func(tool string, args ...string) (string, string, error) {
		cmd := strings.Join(args, " ")
		if tool == "kubectl" && strings.Contains(cmd, "/api/state") && !strings.Contains(cmd, "/healthz") {
			return familyOutput(`{"security_debt":{"demo":{"quality_issues":2,"vulnerabilities":1,"waiting_prs":[42],"last_scan":1234}}}`)
		}
		return f.run(tool, args...)
	}
	rc, text := f.verify()
	if rc != 0 || !strings.Contains(text, "⚠ dette de sécurité de demo") || !strings.Contains(text, "#42") {
		t.Fatalf("rc %d : %s", rc, text)
	}
}

