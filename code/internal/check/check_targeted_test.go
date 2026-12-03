package check

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCheckAutomaticallySelectsChangedInputs(t *testing.T) {
	root := t.TempDir()
	t.Setenv(LockEnvVar, filepath.Join(root, "guard"))
	write := func(rel, data string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("code/go.mod", "module fixture\n")
	write("code/internal/check/check.go", "package check\n")
	write("docs/architecture/controller.md", "doc")
	var calls []string
	var units []CheckUnit
	for _, name := range []string{"go-vet", "go-test", "golangci-lint", "check-project-rules", "controller-doc"} {
		units = append(units, CheckUnit{Name: name, Run: func(string) (string, error) { calls = append(calls, name); return "", nil }})
	}
	opts := CheckAllOptions{Root: root, CustomUnits: units, Targeted: true, Processes: 1}
	for _, tc := range []struct {
		name, rel string
		want      []string
	}{
		{"premier contrôle", "", []string{"go-vet", "go-test", "golangci-lint", "check-project-rules", "controller-doc"}},
		{"inchangé", "", nil},
		{"documentation du contrôleur", "docs/architecture/controller.md", []string{"check-project-rules", "controller-doc"}},
		{"code modifié", "code/internal/check/check.go", []string{"go-vet", "go-test", "golangci-lint", "check-project-rules", "controller-doc"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.rel != "" {
				write(tc.rel, "changé")
			}
			calls = nil
			if rc := RunCheckAll(opts, io.Discard, io.Discard); rc != 0 {
				t.Fatal(rc)
			}
			if !slices.Equal(calls, tc.want) {
				t.Errorf("sélection automatique : %v, attendu %v", calls, tc.want)
			}
		})
	}

	mapPath := filepath.Join(root, ".local", "test-tmp", "go-test-map.json")
	if _, err := os.Stat(mapPath); err != nil {
		t.Fatalf("carte attendue à %s : %v", mapPath, err)
	}
}

func TestCheckMapDisabledByEnv(t *testing.T) {
	root := t.TempDir()
	t.Setenv(LockEnvVar, filepath.Join(root, "guard"))
	t.Setenv("MCA_MAP", "0")
	opts := CheckAllOptions{
		Root:        root,
		CustomUnits: []CheckUnit{{Name: "unit", Run: func(string) (string, error) { return "", nil }}},
	}
	if rc := RunCheckAll(opts, io.Discard, io.Discard); rc != 0 {
		t.Fatal(rc)
	}
	mapPath := filepath.Join(root, ".local", "test-tmp", "go-test-map.json")
	if _, err := os.Stat(mapPath); !os.IsNotExist(err) {
		t.Fatalf("MCA_MAP=0 ne doit pas écrire %s", mapPath)
	}
}

func TestCheckTargetsGoPackageAndItsConsumers(t *testing.T) {
	root := t.TempDir()
	t.Setenv(LockEnvVar, filepath.Join(root, "guard"))
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("CHECK_ROOT", root)
	callFile := filepath.Join(bin, "calls")
	t.Setenv("CHECK_CALLS", callFile)
	change := filepath.Join(root, "code", "a", "source.go")
	if err := os.MkdirAll(filepath.Dir(change), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(change, []byte("package a"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
echo "$*" >> "$CHECK_CALLS"
case "$1 $2" in
'list -f') echo "$CHECK_ROOT/code/a|fixture/a||"; echo "$CHECK_ROOT/code/b|fixture/b|fixture/a|"; echo "$CHECK_ROOT/code/c|fixture/c||";;
'list ./...') printf '%s\n' fixture/a fixture/b fixture/c;;
esac
`
	for name, body := range map[string]string{"go": script, "golangci-lint": "#!/bin/sh\nexit 0"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	opts := CheckAllOptions{Root: root, CustomUnits: []CheckUnit{{Name: "go-test", Run: func(string) (string, error) { return "", nil }}}}
	if rc := RunCheckAll(opts, io.Discard, io.Discard); rc != 0 {
		t.Fatal(rc)
	}
	if err := os.WriteFile(change, []byte("package a\nconst X=1"), 0o600); err != nil {
		t.Fatal(err)
	}
	opts.CustomUnits = nil
	opts.Targeted = true
	_ = RunCheckAll(opts, io.Discard, io.Discard)
	raw, err := os.ReadFile(callFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "test -race -count=1 fixture/a fixture/b\n") {
		t.Errorf("sélection des paquets et consommateurs incorrecte : %s", raw)
	}
}
