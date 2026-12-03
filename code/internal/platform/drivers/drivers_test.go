package drivers

import (
	"archive/tar"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStub(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatalf("write stub %s: %v", name, err)
	}
	return p
}

func makeMinimalOCITar(t *testing.T, dir, filename, ref string) string {
	t.Helper()
	p := filepath.Join(dir, filename)
	f, err := os.Create(p)
	if err != nil {
		t.Fatalf("create tar: %v", err)
	}
	defer func() { _ = f.Close() }()
	tw := tar.NewWriter(f)
	idx := map[string]any{
		"schemaVersion": 2,
		"manifests": []map[string]any{
			{
				"digest":      "sha256:" + strings.Repeat("a", 64),
				"annotations": map[string]string{"org.opencontainers.image.ref.name": ref},
			},
		},
	}
	raw, _ := json.Marshal(idx)
	_ = tw.WriteHeader(&tar.Header{Name: "index.json", Mode: 0o644, Size: int64(len(raw))})
	_, _ = tw.Write(raw)
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	return p
}

func TestFactoryAndInterfaceCompliance(t *testing.T) {
	var _ Driver = (*MacKiacDriver)(nil)
	var _ Driver = (*LinuxK3sDriver)(nil)

	dMac, err := New(PlatformMacKiac, Options{ClusterName: "c1", KubeContext: "ctx1"})
	if err != nil || dMac.Name() != PlatformMacKiac || dMac.KubeContext() != "ctx1" {
		t.Fatalf("mac driver unexpected: %v %v", dMac, err)
	}
	dLin, err := New(PlatformLinuxK3s, Options{ClusterName: "c2", KubeContext: "k3s-ctx"})
	if err != nil || dLin.Name() != PlatformLinuxK3s || dLin.KubeContext() != "k3s-ctx" {
		t.Fatalf("linux driver unexpected: %v %v", dLin, err)
	}
	if _, err := New("docker-desktop", Options{}); err == nil {
		t.Fatalf("expected error for unknown platform")
	}
}

func TestMacKiacDriverLifecycle(t *testing.T) {
	stubDir := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "calls.log")
	stateDir := t.TempDir()

	writeStub(t, stubDir, "container", `
echo "container $*" >> "`+logFile+`"
if [ "$1" = "system" ] && [ "$2" = "status" ]; then
    exit 0
fi
if [ "$1" = "list" ]; then
    if [ -f "`+stateDir+`/stopped" ]; then exit 0; fi
    printf "kiac-test-cluster-control-plane\nkiac-test-cluster-worker-0\nkiac-test-cluster-2-worker-0\n"
    exit 0
fi
exit 0
`)
	writeStub(t, stubDir, "kiac", `
echo "kiac $*" >> "`+logFile+`"
if [ "$1" = "get" ] && [ "$2" = "clusters" ]; then
    printf "NAME STATUS\n"
    if [ -f "`+stateDir+`/exists" ]; then
        printf "test-cluster running\n"
    fi
    exit 0
fi
if [ "$1" = "create" ]; then
    touch "`+stateDir+`/exists"
    exit 0
fi
if [ "$1" = "stop" ]; then
    touch "`+stateDir+`/stopped"
    exit 0
fi
if [ "$1" = "delete" ]; then
    rm -f "`+stateDir+`/exists"
    exit 0
fi
exit 0
`)
	writeStub(t, stubDir, "kubectl", `
echo "kubectl $*" >> "`+logFile+`"
case "$*" in
    *"config current-context"*) echo "kiac-test-cluster" ;;
    *"config get-contexts"*) printf "kiac-test-cluster\nother-ctx\n" ;;
    *"get service traefik"*) echo "192.168.64.42" ;;
    *"get nodes"*) printf "kiac-test-cluster-control-plane\nkiac-test-cluster-worker-0\n" ;;
esac
exit 0
`)
	t.Setenv("PATH", stubDir+":/usr/bin:/bin")

	drv := NewMacKiacDriver(Options{
		ClusterName: "test-cluster",
		KubeContext: "test-cluster-context",
		LANPort:     30080,
	})

	if err := drv.CheckPrereqs(); err != nil {
		t.Fatalf("CheckPrereqs failed: %v", err)
	}
	exists, err := drv.ClusterExists()
	if err != nil || exists {
		t.Fatalf("expected exists=false before create, got %v err=%v", exists, err)
	}
	if err := drv.EnsureCluster(); err != nil {
		t.Fatalf("EnsureCluster failed: %v", err)
	}
	exists, err = drv.ClusterExists()
	if err != nil || !exists {
		t.Fatalf("expected exists=true after create, got %v err=%v", exists, err)
	}
	tarPath := makeMinimalOCITar(t, t.TempDir(), "img.tar", "docker.io/local/mca-controller-go:src-abc")
	if err := drv.LoadImage(tarPath); err != nil {
		t.Fatalf("LoadImage failed: %v", err)
	}
	ip, err := drv.ClusterIP()
	if err != nil || ip != "192.168.64.42" {
		t.Fatalf("ClusterIP got %q err=%v", ip, err)
	}
	nodes, err := drv.RunningNodes()
	if err != nil || len(nodes) != 2 {
		t.Fatalf("RunningNodes should filter out kiac-test-cluster-2-worker-0, got %v err=%v", nodes, err)
	}
	if err := drv.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if err := drv.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if err := drv.Delete(); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	raw, _ := os.ReadFile(logFile)
	calls := string(raw)
	for _, want := range []string{
		"kiac create cluster --name test-cluster",
		"-p 30080:30080",
		"kubectl config set-context test-cluster-context --cluster=kiac-test-cluster --user=kiac-test-cluster",
		"kubectl config delete-context kiac-test-cluster",
		"container image load --input " + tarPath,
		"kiac load image docker.io/local/mca-controller-go:src-abc --name test-cluster",
		"kiac resume cluster --name test-cluster",
		"kiac stop node kiac-test-cluster-worker-0 --name test-cluster",
		"kiac delete cluster --name test-cluster",
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("expected call %q in log:\n%s", want, calls)
		}
	}
	// Vérifier que worker-0 est arrêté avant control-plane
	iWorker := strings.Index(calls, "kiac stop node kiac-test-cluster-worker-0")
	iCP := strings.Index(calls, "kiac stop node kiac-test-cluster-control-plane")
	if iWorker < 0 || iCP < 0 || iWorker > iCP {
		t.Errorf("worker must be stopped before control-plane: iWorker=%d iCP=%d", iWorker, iCP)
	}
}

func TestLinuxK3sDriverLifecycleAndNetworkPolicy(t *testing.T) {
	stubDir := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "k3s.log")
	airgapDir := filepath.Join(t.TempDir(), "agent-images")
	kubeconfig := filepath.Join(t.TempDir(), "k3s.yaml")
	uninstall := filepath.Join(t.TempDir(), "k3s-uninstall.sh")
	_ = os.WriteFile(kubeconfig, []byte("apiVersion: v1\nkind: Config\n"), 0o600)
	_ = os.WriteFile(uninstall, []byte("#!/bin/sh\necho uninstall >> \""+logFile+"\"\n"), 0o755)

	writeStub(t, stubDir, "systemctl", `
echo "systemctl $*" >> "`+logFile+`"
if [ "$1" = "cat" ]; then exit 0; fi
if [ "$1" = "is-active" ]; then echo "active"; exit 0; fi
exit 0
`)
	writeStub(t, stubDir, "k3s", `
echo "k3s $*" >> "`+logFile+`"
if [ "$1" = "ctr" ]; then
    if [ "${FAIL_CTR:-0}" = "1" ]; then echo "ctr error" >&2; exit 1; fi
    exit 0
fi
exit 0
`)
	writeStub(t, stubDir, "kubectl", `
echo "kubectl $*" >> "`+logFile+`"
case "$*" in
    *"/readyz"*) echo "ok" ;;
    *"get service traefik"*) echo "192.168.1.100" ;;
esac
exit 0
`)
	t.Setenv("PATH", stubDir+":/usr/bin:/bin")

	drv := NewLinuxK3sDriver(Options{
		ClusterName:        "mca-linux",
		KubeContext:        "default",
		KubeConfigPath:     kubeconfig,
		AirgapImagesDir:    airgapDir,
		K3sUninstallScript: uninstall,
		LLMBaseURL:         "https://api.openai.com/v1",
		ArchOverride:       "amd64",
	})

	if err := drv.CheckPrereqs(); err != nil {
		t.Fatalf("CheckPrereqs failed: %v", err)
	}
	exists, err := drv.ClusterExists()
	if err != nil || !exists {
		t.Fatalf("expected ClusterExists=true, got %v err=%v", exists, err)
	}
	if err := drv.EnsureCluster(); err != nil {
		t.Fatalf("EnsureCluster failed: %v", err)
	}
	tarPath := filepath.Join(t.TempDir(), "controller-amd64.tar")
	_ = os.WriteFile(tarPath, []byte("tar-data"), 0o644)
	if err := drv.LoadImage(tarPath); err != nil {
		t.Fatalf("LoadImage via ctr failed: %v", err)
	}
	// Repli airgap quand ctr échoue
	t.Setenv("FAIL_CTR", "1")
	if err := drv.LoadImage(tarPath); err != nil {
		t.Fatalf("LoadImage airgap fallback failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(airgapDir, "controller-amd64.tar")); err != nil {
		t.Fatalf("expected image copied into airgap dir: %v", err)
	}
	ip, err := drv.ClusterIP()
	if err != nil || ip != "192.168.1.100" {
		t.Fatalf("ClusterIP got %q err=%v", ip, err)
	}
	if err := drv.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if err := drv.Delete(); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// NetworkPolicy externe OpenAI (C-143 / C-069)
	np, err := drv.WorkerNetworkPolicy("mca-workers", "https://api.openai.com/v1")
	if err != nil {
		t.Fatalf("WorkerNetworkPolicy failed: %v", err)
	}
	for _, want := range []string{
		"kind: NetworkPolicy",
		"namespace: mca-workers",
		`mca.io/llm-host: "api.openai.com"`,
		"port: 443",
		"- 10.0.0.0/8",
		"- 192.168.0.0/16",
		"kubernetes.io/metadata.name: mca-system",
	} {
		if !strings.Contains(np, want) {
			t.Errorf("NetworkPolicy missing %q:\n%s", want, np)
		}
	}
	// Cas IP explicite
	npIP, err := drv.WorkerNetworkPolicy("mca-workers", "http://203.0.113.10:8443/v1")
	if err != nil || !strings.Contains(npIP, "cidr: 203.0.113.10/32") || !strings.Contains(npIP, "port: 8443") {
		t.Fatalf("unexpected IP NetworkPolicy: err=%v\n%s", err, npIP)
	}
	// URL invalide refusée
	if _, err := drv.WorkerNetworkPolicy("mca-workers", "ftp://bad"); err == nil {
		t.Fatalf("expected error for invalid LLM_BASE_URL scheme")
	}
}
