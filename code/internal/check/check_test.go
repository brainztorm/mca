package check

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func realControllerSrcDir(t *testing.T) string {
	t.Helper()
	root, err := RepoRoot("")
	if err != nil {
		t.Fatalf("RepoRoot: %v", err)
	}
	return filepath.Join(root, "code", "internal", "controller")
}

// fixtureControllerDoc construit un document controller.md autonome aligné sur les 22 routes
// MCA (sans demo-hold) et les 16 états de tâche du contrôleur Go, afin de tester controller-doc
// indépendamment de la mise à jour documentaire prévue au lot L6.
func fixtureControllerDoc(t *testing.T) string {
	t.Helper()
	doc := `# Contrôleur MCA

## 2.4 Catalogue des routes

22 routes HTTP déclarées dans le contrôleur Go MCA.

| # | Route | Appelant | Auth | Rôle | État | Codes |
|---|---|---|---|---|---|---|
| 1 | ` + "`POST /extension/woodpecker`" + ` | woodpecker | sig | pipeline | aucun | 200 |
| 2 | ` + "`GET /healthz`" + ` | probes | aucune | santé | aucun | 200 |
| 3 | ` + "`POST /api/candidate/policy`" + ` | ci | jeton | politique | task | 200 |
| 4 | ` + "`POST /api/candidate/security-gate`" + ` | ci | jeton | sécurité | task | 200 |
| 5 | ` + "`POST /api/reference/security`" + ` | ci | jeton | référence | ref | 200 |
| 6 | ` + "`POST /api/candidate/quality-gate`" + ` | ci | jeton | qualité | task | 200 |
| 7 | ` + "`POST /api/preview`" + ` | ci | jeton | preview | task | 200 |
| 8 | ` + "`GET /api/preview/{pid}/status?digest=`" + ` | ci | jeton | statut preview | task | 200 |
| 9 | ` + "`POST /api/evidence`" + ` | ci | jeton | preuves | task | 200 |
| 10 | ` + "`POST /api/candidate-result`" + ` | ci | jeton | décision | task | 200 |
| 11 | ` + "`POST /api/main/verify`" + ` | ci | jeton | vérif main | violations | 200 |
| 12 | ` + "`GET /api/worker/task`" + ` | worker | jeton | tâche | aucun | 200 |
| 13 | ` + "`GET /api/worker/snapshot`" + ` | worker | jeton | archive | aucun | 200 |
| 14 | ` + "`POST /api/worker/patch`" + ` | worker | jeton | correctif | task | 200 |
| 15 | ` + "`POST /api/ui-agent`" + ` | ci | jeton | ui job | task | 200 |
| 16 | ` + "`GET /api/ui-agent/{job}`" + ` | ci | jeton | verdict ui | aucun | 200 |
| 17 | ` + "`POST /api/worker/ui-artifact`" + ` | worker | jeton | capture | fichier | 200 |
| 18 | ` + "`POST /api/worker/ui-report`" + ` | worker | jeton | rapport ui | task | 200 |
| 19 | ` + "`POST /api/admin/resume-project`" + ` | admin | jeton | reprise | halted | 200 |
| 20 | ` + "`POST /api/admin/forget-project`" + ` | admin | jeton | oubli | tasks | 200 |
| 21 | ` + "`POST /api/admin/platform-pause`" + ` | admin | jeton | pause | pause | 200 |
| 22 | ` + "`GET /api/state`" + ` | admin | jeton | état | aucun | 200 |

## 2.6 États d'une tâche

` + "```mermaid" + `
stateDiagram-v2
    state "new" as new_state
    state "validating" as validating
    state "awaiting-ci" as awaiting_ci
    state "retrying" as retrying
    state "fixing" as fixing
    state "queued-fix" as queued_fix
    state "retry-fix" as retry_fix
    state "rebased" as rebased
    state "awaiting-rebase" as awaiting_rebase
    state "awaiting-security" as awaiting_security
    state "validated" as validated
    state "merged" as merged
    state "promoted" as promoted
    state "rolled-back" as rolled_back
    state "escalated" as escalated
    state "obsolete" as obsolete
` + "```" + `
`
	path := filepath.Join(t.TempDir(), "controller.md")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixtureControllerRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "code", "internal", "controller"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs", "architecture"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "code", "go.mod"), []byte("module fixture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctrlSrc := `package controller

func register() {
	addRoute("GET", "/healthz", nil)
	addRoute("GET", "/api/state", nil)
}

func transition(t *Task) {
	t.State = "new"
	t.State = "validated"
}
`
	if err := os.WriteFile(filepath.Join(root, "code", "internal", "controller", "routes.go"), []byte(ctrlSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := `# Contrôleur MCA

## 2.4 Catalogue des routes

2 routes HTTP déclarées.

| # | Route |
|---|---|
| 1 | ` + "`GET /healthz`" + ` |
| 2 | ` + "`GET /api/state`" + ` |

## 2.6 États d'une tâche

` + "```mermaid" + `
stateDiagram-v2
    state "new" as new_state
    state "validated" as validated
` + "```" + `
`
	if err := os.WriteFile(filepath.Join(root, "docs", "architecture", "controller.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// --- controller-doc ---

func TestControllerDoc_MatchesRealControllerSources(t *testing.T) {
	docPath := fixtureControllerDoc(t)
	srcDir := realControllerSrcDir(t)
	var out, errBuf bytes.Buffer
	code := Run([]string{"controller-doc", "--doc", docPath, "--src-dir", srcDir}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("controller-doc a échoué (code %d) :\n%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "22 routes HTTP, 16 états de tâche conformes") {
		t.Fatalf("sortie inattendue : %q", out.String())
	}
	rep, err := CheckControllerDoc(docPath, srcDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, rk := range rep.CodeRoutes {
		if strings.Contains(rk.Path, "demo-hold") {
			t.Fatalf("la route retirée %s ne doit plus figurer dans le contrôleur MCA", rk)
		}
	}
	for _, forbidden := range []string{"done", "removed", "active", "committing", "waiting", "rolling-back", "covered"} {
		if slices.Contains(rep.CodeStates, forbidden) {
			t.Fatalf("état non-tâche %q ne doit pas figurer dans CodeStates: %v", forbidden, rep.CodeStates)
		}
	}
}

func TestControllerDoc_ExtraRouteInDocFails(t *testing.T) {
	docPath := fixtureControllerDoc(t)
	srcDir := realControllerSrcDir(t)
	orig, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	modified := strings.Replace(string(orig),
		"| 22 | `GET /api/state`",
		"| 22 | `GET /api/state` | admin | jeton | état | aucun | 200 |\n| 23 | `POST /api/admin/demo-hold`",
		1)
	tmpDoc := filepath.Join(t.TempDir(), "controller.md")
	if err := os.WriteFile(tmpDoc, []byte(modified), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"controller-doc", "--doc", tmpDoc, "--src-dir", srcDir}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("route en trop devait retourner code 1, obtenu %d", code)
	}
	if !strings.Contains(errBuf.String(), "POST /api/admin/demo-hold") {
		t.Fatalf("diff attendu mentionnant POST /api/admin/demo-hold, obtenu:\n%s", errBuf.String())
	}
}

func TestControllerDoc_MissingRouteInDocFails(t *testing.T) {
	docPath := fixtureControllerDoc(t)
	srcDir := realControllerSrcDir(t)
	orig, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, line := range strings.Split(string(orig), "\n") {
		if strings.Contains(line, "`GET /healthz`") {
			continue
		}
		kept = append(kept, line)
	}
	tmpDoc := filepath.Join(t.TempDir(), "controller.md")
	if err := os.WriteFile(tmpDoc, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"controller-doc", "--doc", tmpDoc, "--src-dir", srcDir}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("route manquante devait retourner code 1, obtenu %d", code)
	}
	if !strings.Contains(errBuf.String(), "GET /healthz") {
		t.Fatalf("diff attendu mentionnant GET /healthz, obtenu:\n%s", errBuf.String())
	}
}

func TestControllerDoc_UndocumentedGoRouteFails(t *testing.T) {
	docPath := fixtureControllerDoc(t)
	srcDir := realControllerSrcDir(t)
	tmpSrc := t.TempDir()
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			b, err := os.ReadFile(filepath.Join(srcDir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(tmpSrc, e.Name()), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	extraGo := `package controller
func extraRoutes() {
	addRoute("DELETE", "/api/admin/secret-undocumented", nil)
}
`
	if err := os.WriteFile(filepath.Join(tmpSrc, "extra_route.go"), []byte(extraGo), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"controller-doc", "--doc", docPath, "--src-dir", tmpSrc}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("route Go non documentée devait retourner code 1, obtenu %d", code)
	}
	if !strings.Contains(errBuf.String(), "DELETE /api/admin/secret-undocumented") {
		t.Fatalf("diff attendu mentionnant DELETE /api/admin/secret-undocumented, obtenu:\n%s", errBuf.String())
	}
}

func TestControllerDoc_MissingStateInDocFails(t *testing.T) {
	docPath := fixtureControllerDoc(t)
	srcDir := realControllerSrcDir(t)
	orig, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	modified := strings.Replace(string(orig), `    state "awaiting-security" as awaiting_security`+"\n", "", 1)
	tmpDoc := filepath.Join(t.TempDir(), "controller.md")
	if err := os.WriteFile(tmpDoc, []byte(modified), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	code := Run([]string{"controller-doc", "--doc", tmpDoc, "--src-dir", srcDir}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("état manquant devait retourner code 1, obtenu %d", code)
	}
	if !strings.Contains(errBuf.String(), "awaiting-security") {
		t.Fatalf("diff attendu mentionnant awaiting-security, obtenu:\n%s", errBuf.String())
	}
}

// --- mca-check : modes, options anglaises et suppression yaml-relay ---

func TestCheckAll_ModesAndEnglishCLIOnly(t *testing.T) {
	t.Setenv(LockEnvVar, filepath.Join(t.TempDir(), "check.lock"))
	units := []CheckUnit{
		{Name: "alpha", Title: "Contrôle Alpha", Run: func(string) (string, error) { return "ok alpha", nil }},
		{Name: "beta", Title: "Contrôle Beta", Run: func(string) (string, error) { return "ok beta", nil }},
	}

	var out, errBuf bytes.Buffer
	code := RunCheckAll(CheckAllOptions{Root: t.TempDir(), CustomUnits: units}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "TOUS LES CONTRÔLES SONT VERTS") {
		t.Fatalf("mode complet vert: code=%d out=%q", code, out.String())
	}

	out.Reset()
	code = RunCheckAll(CheckAllOptions{Root: t.TempDir(), Sequential: true, CustomUnits: units}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "TOUS LES CONTRÔLES SONT VERTS") {
		t.Fatalf("mode séquentiel vert: code=%d out=%q", code, out.String())
	}

	out.Reset()
	code = RunCheckAll(CheckAllOptions{Root: t.TempDir(), Targeted: true, TargetNames: []string{"alpha"}, CustomUnits: units}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "CONTRÔLE CIBLÉ VERT") || strings.Contains(out.String(), "Contrôle Beta") {
		t.Fatalf("mode ciblé vert: code=%d out=%q", code, out.String())
	}

	failing := append(units, CheckUnit{Name: "gamma", Title: "Contrôle Gamma", Run: func(string) (string, error) { return "boom", errors.New("exit 1") }})
	out.Reset()
	code = RunCheckAll(CheckAllOptions{Root: t.TempDir(), CustomUnits: failing}, &out, &errBuf)
	if code != 1 || !strings.Contains(out.String(), "EN ÉCHEC") {
		t.Fatalf("mode complet en échec: code=%d out=%q", code, out.String())
	}

	out.Reset()
	code = RunCheckAll(CheckAllOptions{Root: t.TempDir(), Targeted: true, TargetNames: []string{"gamma"}, CustomUnits: failing}, &out, &errBuf)
	if code != 1 || !strings.Contains(out.String(), "CONTRÔLE CIBLÉ EN ÉCHEC") {
		t.Fatalf("mode ciblé en échec: code=%d out=%q", code, out.String())
	}

	// Aide : options anglaises uniquement, sans yaml-relay
	out.Reset()
	errBuf.Reset()
	if code := Run([]string{"--help"}, &out, &errBuf); code != 0 {
		t.Fatalf("--help devait donner code 0, obtenu %d", code)
	}
	help := out.String()
	for _, want := range []string{"mca-check", "--all", "--only", "--root", "--sequential", "--processes", "--no-auto-container", "controller-doc"} {
		if !strings.Contains(help, want) {
			t.Fatalf("--help doit mentionner %q :\n%s", want, help)
		}
	}
	for _, forbidden := range []string{"yaml-relay", "--racine", "--cible", "--sequentiel", "--processus", string([]byte{97, 105, 114, 109, 99, 115})} {
		if strings.Contains(help, forbidden) {
			t.Fatalf("--help ne doit plus mentionner %q :\n%s", forbidden, help)
		}
	}

	// Options françaises, yaml-relay et options inconnues refusées -> code 2
	for _, badArgs := range [][]string{
		{"--option-inexistante"},
		{"yaml-relay"},
		{"--yaml-relay"},
		{"--racine", t.TempDir()},
		{"--cible", "go-vet"},
		{"--sequentiel"},
		{"--processus", "2"},
		{"--processes", "0"},
	} {
		out.Reset()
		errBuf.Reset()
		if code := Run(badArgs, &out, &errBuf); code != 2 {
			t.Fatalf("args %v devaient donner code 2, obtenu %d (stderr=%q)", badArgs, code, errBuf.String())
		}
	}
}

func TestCheckAll_BuiltinUnitsAndAllGoPackagesActive(t *testing.T) {
	// Sur un dépôt sans docs/architecture/controller.md : 4 unités (controller-doc omis)
	tmpUnits := buildBuiltinUnits(context.Background(), t.TempDir(), nil)
	if len(tmpUnits) != 4 {
		t.Fatalf("attendu 4 unités sans controller.md, obtenu %d", len(tmpUnits))
	}

	// Sur un dépôt complet : 5 unités dont controller-doc
	fixtureRoot := fixtureControllerRepo(t)
	realUnits := buildBuiltinUnits(context.Background(), fixtureRoot, nil)
	if len(realUnits) != 5 {
		t.Fatalf("attendu 5 unités sur le dépôt complet, obtenu %d", len(realUnits))
	}
	wantNames := []string{"go-vet", "go-test", "golangci-lint", "check-project-rules", "controller-doc"}
	for i, want := range wantNames {
		if realUnits[i].Name != want {
			t.Fatalf("unité[%d] = %q, attendu %q", i, realUnits[i].Name, want)
		}
	}

	// 100 % des paquets Go sont listés (aucun paquet gelé exclu)
	root, err := RepoRoot("")
	if err != nil {
		t.Fatal(err)
	}
	env, cleanup := isolatedGoEnv(root)
	defer cleanup()
	pkgs, err := allGoPackages(context.Background(), filepath.Join(root, "code"), env)
	if err != nil {
		t.Fatalf("allGoPackages: %v", err)
	}
	for _, expected := range []string{
		"github.com/brainztorm/mca/code/internal/check",
		"github.com/brainztorm/mca/code/internal/controller",
		"github.com/brainztorm/mca/code/cmd/mca-check",
	} {
		if !slices.Contains(pkgs, expected) {
			t.Fatalf("paquet attendu %q absent de allGoPackages", expected)
		}
	}
}

func TestCheckAll_OnlyFlagAndControllerDocFlagAndStateIsolation(t *testing.T) {
	t.Setenv(LockEnvVar, filepath.Join(t.TempDir(), "check.lock"))
	fixtureRoot := fixtureControllerRepo(t)

	// --controller-doc fonctionne comme alias de la sous-commande controller-doc
	var out, errBuf bytes.Buffer
	code := Run([]string{
		"--controller-doc",
		"--doc", filepath.Join(fixtureRoot, "docs", "architecture", "controller.md"),
		"--src-dir", filepath.Join(fixtureRoot, "code", "internal", "controller"),
	}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "controller-doc OK") {
		t.Fatalf("--controller-doc a échoué : code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// --root + --only controller-doc + --processes 1 sur la fixture autonome
	out.Reset()
	errBuf.Reset()
	code = Run([]string{"--root", fixtureRoot, "--only", "controller-doc", "--processes", "1", "--sequential", "--no-auto-container"}, &out, &errBuf)
	if code != 0 || !strings.Contains(out.String(), "CONTRÔLE CIBLÉ VERT : 1 tests sur 5") {
		t.Fatalf("--only controller-doc : code=%d out=%q err=%q", code, out.String(), errBuf.String())
	}

	// Isolation MCA_STATE_FILE : injecté quand absent, conservé quand présent
	t.Setenv("MCA_STATE_FILE", "")
	env, cleanup := isolatedGoEnv(fixtureRoot)
	defer cleanup()
	var gotState string
	for _, kv := range env {
		if strings.HasPrefix(kv, "MCA_STATE_FILE=") {
			gotState = strings.TrimPrefix(kv, "MCA_STATE_FILE=")
		}
	}
	if gotState == "" || strings.Contains(gotState, ".local/state/mca-state.json") {
		t.Fatalf("MCA_STATE_FILE doit être isolé hors .local/state, obtenu %q", gotState)
	}

	customState := filepath.Join(t.TempDir(), "custom-state.json")
	t.Setenv("MCA_STATE_FILE", customState)
	env2, cleanup2 := isolatedGoEnv(fixtureRoot)
	defer cleanup2()
	var gotCustom string
	for _, kv := range env2 {
		if strings.HasPrefix(kv, "MCA_STATE_FILE=") {
			gotCustom = strings.TrimPrefix(kv, "MCA_STATE_FILE=")
		}
	}
	if gotCustom != customState {
		t.Fatalf("MCA_STATE_FILE explicite doit être préservé : attendu %q, obtenu %q", customState, gotCustom)
	}
}
