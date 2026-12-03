package core

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func mustProject(t *testing.T, raw string) *Project {
	t.Helper()
	p, err := ParseProjectJSON([]byte(raw))
	if err != nil {
		t.Fatalf("ParseProjectJSON error: %v\ninput: %s", err, raw)
	}
	return p
}

func mustDefaults(t *testing.T, raw string) *Defaults {
	t.Helper()
	var d Defaults
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatalf("unmarshal Defaults error: %v", err)
	}
	return &d
}

func mustPkgJSON(t *testing.T, raw string) *NPMPackageJSON {
	t.Helper()
	p, err := ParseNPMPackageJSON([]byte(raw))
	if err != nil {
		t.Fatalf("ParseNPMPackageJSON error: %v\ninput: %s", err, raw)
	}
	return p
}

func mustLockfile(t *testing.T, raw string) *NPMLockfile {
	t.Helper()
	l, err := ParseNPMLockfileJSON([]byte(raw))
	if err != nil {
		t.Fatalf("ParseNPMLockfileJSON error: %v\ninput: %s", err, raw)
	}
	return l
}

func intPtr(n int) *int       { return &n }
func strPtr(s string) *string { return &s }

const testProjectJSON = `{
  "name": "demo-app",
  "repo": "ci-admin/demo-app",
  "default_branch": "main",
  "profile": "node",
  "image": "forgejo.mca.local/ci-admin/demo-app",
  "dockerfile": "Dockerfile",
  "build": {"install": "npm ci --ignore-scripts", "test": "npm test"},
  "manifests": ["package.json"],
  "lockfiles": ["package-lock.json"],
  "runtime": {"port": 3000, "health_path": "/health", "readiness_timeout_seconds": 300},
  "gitops": {"base": "bases/demo-app", "production": "production/demo-app", "workload": "demo-app"},
  "security": {"osv": {"lockfile": "package-lock.json", "allowed_vulnerabilities": []}},
  "ui": {
    "fixed": {"config": "playwright.config.js", "tests_dir": "tests-ui"},
    "ai": {"journeys": [{"id": "home", "description": "Accueil"}]}
  },
  "paths": {
    "agent_modifiable": ["package.json", "package-lock.json", "index.js", "lib.js", "src/**"],
    "forbidden": ["test.js", "tests-ui/**", "playwright.config.js", "Dockerfile"],
    "renovate_modifiable": ["package.json", "package-lock.json"]
  }
}`

const testDefaultsJSON = `{"protected_files": [".woodpecker*", ".woodpecker/**", ".forgejo/**", ".mca/**"]}`

func TestPathMatchesAndCheckPaths(t *testing.T) {
	if !PathMatches("src/a/b.js", []string{"src/**"}) {
		t.Error("src/a/b.js should match src/**")
	}
	if !PathMatches("./index.js", []string{"index.js"}) {
		t.Error("./index.js should match index.js")
	}
	if PathMatches("sub/index.js", []string{"index.js"}) {
		t.Error("sub/index.js should not match index.js")
	}
	if !PathMatches(".woodpecker.yaml", []string{".woodpecker*"}) {
		t.Error(".woodpecker.yaml should match .woodpecker*")
	}
	if !PathMatches(".woodpecker/ci.yaml", []string{".woodpecker/**"}) {
		t.Error(".woodpecker/ci.yaml should match .woodpecker/**")
	}
	if PathMatches("a/b/c.js", []string{"*.js"}) {
		t.Error("a/b/c.js should not match *.js")
	}
	if !PathMatches("a/b/c.js", []string{"**/*.js"}) || !PathMatches("c.js", []string{"**/*.js"}) {
		t.Error("**/*.js should match both root and nested files")
	}

	proj := mustProject(t, testProjectJSON)
	defs := mustDefaults(t, testDefaultsJSON)

	// Renovate + agent_files (C-002)
	changed := []string{"package.json", "package-lock.json", "lib.js"}
	if v := CheckPaths(changed, proj, defs, PolicyActorRenovate, nil); len(v) != 1 || !strings.Contains(v[0], "hors des chemins modifiables pour 'renovate'") {
		t.Errorf("renovate without agent_files = %v", v)
	}
	if v := CheckPaths(changed, proj, defs, PolicyActorRenovate, []string{"lib.js"}); len(v) != 0 {
		t.Errorf("renovate with agent_files = %v, want []", v)
	}
	if v := CheckPaths(append(changed, "test.js"), proj, defs, PolicyActorRenovate, []string{"lib.js", "test.js"}); len(v) != 1 || !strings.Contains(v[0], "chemin interdit") {
		t.Errorf("renovate+agent cannot touch test.js: %v", v)
	}
	if v := CheckPaths(append(changed, "Dockerfile"), proj, defs, PolicyActorRenovate, []string{"lib.js", "Dockerfile"}); len(v) != 1 || !strings.Contains(v[0], "chemin interdit") {
		t.Errorf("renovate+agent cannot touch Dockerfile: %v", v)
	}
	if v := CheckPaths(append(changed, "autre.js"), proj, defs, PolicyActorRenovate, []string{"lib.js"}); len(v) != 1 {
		t.Errorf("unlisted file stays renovate: %v", v)
	}
	if v := CheckPaths([]string{"test.js", ".woodpecker/ci.yaml", "index.js"}, proj, defs, PolicyActorAgent, nil); len(v) != 2 {
		t.Errorf("agent violations = %v, want 2", v)
	}
	if v := CheckPaths([]string{"test.js"}, proj, defs, PolicyActorHuman, nil); len(v) != 0 {
		t.Errorf("human can edit tests: %v", v)
	}
	if v := CheckPaths([]string{".woodpecker.yaml"}, proj, defs, PolicyActorHuman, nil); len(v) != 1 || !strings.Contains(v[0], "chemin de pipeline/politique protégé") {
		t.Errorf("human cannot edit CI: %v", v)
	}
}

func TestPolicyForAndUIHelpers(t *testing.T) {
	empty := mustProject(t, `{}`)
	wantStrict := EffectivePolicy{Mode: PolicyModeStrict, ToleratedSteps: []TolerableStep{}, OSV: OSVModeAbsolute}
	for _, actor := range []PolicyActor{PolicyActorRenovate, PolicyActorAgent, PolicyActorHuman} {
		got := PolicyFor(empty, actor)
		if !reflect.DeepEqual(got, wantStrict) {
			t.Errorf("PolicyFor(empty, %s) = %#v, want %#v", actor, got, wantStrict)
		}
	}
	sf := mustProject(t, `{"policy": {"mode": "security-first"}}`)
	gotR := PolicyFor(sf, PolicyActorRenovate)
	wantSF := EffectivePolicy{
		Mode:           PolicyModeSecurityFirst,
		ToleratedSteps: []TolerableStep{TolerableStepPlaywrightFixed, TolerableStepUIAgentRequest},
		OSV:            OSVModeProgressive,
	}
	if !reflect.DeepEqual(gotR, wantSF) {
		t.Errorf("PolicyFor(sf, renovate) = %#v, want %#v", gotR, wantSF)
	}
	if got := PolicyFor(sf, PolicyActorHuman); got.Mode != PolicyModeStrict {
		t.Errorf("PolicyFor(sf, human).Mode = %v, want strict", got.Mode)
	}
	bad := mustProject(t, `{"policy": {"mode": "security-first", "security_first": {"tolerated_steps": ["regression"]}}}`)
	if got := PolicyFor(bad, PolicyActorRenovate); got.Mode != PolicyModeStrict {
		t.Errorf("invalid policy must fall back to strict, got %v", got.Mode)
	}

	proj := mustProject(t, testProjectJSON)
	if !UIAIEnabled(proj) {
		t.Error("UIAIEnabled should be true")
	}
	rep := RepairUISettings(proj)
	if rep == nil || rep.Replay != "" {
		t.Fatalf("RepairUISettings default = %#v", rep)
	}
	if rep.Config != "playwright.config.js" {
		t.Errorf("RepairUISettings.Config = %v", rep.Config)
	}
	projReplay := mustProject(t, testProjectJSON)
	projReplay.UI.Fixed.LocalReplay = LocalReplayUISteps
	if r := RepairUISettings(projReplay); r == nil || r.Replay != LocalReplayUISteps {
		t.Errorf("RepairUISettings.Replay = %#v, want ui-steps", r)
	}
}

func TestRequireLocalImagesAndCoverage(t *testing.T) {
	t.Setenv("MCA_IMAGE_CI_TOOLS", "docker.io/local/ci:src-1")
	t.Setenv("MCA_IMAGE_REPAIR_NODE", "docker.io/local/rep:src-2")
	t.Setenv("MCA_IMAGE_SONAR_SCANNER", "docker.io/local/sonar:src-3")
	t.Setenv("MCA_IMAGE_UI_RUNNER", "")

	// Sans bloc ui : ui_runner non exigé
	if err := RequireLocalImages([]*Project{mustProject(t, `{"name": "x"}`)}); err != nil {
		t.Errorf("unexpected error without ui block: %v", err)
	}
	// Avec bloc ui : ui_runner exigé
	if err := RequireLocalImages([]*Project{mustProject(t, `{"name": "x", "ui": {"fixed": {"config": "p.js"}}}`)}); err == nil || !strings.Contains(err.Error(), "MCA_IMAGE_UI_RUNNER") {
		t.Errorf("expected MissingImageSetting for MCA_IMAGE_UI_RUNNER, got %v", err)
	}
	t.Setenv("MCA_IMAGE_UI_RUNNER", "docker.io/local/ui:src-4")
	if err := RequireLocalImages([]*Project{mustProject(t, `{"name": "x", "ui": {"fixed": {"config": "p.js"}}}`)}); err != nil {
		t.Errorf("unexpected error when all images set: %v", err)
	}

	if got := CoverageCommand(mustProject(t, `{"profile": "node", "build": {}}`)); !strings.Contains(got, "--experimental-test-coverage") {
		t.Errorf("CoverageCommand(node) = %q", got)
	}
	if got := CoverageCommand(mustProject(t, `{"build": {"coverage": "npm run cov"}}`)); got != "npm run cov" {
		t.Errorf("CoverageCommand(custom) = %q", got)
	}
	if got := CoverageCommand(mustProject(t, `{"profile": "python", "build": {}}`)); got != "" {
		t.Errorf("CoverageCommand(python) = %q", got)
	}
	if got := CoverageShell(mustProject(t, `{"profile": "node", "build": {}}`), ""); !strings.Contains(got, ".mca/coverage.log") {
		t.Errorf("CoverageShell = %q", got)
	}
	if steps := UISteps(mustProject(t, testProjectJSON), ""); len(steps) != 2 {
		t.Errorf("UISteps len = %d, want 2", len(steps))
	}
	_ = os.Getenv("MCA_IMAGE_CI_TOOLS")
}

func TestDiffSignatureFilesSecretsNeutralized(t *testing.T) {
	diffA := "diff --git a/lib.js b/lib.js\nindex 0ac5f61..86453e3 100644\n--- a/lib.js\n+++ b/lib.js\n@@ -1,7 +1,7 @@\n 'use strict';\n-const marked = require('marked');\n+const { marked } = require('marked');\n const X = 1;\n"
	diffB := "diff --git a/lib.js b/lib.js\nindex 1111111..2222222 100644\n--- a/lib.js\n+++ b/lib.js\n@@ -3,9 +3,9 @@\n // autre contexte après rebase\n-const marked = require('marked');\n+const { marked } = require('marked');\n const Y = 2;\n"
	diffC := "diff --git a/lib.js b/lib.js\n--- a/lib.js\n+++ b/lib.js\n@@ -1,7 +1,7 @@\n-const marked = require('marked');\n+const marked = require('marked').marked;\n"

	// Empreinte exacte relevée sur Python core.DiffSignature
	wantA := "afd02230bff90481fed7f25a14278525c4bcf9cd36b45e73c130a550747558ac"
	if got := DiffSignature(diffA); got != wantA {
		t.Fatalf("DiffSignature(A) = %s, want %s", got, wantA)
	}
	if DiffSignature(diffA) != DiffSignature(diffB) {
		t.Error("DiffSignature should be context-independent")
	}
	if DiffSignature(diffA) == DiffSignature(diffC) {
		t.Error("different diff should yield different signature")
	}
	if DiffSignature(diffA) == DiffSignature(strings.ReplaceAll(diffA, "lib.js", "app.js")) {
		t.Error("different filename should yield different signature")
	}

	files := DiffFiles("diff --git a/index.js b/index.js\n--- a/index.js\n+++ b/index.js\n@@\n+x\ndiff --git a/lib.js b/lib.js\n")
	if !reflect.DeepEqual(files, []string{"index.js", "lib.js"}) {
		t.Errorf("DiffFiles = %v", files)
	}

	if hits := ScanSecrets("-----BEGIN OPENSSH PRIVATE KEY-----", nil); len(hits) != 1 {
		t.Errorf("ScanSecrets PEM = %v", hits)
	}
	if hits := ScanSecrets(`token = "abcdefghijklmnop1234"`, nil); !reflect.DeepEqual(hits, []string{"(?i)(api[_-]?key|secret|token|passw(or)?"}) {
		t.Errorf("ScanSecrets token = %v", hits)
	}
	if hits := ScanSecrets("eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abcdefghijk", nil); !reflect.DeepEqual(hits, []string{`\beyJ[A-Za-z0-9_-]{15,}\.[A-Za-z0-9_-]{1`}) {
		t.Errorf("ScanSecrets jwt = %v", hits)
	}
	if hits := ScanSecrets("x supersecretvalue y", []string{"supersecretvalue", "short"}); !reflect.DeepEqual(hits, []string{"valeur-secrete-connue"}) {
		t.Errorf("ScanSecrets known = %v", hits)
	}
	if hits := ScanSecrets("const a = 1;", nil); len(hits) != 0 {
		t.Errorf("ScanSecrets clean = %v", hits)
	}

	for _, bad := range []string{
		"+  it.skip('x', () => {})",
		"+  it.only('x', () => {})",
		"+describe.only('groupe', () => {",
		"+  test.todo('plus tard')",
		"+  xit('x', () => {})",
		"+npm test || true",
		"+process.exit(0)",
		"+jest --passWithNoTests",
		"+osv-scanner --ignore foo",
	} {
		if got := NeutralizedTests(bad); len(got) == 0 {
			t.Errorf("NeutralizedTests(%q) should detect neutralization", bad)
		}
	}
	for _, okLine := range []string{
		"+const a = 1;",
		"+  const seul = liste.only_one(3)",
		"-  it.only('retiré', () => {})",
	} {
		if got := NeutralizedTests(okLine); len(got) != 0 {
			t.Errorf("NeutralizedTests(%q) = %v, want empty", okLine, got)
		}
	}
}

func TestClassifyFilterAndHumanTexts(t *testing.T) {
	cases := []struct {
		step string
		rc   *int
		log  string
		want FailureClass
	}{
		{"regression", intPtr(1), "AssertionError", FailureClassCode},
		{"regression", intPtr(1), "getaddrinfo ENOTFOUND registry.npmjs.org", FailureClassInfra},
		{"security-gate", intPtr(1), "", FailureClassSecurity},
		{"security-gate", intPtr(3), "", FailureClassInfra},
		{"security-gate", nil, "", FailureClassInfra},
		{"quality-gate", intPtr(1), "", FailureClassQuality},
		{"quality-gate", intPtr(3), "", FailureClassInfra},
		{"candidate-policy", intPtr(1), "", FailureClassPolicy},
		{"playwright-fixed", intPtr(137), "", FailureClassInfra},
		{"playwright-fixed", intPtr(1), "Error: browserType.launch: Executable doesn't exist at /ms-playwright/x", FailureClassInfra},
		{"playwright-fixed", intPtr(1), "expect(locator).toHaveText() failed", FailureClassCode},
		{"build-image", intPtr(1), `error checking push permissions: checking push permission for "forgejo.mca.local/x"`, FailureClassInfra},
		{"build-image", intPtr(1), "error building image: RUN npm ci: exit 1", FailureClassCode},
		{"whatever", intPtr(1), "", FailureClassUnknown},
	}
	for _, tc := range cases {
		cls, _ := ClassifyFailure(tc.step, tc.rc, tc.log)
		if cls != tc.want {
			t.Errorf("ClassifyFailure(%q, %v, %q) = %q, want %q", tc.step, tc.rc, tc.log, cls, tc.want)
		}
	}

	// Parité exacte de FilterLogs avec Python (longueur 1017, préfixe, marqueur à l'indice 333)
	out := FilterLogs("\x1b[31mERR\x1b[0m token = \"abcdefghijklmnop1234\"\n"+strings.Repeat("x", 50000), 1000)
	if strings.Contains(out, "abcdefghijklmnop1234") {
		t.Error("secret should be masked")
	}
	if len([]rune(out)) != 1017 {
		t.Errorf("len(runes(FilterLogs)) = %d, want 1017 (exact Python parity)", len([]rune(out)))
	}
	if !strings.HasPrefix(out, "ERR [MASQUÉ]\nxxxxxxxxxxxxxxxxx") {
		t.Errorf("FilterLogs prefix = %q", out[:30])
	}
	if idx := strings.Index(out, "\n[...tronqué...]\n"); idx < 0 || len([]rune(out[:idx])) != 333 {
		t.Errorf("truncation marker rune index = %d, want 333", idx)
	}

	logs := "ok 1 - a\nnot ok 2 - renderMarkdown\n  TypeError: marked is not a function\nℹ fail 3\nℹ pass 3"
	ex := FailureExcerpt(logs, 0, 0)
	wantEx := []string{"not ok 2 - renderMarkdown", "TypeError: marked is not a function", "ℹ fail 3"}
	if !reflect.DeepEqual(ex, wantEx) {
		t.Fatalf("FailureExcerpt = %#v, want %#v", ex, wantEx)
	}
	wantRepair := "**MCA : réparation par l'IA locale lancée** (tentative 1/3).\n\n" +
		"Ce qui a échoué : l'étape « tests unitaires » (`regression`) — échec classé **code** (un problème du code, pas une panne technique).\n\n" +
		"Extrait du journal :\n\n" +
		"    not ok 2 - renderMarkdown\n" +
		"    TypeError: marked is not a function\n" +
		"    ℹ fail 3\n\n" +
		"Ce qui va se passer : un agent isolé demande au modèle d'IA local une correction **limitée aux fichiers autorisés** par le contrat du projet (jamais les tests, jamais les dépendances), la vérifie en relançant les tests, puis la pousse sur cette branche dans un commit « fix(mca): correction automatique ». La chaîne rejouera alors tous les contrôles.\n\n" +
		"L'étiquette `stop-updating` est posée pour que Renovate n'écrase pas la correction en repoussant sa branche.\n\n" +
		"Si la correction échoue 3 fois, la PR sera confiée à un humain (étiquette `mca-escalated`)."
	if got := RepairStartedComment("regression", FailureClassCode, 1, 3, ex, true); got != wantRepair {
		t.Errorf("RepairStartedComment mismatch:\ngot:\n%s\nwant:\n%s", got, wantRepair)
	}

	wantCommit := "fix(mca): correction automatique (tentative 1/3)\n\n" +
		"Pourquoi : dans la PR #2, l'étape « tests unitaires » (`regression`) a échoué. Extrait du journal :\n\n" +
		"    TypeError: x\n\n" +
		"Ce que fait ce commit : correction proposée par l'IA locale (Qwen), vérifiée par ses\n" +
		"tests avant publication, limitée aux fichiers autorisés par le contrat du projet. Fichiers modifiés :\n\n" +
		"    - lib.js\n\n" +
		"Ni les tests, ni les dépendances n'ont été modifiés (contrôlé par MCA avant publication).\n\n" +
		"MCA-Task: ci-admin/demo-break#2\n" +
		"MCA-Failed-Step: regression\n" +
		"MCA-Base-SHA: " + strings.Repeat("a", 40) + "\n"
	if got := FixCommitMessage(1, 3, "ci-admin/demo-break", 2, "regression", strings.Repeat("a", 40), []string{"lib.js"}, []string{"TypeError: x"}, "Qwen"); got != wantCommit {
		t.Errorf("FixCommitMessage mismatch:\ngot:\n%q\nwant:\n%q", got, wantCommit)
	}

	wantPub := "**MCA : correction de l'IA publiée** (tentative 2/3), commit `bbbbbbbbbbbb`.\n\n" +
		"Fichiers modifiés : `lib.js`, `app.js`.\n\n" +
		"Ni les tests ni les dépendances n'ont été touchés. Le pipeline suivant rejoue tous les contrôles ; si tout passe, la PR sera fusionnée et mise en production automatiquement."
	if got := FixPublishedComment(2, 3, strings.Repeat("b", 40), []string{"lib.js", "app.js"}); got != wantPub {
		t.Errorf("FixPublishedComment mismatch:\ngot:\n%q\nwant:\n%q", got, wantPub)
	}
}

func makeOSVReport(vulns ...[]string) *OSVReport {
	// Chaque élément : [id, package, version, alias...]
	type pk struct{ name, ver string }
	var order []pk
	byPkg := map[pk][]OSVVulnerability{}
	for _, v := range vulns {
		k := pk{v[1], v[2]}
		if _, ok := byPkg[k]; !ok {
			order = append(order, k)
		}
		var aliases []string
		if len(v) > 3 {
			aliases = append(aliases, v[3:]...)
		}
		byPkg[k] = append(byPkg[k], OSVVulnerability{ID: v[0], Aliases: aliases})
	}
	var pkgs []OSVPackageEntry
	for _, k := range order {
		pkgs = append(pkgs, OSVPackageEntry{
			Package:         &OSVPackageInfo{Name: k.name, Version: k.ver},
			Vulnerabilities: byPkg[k],
		})
	}
	return &OSVReport{
		Results:    []OSVResult{{Packages: pkgs}},
		HasResults: true,
	}
}

func TestOSVAbsoluteExceptedProgressiveAndDetail(t *testing.T) {
	rep := makeOSVReport([]string{"GHSA-aaaa", "lodash", "4.17.15", "CVE-2020-1"})
	v, d := EvaluateOSV(1, rep, nil, "2026-11-23")
	if v != OSVVerdictFail {
		t.Fatalf("EvaluateOSV = %s, want fail", v)
	}
	if _, has := d.Vulnerabilities["GHSA-aaaa"]; !has {
		t.Fatalf("missing GHSA-aaaa in %#v", d)
	}
	if v, _ := EvaluateOSV(0, &OSVReport{Results: []OSVResult{}, HasResults: true}, nil, "2026-11-23"); v != OSVVerdictPass {
		t.Errorf("clean OSV = %s, want pass", v)
	}
	if v, _ := EvaluateOSV(127, nil, nil, "2026-11-23"); v != OSVVerdictUnknown {
		t.Errorf("rc 127 = %s, want unknown", v)
	}
	if v, _ := EvaluateOSV(0, nil, nil, "2026-11-23"); v != OSVVerdictUnknown {
		t.Errorf("nil json = %s, want unknown", v)
	}
	if v, _ := EvaluateOSV(1, &OSVReport{Results: []OSVResult{}, HasResults: true}, nil, "2026-11-23"); v != OSVVerdictUnknown {
		t.Errorf("rc 1 empty results = %s, want unknown", v)
	}
	if v, _ := EvaluateOSV(1, rep, []AllowedVulnerability{{ID: "CVE-2020-1"}}, "2026-11-23"); v != OSVVerdictPass {
		t.Errorf("excepted by alias = %s, want pass", v)
	}
	expired := []AllowedVulnerability{{ID: "GHSA-aaaa", Expires: strPtr("2000-01-01")}}
	if v, _ := EvaluateOSV(1, rep, expired, "2026-11-23"); v != OSVVerdictFail {
		t.Errorf("expired exception = %s, want fail", v)
	}

	// OSVExcepted
	rep2 := makeOSVReport([]string{"GHSA-a", "minimist", "1.2.0", "CVE-1"}, []string{"GHSA-b", "lodash", "4.17.15"})
	allowed := []AllowedVulnerability{{ID: "CVE-1", Reason: "risque accepté", Expires: strPtr("2099-01-01")}, {ID: "GHSA-absent"}}
	exc := OSVExcepted(rep2, allowed, "2026-11-23")
	if len(exc) != 1 || exc[0].ID != "GHSA-a" || exc[0].Reason != "risque accepté" {
		t.Fatalf("OSVExcepted = %#v", exc)
	}
	if got := OSVExcepted(rep2, []AllowedVulnerability{{ID: "GHSA-a", Expires: strPtr("2000-01-01")}}, "2026-11-23"); len(got) != 0 {
		t.Errorf("expired excepted = %#v, want []", got)
	}

	// OSVFixedVersions & affected field in OSVFindings
	var vulnAffected OSVVulnerability
	if err := json.Unmarshal([]byte(`{"id": "GHSA-x", "aliases": ["CVE-1"], "affected": [
		{"package": {"name": "lodash", "ecosystem": "npm"}, "ranges": [{"events": [{"introduced": "0"}, {"fixed": "4.17.21"}]}]},
		{"package": {"name": "lodash", "ecosystem": "PyPI"}, "ranges": [{"events": [{"fixed": "9.9.9"}]}]},
		{"package": {"name": "autre", "ecosystem": "npm"}, "ranges": [{"events": [{"fixed": "1.0.0"}]}]}
	]}`), &vulnAffected); err != nil {
		t.Fatalf("unmarshal vulnAffected: %v", err)
	}
	if got := OSVFixedVersions(&vulnAffected, "lodash"); !reflect.DeepEqual(got, []string{"4.17.21"}) {
		t.Errorf("OSVFixedVersions = %v", got)
	}
	fullRep := &OSVReport{
		HasResults: true,
		Results: []OSVResult{{
			Packages: []OSVPackageEntry{{
				Package:         &OSVPackageInfo{Name: "lodash", Version: "4.17.15"},
				Vulnerabilities: []OSVVulnerability{vulnAffected},
			}},
		}},
	}
	ff := OSVFindings(fullRep, nil, "2026-11-23")
	if len(ff) != 1 || ff[0].Fixed == nil {
		t.Fatalf("OSVFindings with affected = %#v", ff)
	}

	// EvaluateOSVProgressive
	a := []string{"GHSA-a", "lodash", "4.17.15"}
	b := []string{"GHSA-b", "express", "4.17.1"}
	baselineAB := OSVFindings(makeOSVReport(a, b), nil, "2026-11-23")

	// Fix A, B remains -> degraded
	v, d = EvaluateOSVProgressive(1, makeOSVReport(b), nil, baselineAB, "2026-11-23")
	if v != OSVVerdictDegraded || d.Removed == nil || len(*d.Removed) != 1 || d.Remaining == nil || len(*d.Remaining) != 1 || d.Added == nil || len(*d.Added) != 0 {
		t.Errorf("progressive degraded = %s %#v", v, d)
	}
	// Clean report -> pass with removed = baseline
	v, d = EvaluateOSVProgressive(0, makeOSVReport(), nil, baselineAB, "2026-11-23")
	if v != OSVVerdictPass || d.Removed == nil || len(*d.Removed) != 2 {
		t.Errorf("progressive pass = %s %#v", v, d)
	}
	// Added vuln -> fail
	v, d = EvaluateOSVProgressive(1, makeOSVReport(b, []string{"GHSA-c", "debug", "2.0.0"}), nil, baselineAB, "2026-11-23")
	if v != OSVVerdictFail || d.Added == nil || len(*d.Added) != 1 {
		t.Errorf("progressive added = %s %#v", v, d)
	}
	// Nothing removed -> fail with note
	v, d = EvaluateOSVProgressive(1, makeOSVReport(a, b), nil, baselineAB, "2026-11-23")
	if v != OSVVerdictFail || !strings.Contains(d.Note, "aucune faille retirée") {
		t.Errorf("progressive nothing removed = %s %#v", v, d)
	}
	// Unknown baseline (nil) -> absolute fail
	v, d = EvaluateOSVProgressive(1, makeOSVReport(b), nil, nil, "2026-11-23")
	if v != OSVVerdictFail || d.Mode != OSVModeAbsolute {
		t.Errorf("progressive nil baseline = %s %#v", v, d)
	}
	// Alias matching
	baseAlias := OSVFindings(makeOSVReport([]string{"GHSA-a", "lodash", "4.17.15", "CVE-2020-1"}, b), nil, "2026-11-23")
	v, d = EvaluateOSVProgressive(1, makeOSVReport([]string{"CVE-2020-1", "lodash", "4.17.15"}), nil, baseAlias, "2026-11-23")
	if v != OSVVerdictDegraded || d.Added == nil || len(*d.Added) != 0 {
		t.Errorf("progressive alias match = %s %#v", v, d)
	}
	// OSVRemoved
	if rem := OSVRemoved(makeOSVReport(b), nil, baselineAB, "2026-11-23"); len(rem) != 1 || rem[0].ID != "GHSA-a" {
		t.Errorf("OSVRemoved = %#v", rem)
	}

	// SecurityFailureDetail exact parity
	wantAddedDetail := "Failles en cause :\n- `GHSA-c` (ajoutée : debug@2.0.0)\n\nQue faire : choisir une version saine de la dépendance (branche, `npm install <paquet>@<version corrigée>`, nouveau commit), ou, si le risque est accepté, demander à l'administrateur de déclarer l'identifiant dans `allowed_vulnerabilities` du projet (`docs/manuals/administrator/vulnerability-exceptions.md`) ; puis retirer l'étiquette `mca-escalated` et relancer le pipeline."
	addedList := []OSVFinding{{ID: "GHSA-c", Package: "debug", Version: "2.0.0"}}
	gotAddedDetail := SecurityFailureDetail(&OSVEvalDetail{Added: &addedList})
	if gotAddedDetail != wantAddedDetail {
		t.Errorf("SecurityFailureDetail(added) mismatch:\ngot:  %q\nwant: %q", gotAddedDetail, wantAddedDetail)
	}
	wantVulnDetail := "Failles en cause :\n- `GHSA-a` (a@1.0.0, lodash@4.17.15)\n\nQue faire : choisir une version saine de la dépendance (branche, `npm install <paquet>@<version corrigée>`, nouveau commit), ou, si le risque est accepté, demander à l'administrateur de déclarer l'identifiant dans `allowed_vulnerabilities` du projet (`docs/manuals/administrator/vulnerability-exceptions.md`) ; puis retirer l'étiquette `mca-escalated` et relancer le pipeline."
	gotVulnDetail := SecurityFailureDetail(&OSVEvalDetail{Vulnerabilities: map[string][]string{"GHSA-a": {"lodash@4.17.15", "lodash@4.17.15", "a@1.0.0"}}})
	if gotVulnDetail != wantVulnDetail {
		t.Errorf("SecurityFailureDetail(vulns) mismatch:\ngot:  %q\nwant: %q", gotVulnDetail, wantVulnDetail)
	}
	if SecurityFailureDetail(&OSVEvalDetail{}) != "" {
		t.Error("SecurityFailureDetail(empty) should be empty")
	}
}

func TestNpmDowngradesAddedScriptsAndLockfile(t *testing.T) {
	// Prereleases & downgrades
	b := mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3"}}`)
	if p := DetectDowngrades(b, mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3-alpha.1"}}`), nil, nil); len(p) != 1 {
		t.Errorf("1.2.3 -> 1.2.3-alpha.1 should be downgrade: %v", p)
	}
	if p := DetectDowngrades(mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3-alpha.1"}}`), b, nil, nil); len(p) != 0 {
		t.Errorf("1.2.3-alpha.1 -> 1.2.3 should not be downgrade: %v", p)
	}
	if p := DetectDowngrades(mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3-alpha.1"}}`), mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3-alpha.2"}}`), nil, nil); len(p) != 0 {
		t.Errorf("alpha.1 -> alpha.2 should not be downgrade: %v", p)
	}
	if p := DetectDowngrades(mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3-beta"}}`), mustPkgJSON(t, `{"dependencies": {"lib": "1.2.3-alpha.9"}}`), nil, nil); len(p) != 1 {
		t.Errorf("beta -> alpha.9 should be downgrade: %v", p)
	}
	if p := DetectDowngrades(b, mustPkgJSON(t, `{"dependencies": {"lib": "1.2.4-rc.1"}}`), nil, nil); len(p) != 0 {
		t.Errorf("1.2.3 -> 1.2.4-rc.1 should not be downgrade: %v", p)
	}

	// Multiple lockfiles + dedup
	pkg := mustPkgJSON(t, `{"dependencies": {"express": "4.19.2"}}`)
	okLock := mustLockfile(t, `{"packages": {"node_modules/express": {"version": "4.19.2"}}}`)
	badLock := mustLockfile(t, `{"packages": {"node_modules/express": {"version": "4.18.0"}}}`)
	probs := DetectDowngradesAll(pkg, pkg, []LockPair{{okLock, badLock}, {okLock, badLock}})
	if len(probs) != 1 || !strings.Contains(probs[0], "4.18.0") {
		t.Errorf("DetectDowngradesAll = %v", probs)
	}

	// Added dependencies (package.json + lockfile)
	bl := mustLockfile(t, `{"packages": {"": {"dependencies": {"express": "4.22.3"}}, "node_modules/express": {"version": "4.22.3"}}}`)
	al := mustLockfile(t, `{"packages": {"": {"dependencies": {"express": "4.22.3"}, "devDependencies": {"@playwright/test": "1.51.0"}}, "node_modules/express": {"version": "4.22.3"}, "node_modules/@playwright/test": {"version": "1.51.0"}}}`)
	added := DetectAddedDependencies(pkg, pkg, bl, al)
	if len(added) != 2 {
		t.Errorf("DetectAddedDependencies = %v, want 2", added)
	}
	if got := DetectAddedDependenciesAll(pkg, pkg, []LockPair{{bl, bl}, {bl, al}}); len(got) != 2 {
		t.Errorf("DetectAddedDependenciesAll = %v", got)
	}
	if !ScriptsChanged(mustPkgJSON(t, `{"scripts": {"test": "node test.js"}}`), mustPkgJSON(t, `{"scripts": {"test": "true"}}`)) {
		t.Error("ScriptsChanged should be true")
	}
	if ScriptsChanged(mustPkgJSON(t, `{"scripts": {"test": "a"}}`), mustPkgJSON(t, `{"scripts": {"test": "a"}}`)) {
		t.Error("ScriptsChanged should be false")
	}

	// LockfilePackages
	lock := mustLockfile(t, `{"packages": {
		"": {"name": "demo-app", "version": "1.0.0"},
		"node_modules/lodash": {"version": "4.17.21"},
		"node_modules/@scope/pkg": {"version": "2.0.0"},
		"node_modules/express/node_modules/debug": {"version": "2.6.9"},
		"node_modules/debug": {"version": "4.3.4"},
		"node_modules/dup": {"version": "1.0.0"},
		"node_modules/linked": {"link": true, "resolved": "../x"},
		"node_modules/noversion": {}
	}}`)
	wantPkgs := []LockPackage{
		{"@scope/pkg", "2.0.0"}, {"debug", "2.6.9"}, {"debug", "4.3.4"}, {"dup", "1.0.0"}, {"lodash", "4.17.21"},
	}
	if got := LockfilePackages(lock); !reflect.DeepEqual(got, wantPkgs) {
		t.Errorf("LockfilePackages = %v, want %v", got, wantPkgs)
	}
}

func TestSemverSatisfiesAndLockRefreshPlan(t *testing.T) {
	usual := []struct {
		ver, rng string
		want     bool
	}{
		{"6.16.1", "~6.16.0", true}, {"6.17.0", "~6.16.0", false}, {"1.20.9", "~1.20.5", true}, {"1.20.4", "~1.20.5", false},
		{"1.9.0", "^1.2.3", true}, {"2.0.0", "^1.2.3", false}, {"0.2.9", "^0.2.3", true}, {"0.3.0", "^0.2.3", false},
		{"0.0.3", "^0.0.3", true}, {"0.0.4", "^0.0.3", false}, {"0.0.9", "^0.0", true}, {"0.1.0", "^0.0", false},
		{"0.9.0", "^0.x", true}, {"1.0.0", "^0.x", false}, {"1.2.7", "~1.2", true}, {"1.3.0", "~1.2", false}, {"1.9.9", "~1", true},
		{"1.2.3", "1.2.3", true}, {"1.2.4", "=1.2.3", false}, {"1.4.0", "1.x", true}, {"2.0.0", "1", false}, {"5.0.0", "*", true},
		{"5.0.0", "", true}, {"2.1.0", ">=1.2 <2.2", true}, {"2.2.0", ">= 1.2 < 2.2", false}, {"1.3.0", ">1.2", true}, {"1.2.9", ">1.2", false},
		{"1.2.9", "<=1.2", true}, {"1.3.0", "<=1.2", false}, {"2.3.4", "1.2 - 2.3.4", true}, {"2.3.5", "1.2 - 2.3.4", false},
		{"2.3.9", "1.2.3 - 2.3", true}, {"2.0.1", "^1.0.0 || ^2.0.0", true}, {"3.0.0", "^1.0.0 || ^2.0.0", false},
	}
	for _, tc := range usual {
		got := SemverSatisfies(tc.ver, strPtr(tc.rng))
		if got == nil || *got != tc.want {
			t.Errorf("SemverSatisfies(%q, %q) = %v, want %v", tc.ver, tc.rng, got, tc.want)
		}
	}
	unknown := []struct {
		ver string
		rng *string
	}{
		{"1.2.3", strPtr("latest")}, {"1.2.3", strPtr("npm:autre@^1")}, {"1.2.3", strPtr("github:a/b")}, {"1.2.3", strPtr("file:../x")},
		{"1.2.3-beta.1", strPtr("^1.0.0")}, {"1.2.3", nil}, {"3.0.0", strPtr("^1.0.0 || latest")},
	}
	for _, tc := range unknown {
		if got := SemverSatisfies(tc.ver, tc.rng); got != nil {
			t.Errorf("SemverSatisfies(%q, %v) = %v, want nil", tc.ver, tc.rng, *got)
		}
	}

	lock := mustLockfile(t, `{"packages": {
		"": {"name": "demo-break", "dependencies": {"express": "4.22.3", "marked": "3.0.8"}},
		"node_modules/express": {"version": "4.22.3", "dependencies": {"qs": "~6.16.0", "body-parser": "~1.20.5", "debug": "2.6.9"}},
		"node_modules/body-parser": {"version": "1.20.8", "dependencies": {"qs": "~6.16.0"}},
		"node_modules/qs": {"version": "6.16.0"},
		"node_modules/marked": {"version": "3.0.8"},
		"node_modules/debug": {"version": "2.6.9"},
		"node_modules/send/node_modules/ms": {"version": "2.1.2"},
		"node_modules/send": {"version": "0.19.0", "dependencies": {"ms": "2.1.2"}}
	}}`)
	mkFinding := func(pkg, ver string, fixed ...string) OSVFinding {
		fx := append([]string{}, fixed...)
		return OSVFinding{
			ID:      "GHSA-" + pkg,
			IDs:     []string{"GHSA-" + pkg},
			Package: pkg,
			Version: ver,
			Fixed:   &fx,
		}
	}
	plan := LockRefreshPlan(lock, mustPkgJSON(t, `{"dependencies": {"express": "4.22.3", "marked": "3.0.8"}}`),
		[]OSVFinding{mkFinding("marked", "3.0.8", "4.0.10"), mkFinding("body-parser", "1.20.8", "1.20.9"), mkFinding("qs", "6.16.0", "6.16.1")})
	if len(plan.Direct) != 1 || len(plan.Reachable) != 2 || len(plan.Manual) != 0 {
		t.Fatalf("quick start plan = %#v", plan)
	}
	planManual := LockRefreshPlan(lock, &NPMPackageJSON{}, []OSVFinding{mkFinding("debug", "2.6.9", "4.3.1"), mkFinding("ms", "2.1.2", "2.1.3")})
	if len(planManual.Manual) != 2 || !strings.Contains(planManual.Manual[0].Why, "express 4.22.3 n'accepte que « 2.6.9 »") ||
		!strings.Contains(planManual.Manual[1].Why, "send 0.19.0 n'accepte que « 2.1.2 »") {
		t.Fatalf("manual plan = %#v", planManual)
	}
	planOverride := LockRefreshPlan(lock, mustPkgJSON(t, `{"overrides": {"express": {"qs@^6": "6.16.0"}}}`), []OSVFinding{mkFinding("qs", "6.16.0", "6.16.1")})
	if len(planOverride.Reachable) != 0 || len(planOverride.Manual) != 1 || !strings.Contains(planOverride.Manual[0].Why, "overrides") {
		t.Fatalf("override plan = %#v", planOverride)
	}
	// Copie imbriquée d'une dépendance directe = indirecte
	nestedLock := mustLockfile(t, `{"packages": {
		"": {"dependencies": {"qs": "^6.0.0", "a": "1.0.0"}},
		"node_modules/qs": {"version": "6.16.1"},
		"node_modules/a": {"version": "1.0.0", "dependencies": {"qs": "~6.10.0"}},
		"node_modules/a/node_modules/qs": {"version": "6.10.1"}
	}}`)
	planNested := LockRefreshPlan(nestedLock, &NPMPackageJSON{}, []OSVFinding{mkFinding("qs", "6.10.1", "6.10.3")})
	if len(planNested.Reachable) != 1 {
		t.Fatalf("nested direct dep plan = %#v", planNested)
	}
}

func TestIDsPreviewFilesAndApplyProductionDigest(t *testing.T) {
	if pr, ok := ParsePRNumber("refs/pull/12/head"); !ok || pr != 12 {
		t.Errorf("ParsePRNumber head = (%d, %v)", pr, ok)
	}
	if pr, ok := ParsePRNumber("refs/pull/7/merge"); !ok || pr != 7 {
		t.Errorf("ParsePRNumber merge = (%d, %v)", pr, ok)
	}
	if _, ok := ParsePRNumber("refs/heads/main"); ok {
		t.Error("ParsePRNumber main should fail")
	}
	if got := PreviewID("Demo_App", 12, 34); got != "demo-app-pr12-r34" {
		t.Errorf("PreviewID = %q", got)
	}
	if got := PreviewID("Very_Long_Project_Name_With_Underscores_1234567890", 99, 123); got != "very-long-project-name-with-underscores-1234567890" {
		t.Errorf("PreviewID long = %q", got)
	}
	if got := PreviewNamespace("demo-app-pr12-r34"); got != "preview-demo-app-pr12-r34" || len(got) > 63 {
		t.Errorf("PreviewNamespace = %q", got)
	}
	if got := ImageTag(strings.Repeat("a", 40), 7); got != strings.Repeat("a", 12)+"-7" {
		t.Errorf("ImageTag = %q", got)
	}
	if got := TaskKey("ci-admin/demo-app", 3); got != "ci-admin/demo-app#3" {
		t.Errorf("TaskKey = %q", got)
	}
	proj := mustProject(t, testProjectJSON)
	if got := SonarProjectKey(proj, 7); got != "demo-app-pr7" {
		t.Errorf("SonarProjectKey(pr=7) = %q", got)
	}
	if got := SonarProjectKey(proj, 0); got != "demo-app" {
		t.Errorf("SonarProjectKey(pr=0) = %q", got)
	}

	// Parité octet pour octet de RenderPreviewFiles avec Python
	digest := "sha256:" + strings.Repeat("a", 64)
	meta := PreviewMeta{
		Project:  "démo-app",
		Repo:     "ci-admin/demo-app",
		PR:       1,
		SHA:      strings.Repeat("c", 40),
		Pipeline: 2,
		Digest:   digest,
	}
	files := RenderPreviewFiles(proj, "demo-app-pr1-r2", digest, meta)
	wantMeta := "{\n" +
		"  \"digest\": \"" + digest + "\",\n" +
		"  \"pipeline\": 2,\n" +
		"  \"pr\": 1,\n" +
		"  \"project\": \"d\\u00e9mo-app\",\n" +
		"  \"repo\": \"ci-admin/demo-app\",\n" +
		"  \"sha\": \"" + strings.Repeat("c", 40) + "\"\n" +
		"}\n"
	if files["previews/demo-app-pr1-r2/mca.json"] != wantMeta {
		t.Errorf("mca.json:\ngot:  %q\nwant: %q", files["previews/demo-app-pr1-r2/mca.json"], wantMeta)
	}
	wantKust := "{\n  \"apiVersion\": \"kustomize.config.k8s.io/v1beta1\",\n  \"kind\": \"Kustomization\",\n  \"namespace\": \"preview-demo-app-pr1-r2\",\n  \"resources\": [\n    \"namespace.yaml\",\n    \"../../bases/demo-app\"\n  ],\n  \"images\": [\n    {\n      \"name\": \"forgejo.mca.local/ci-admin/demo-app\",\n      \"digest\": \"" + digest + "\"\n    }\n  ],\n  \"labels\": [\n    {\n      \"pairs\": {\n        \"mca.io/preview\": \"demo-app-pr1-r2\"\n      },\n      \"includeSelectors\": false\n    }\n  ]\n}\n"
	if files["previews/demo-app-pr1-r2/kustomization.yaml"] != wantKust {
		t.Errorf("kustomization.yaml:\ngot:\n%s\nwant:\n%s", files["previews/demo-app-pr1-r2/kustomization.yaml"], wantKust)
	}
	wantNS := "{\n  \"apiVersion\": \"v1\",\n  \"kind\": \"Namespace\",\n  \"metadata\": {\n    \"name\": \"preview-demo-app-pr1-r2\",\n    \"labels\": {\n      \"mca.io/role\": \"preview\",\n      \"mca.io/project\": \"demo-app\"\n    }\n  }\n}\n"
	if files["previews/demo-app-pr1-r2/namespace.yaml"] != wantNS {
		t.Errorf("namespace.yaml:\ngot:\n%s\nwant:\n%s", files["previews/demo-app-pr1-r2/namespace.yaml"], wantNS)
	}

	// ApplyProductionDigest + yamlcompat (C-009)
	enrichedYAML := `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: demo-app-prod
commonAnnotations:
  example.org/review: "préserver: oui"
images:
  - name: registry.invalid/demo-app
    digest: sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
replicas:
  - name: demo-app
    count: 0
`
	orig, err := ParseKustomizationYAML([]byte(enrichedYAML))
	if err != nil {
		t.Fatalf("ParseKustomizationYAML: %v", err)
	}
	origSnap := ToYAML(orig)
	newDig := "sha256:" + strings.Repeat("b", 64)
	updated := ApplyProductionDigest(orig, "registry.invalid/demo-app", newDig, 1)
	if ToYAML(orig) != origSnap {
		t.Error("ApplyProductionDigest mutated original")
	}
	if len(updated.Replicas) != 1 || updated.Replicas[0].Count != 1 {
		t.Errorf("updated replicas = %#v, want count=1", updated.Replicas)
	}
	rawAnn, ok := updated.ExtraRaw("commonAnnotations")
	if !ok {
		t.Fatalf("foreign field commonAnnotations lost")
	}
	var ann map[string]string
	if err := json.Unmarshal(rawAnn, &ann); err != nil || ann["example.org/review"] != "préserver: oui" {
		t.Errorf("foreign field corrupted: %s (%v)", string(rawAnn), err)
	}

	tok := NewToken(24)
	if len(tok) != 32 {
		t.Errorf("NewToken(24) len = %d, want 32", len(tok))
	}
	if !ConstEq("abc", "abc") || ConstEq("abc", "abd") {
		t.Error("ConstEq failed")
	}
}

func TestValidateContractBlocksAndLoadProjectsYAML(t *testing.T) {
	if probs, err := ValidateContractBlocks([]byte(testProjectJSON)); err != nil || len(probs) != 0 {
		t.Fatalf("valid testProjectJSON failed: %v %v", probs, err)
	}
	if probs, err := ValidateContractBlocks([]byte(`{"policy":{"mode":"nope","extra":1},"quality":{"sonar":{"enabled":"yes","sources":"a;b"}},"ui":{"fixed":{"config":"bad cfg","timeout_seconds":0,"local_replay":"bad"},"ai":{"enabled":true,"required":true}}}`)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	} else if len(probs) < 6 {
		t.Errorf("expected >= 6 contract problems, got %v", probs)
	}
	if _, err := ValidateContractBlocks([]byte(`{"ui":{"fixed":{"config":"playwright.config.js"}},"build":null}`)); err == nil || !strings.Contains(err.Error(), "AttributeError") {
		t.Errorf("expected AttributeError for build:null, got %v", err)
	}
	pf, err := LoadProjectsYAML([]byte("defaults:\n  protected_files:\n    - .woodpecker*\nprojects:\n  - name: demo-app\n    repo: ci-admin/demo-app\n    enabled: true\n"))
	if err != nil {
		t.Fatalf("LoadProjectsYAML: %v", err)
	}
	if len(pf.Defaults.ProtectedFiles) != 1 || len(pf.Projects) != 1 || pf.Projects[0].Name != "demo-app" || !pf.Projects[0].IsEnabled() {
		t.Fatalf("unexpected ProjectsFile: %#v", pf)
	}
}

func TestA3RegressionsPolicyModeReprDELAndUIFixed(t *testing.T) {
	// C-001 : policy.mode liste / objet formaté façon repr Python + échappement DEL 0x7f
	probsList, err := ValidateContractBlocks([]byte(`{"policy":{"mode":["a",1]}}`))
	if err != nil {
		t.Fatalf("ValidateContractBlocks list: %v", err)
	}
	wantList := "policy.mode: '['a', 1]' invalide (attendu : strict, security-first)"
	if len(probsList) != 1 || probsList[0] != wantList {
		t.Errorf("got %v, want [%q]", probsList, wantList)
	}

	probsObj, err := ValidateContractBlocks([]byte(`{"policy":{"mode":{"k":true}}}`))
	if err != nil {
		t.Fatalf("ValidateContractBlocks obj: %v", err)
	}
	wantObj := "policy.mode: '{'k': True}' invalide (attendu : strict, security-first)"
	if len(probsObj) != 1 || probsObj[0] != wantObj {
		t.Errorf("got %v, want [%q]", probsObj, wantObj)
	}

	var buf bytes.Buffer
	writeJSONStr(&buf, "a\x7fb", true)
	if buf.String() != `"a\u007fb"` {
		t.Errorf("writeJSONStr DEL = %s, want %q", buf.String(), `"a\u007fb"`)
	}

	for _, k := range []string{
		"MCA_IMAGE_CI_TOOLS", "MCA_IMAGE_UI_RUNNER", "MCA_IMAGE_KANIKO",
		"MCA_IMAGE_OSV_SCANNER", "MCA_IMAGE_SONAR_SCANNER", "MCA_IMAGE_RUNTIME_NODE",
	} {
		t.Setenv(k, "registry.mca.local/mca/img:test")
	}
	// C-020 : ui.ai.enabled=false (avec journeys: [1]) via LoadProjectsYAML conserve playwright-fixed et omet ui-agent-request
	yamlDoc := `
projects:
  - name: demo-app
    repo: ci-admin/demo-app
    default_branch: main
    dockerfile: Dockerfile
    image: demo-app
    build:
      install: npm ci
      test: npm test
    runtime:
      readiness_timeout_seconds: 30
    security:
      osv:
        lockfile: package-lock.json
    ui:
      fixed:
        config: p.js
      ai:
        enabled: false
        journeys: [1]
`
	pf, err := LoadProjectsYAML([]byte(yamlDoc))
	if err != nil || len(pf.Projects) != 1 {
		t.Fatalf("LoadProjectsYAML: %v %#v", err, pf)
	}
	proj := pf.Projects[0]
	if proj.UI == nil || proj.UI.Fixed == nil || proj.UI.Fixed.Config != "p.js" {
		t.Fatalf("expected UI.Fixed preserved, got %#v", proj.UI)
	}
	cand := RenderCandidatePipeline(&proj)
	var hasFixed, hasAI bool
	for _, st := range cand.Steps {
		if st.Name == "playwright-fixed" {
			hasFixed = true
		}
		if st.Name == "ui-agent-request" {
			hasAI = true
		}
	}
	if !hasFixed {
		t.Errorf("expected playwright-fixed step in candidate pipeline, got %#v", cand.Steps)
	}
	if hasAI {
		t.Errorf("did not expect ui-agent-request when ui.ai.enabled=false, got %#v", cand.Steps)
	}

	// C-020 : contrat incomplet (dockerfile manquant) panique sur RenderCandidatePipeline (500) mais pas RenderReferencePipeline
	incompleteYAML := `
projects:
  - name: demo-app
    repo: ci-admin/demo-app
    default_branch: main
    image: demo-app
    build:
      install: npm ci
      test: npm test
    runtime:
      readiness_timeout_seconds: 30
    security:
      osv:
        lockfile: package-lock.json
`
	pfInc, err := LoadProjectsYAML([]byte(incompleteYAML))
	if err != nil || len(pfInc.Projects) != 1 {
		t.Fatalf("LoadProjectsYAML incomplete: %v", err)
	}
	incomplete := pfInc.Projects[0]
	ref := RenderReferencePipeline(&incomplete)
	if len(ref.Steps) == 0 {
		t.Errorf("expected reference pipeline steps without dockerfile")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Errorf("expected panic on incomplete candidate contract")
			}
		}()
		_ = RenderCandidatePipeline(&incomplete)
	}()
}

func TestPipelinesUseMCACIStep(t *testing.T) {
	t.Setenv("MCA_IMAGE_CI_TOOLS", "docker.io/local/mca-ci-tools:test")
	t.Setenv("MCA_IMAGE_UI_RUNNER", "docker.io/local/mca-worker-ui:test")
	t.Setenv("MCA_IMAGE_REPAIR_NODE", "docker.io/local/mca-worker-repair:test")
	t.Setenv("MCA_IMAGE_SONAR_SCANNER", "docker.io/local/sonar-scanner-cli:test")

	proj := mustProject(t, `{
		"name": "demo-app",
		"repo": "ci-admin/demo-app",
		"default_branch": "main",
		"dockerfile": "Dockerfile",
		"image": "forgejo.mca.local/ci-admin/demo-app",
		"build": {"install": "npm ci", "test": "npm test"},
		"runtime": {"readiness_timeout_seconds": 30},
		"security": {"osv": {"lockfile": "package-lock.json"}},
		"quality": {"sonar": {"enabled": true}},
		"ui": {"fixed": {"config": "playwright.config.js"}, "ai": {"enabled": true, "journeys": [{"id": "home", "goal": "load"}]}}
	}`)

	docs := map[string]PipelineDoc{
		"candidate":   RenderCandidatePipeline(proj),
		"main":        RenderMainPipeline(proj),
		"reference":   RenderReferencePipeline(proj),
		"noop":        RenderNoopPipeline(),
		"infra-check": RenderInfraCheckPipeline(),
		"apps-gitops": GitopsPipeline(),
	}

	for name, doc := range docs {
		raw := MarshalASCIIPrettyJSON(doc, 2)
		for _, forbidden := range []string{"curl ", "jq ", "sonarqube.local", "forgejo.local"} {
			if strings.Contains(raw, forbidden) {
				t.Errorf("pipeline %s contient une chaîne interdite %q:\n%s", name, forbidden, raw)
			}
		}
		if len(doc.Labels) != 1 || doc.Labels[0].Key != "mca" || doc.Labels[0].Value != "true" {
			t.Errorf("pipeline %s: labels inattendus %#v", name, doc.Labels)
		}
	}

	candRaw := MarshalASCIIPrettyJSON(docs["candidate"], 2)
	for _, want := range []string{
		"mca-ci-step call /api/candidate/policy",
		"mca-ci-step security-gate",
		"mca-ci-step quality-gate",
		"mca-ci-step preview-request",
		"mca-ci-step preview-ready --loops 6",
		"mca-ci-step ui-agent-request",
		"mca-ci-step publish-evidence",
		"mca-ci-step call /api/candidate-result",
		"http://sonarqube.mca.local",
		"http://mca-controller.mca-system.svc.cluster.local:8000",
		"mca_api_token",
		".mca/",
	} {
		if !strings.Contains(candRaw, want) {
			t.Errorf("candidate pipeline manque %q", want)
		}
	}

	if got := docs["apps-gitops"].Steps[0].Image; got != "docker.io/local/mca-ci-tools:test" {
		t.Errorf("apps-gitops doit tourner dans ci_tools, got %q", got)
	}
	if got := docs["apps-gitops"].Steps[0].Commands[0]; got != "mca-ci-step apps-gitops-validate" {
		t.Errorf("apps-gitops commande inattendue: %q", got)
	}
	if got := docs["infra-check"].Steps[0].Commands[0]; got != "mca-ci-step infra-check" {
		t.Errorf("infra-check commande inattendue: %q", got)
	}
	if got := docs["noop"].Steps[0].Commands[0]; got != "mca-ci-step noop" {
		t.Errorf("noop commande inattendue: %q", got)
	}
}
