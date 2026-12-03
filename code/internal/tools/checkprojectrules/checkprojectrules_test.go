package checkprojectrules

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var (
	refT         = "T" + "89"
	refD         = "D" + "29"
	refF         = "F" + "4"
	refU         = "U" + "6"
	zeroMCA      = "MCA-" + "0002"
	legacyPrefix = string([]byte{65, 73, 82})
	legacyRef    = legacyPrefix + "-42"
	legacyLong   = string([]byte{97, 105, 114, 109, 99, 115})
	jwt          = "ey" + "JhbGciOiJIUzI1NiJ9" + "." + "ey" + "JzdWIiOiIxMjM0NTY3ODkwIn0" + "." + "SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV"
)

const testLabels = `- name: bug
  color: d73a4a
  description: Something isn't working
- name: documentation
  color: 0075ca
  description: Improvements or additions to documentation
- name: duplicate
  color: cfd3d7
  description: This issue or pull request already exists
- name: enhancement
  color: a2eeef
  description: New feature or request
- name: question
  color: d876e3
  description: Further information is requested
- name: wontfix
  color: ffffff
  description: This will not be worked on
- name: security
  color: b60205
  description: Security vulnerability or fix
- name: to do
  color: fbca04
  description: Decided, not started yet
- name: in progress
  color: 0e8a16
  description: Work in progress
`

func issueFutureText() string {
	return "---\n" +
		"title: Organiser les fichiers et dossiers du projet\n" +
		"labels: [enhancement, question]\n" +
		"---\n" +
		"## Contexte\n" +
		"Reprise de " + refT + " et " + refF + ".\n" +
		"Partie de : MCA-2.\n\n" +
		"Pourquoi cette issue existe, un paragraphe par ligne (voir `design.md` et https://example.org/page).\n\n" +
		"```\n" +
		"# 42 dans un bloc de code : ni une référence ni une mention @nom\n" +
		"```\n\n" +
		"## Attendu\n" +
		"- [ ] premier critère d'acceptation\n"
}

const issuePastText = `---
title: "Corriger l'arrêt : un cas limite"
labels: [bug]
---
## Contexte
Le pourquoi.

## Attendu
- [x] fait
`

const commentsText = `## 2026-10-30 12:00 — utilisateur
« oui, fais-le » : option 1 retenue.

## 2026-10-30 12:05 — Claude (Opus 5.5)
` + "`mca-check --all`" + ` → EXIT=0 ; écrit à contact@example.org.
`

func ecrireFichier(t *testing.T, dir, rel, texte string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(texte), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func remplacerFichier(t *testing.T, dir, rel, avant, apres string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	raw, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("read %s: %v", full, err)
	}
	s := string(raw)
	if !strings.Contains(s, avant) {
		t.Fatalf("%s ne contient pas %q", rel, avant)
	}
	ecrireFichier(t, dir, rel, strings.ReplaceAll(s, avant, apres))
}

func nouveauDepotConforme(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	fichiers := map[string]string{
		"README.md":                              "Présentation MCA.\n",
		"AGENTS.md":                              "Règles des agents.\n",
		"PROJECT_RULES.md":                       "Règles.\n",
		"code/go.mod":                            "module github.com/brainztorm/mca/code\n",
		"code/internal/sample/sample.go":         "package sample\n",
		"code/cmd/mca-controller/Dockerfile":     "FROM scratch\n",
		"code/gitops/apps_GitOps/Chart.yaml":     "dépôt embarqué : ses propres conventions\n",
		"code/demo-app/App_Main.js":              "// dépôt embarqué\n",
		"config/mca.env":                         "A=1\n",
		"config/Brewfile":                        "tap \"x/y\"\n",
		"docs/vision.md":                         "Pourquoi le projet. Un mot de passe : celui de l'administrateur.\n",
		"issues/labels.yaml":                     testLabels,
		"issues/template.md":                     "---\ntitle: Titre\nlabels: []\n---\n## Contexte\n\n## Attendu\n- [ ] critère\n",
		"issues/future/0001/issue.md":            issueFutureText(),
		"issues/future/0001/comments.md":         commentsText,
		"issues/future/0001/design.md":           "Archive : garde son texte d'origine (" + refD + ", `issues/future/`).\n",
		"issues/past/0002/issue.md":              issuePastText,
		".claude/skills/cluster-health/SKILL.md": "---\nname: cluster-health\n---\n",
	}
	for rel, content := range fichiers {
		ecrireFichier(t, dir, rel, content)
	}
	return dir
}

func assertEcart(t *testing.T, dir, fragment string) {
	t.Helper()
	ecarts, err := Verifier(dir)
	if err != nil {
		t.Fatalf("Verifier: %v", err)
	}
	for _, e := range ecarts {
		if strings.Contains(e, fragment) {
			return
		}
	}
	t.Fatalf("« %s » attendu parmi : %v", fragment, ecarts)
}

func assertAucunEcart(t *testing.T, dir string) {
	t.Helper()
	ecarts, err := Verifier(dir)
	if err != nil {
		t.Fatalf("Verifier: %v", err)
	}
	if len(ecarts) != 0 {
		t.Fatalf("aucun écart attendu, obtenu : %v", ecarts)
	}
}

func TestProjetConformeEtCLI(t *testing.T) {
	dir := nouveauDepotConforme(t)
	assertAucunEcart(t, dir)

	// Fichier ignoré par git non examiné
	ecrireFichier(t, dir, ".gitignore", "/secret-local.txt\n")
	ecrireFichier(t, dir, "secret-local.txt", "x\n")
	assertAucunEcart(t, dir)

	// CLI conforme avec --root et --root=
	var out, errw bytes.Buffer
	if code := Run([]string{"--root", dir}, &out, &errw); code != 0 {
		t.Fatalf("code=%d attendu 0; out=%s err=%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "RÈGLES DU PROJET : CONFORMES") {
		t.Fatalf("sortie inattendue : %s", out.String())
	}

	out.Reset()
	errw.Reset()
	if code := Run([]string{"--root=" + dir}, &out, &errw); code != 0 {
		t.Fatalf("code=%d attendu 0; out=%s err=%s", code, out.String(), errw.String())
	}

	// CLI non conforme
	ecrireFichier(t, dir, "notes.md", "x\n")
	out.Reset()
	errw.Reset()
	if code := Run([]string{"--root", dir}, &out, &errw); code != 1 {
		t.Fatalf("code=%d attendu 1; out=%s err=%s", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), "  ÉCART  notes.md : hors de la liste fermée") {
		t.Fatalf("sortie inattendue : %s", out.String())
	}

	// --help, option française retirée (--racine) et option inconnue
	out.Reset()
	errw.Reset()
	if code := Run([]string{"--help"}, &out, &errw); code != 0 {
		t.Fatalf("--help code=%d", code)
	}
	if !strings.Contains(out.String(), "--root") || strings.Contains(out.String(), "--racine") {
		t.Fatalf("aide inattendue : %s", out.String())
	}
	if code := Run([]string{"--racine", dir}, &out, &errw); code != 2 {
		t.Fatalf("--racine devait être refusé (code 2), obtenu %d", code)
	}
	if code := Run([]string{"--inconnue"}, &out, &errw); code != 2 {
		t.Fatalf("--inconnue code=%d", code)
	}
}

func TestPasUnDepotGit(t *testing.T) {
	hors := t.TempDir()
	realHors, _ := filepath.EvalSymlinks(hors)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(realHors))

	var out, errw bytes.Buffer
	if code := Run([]string{"--root", hors}, &out, &errw); code != 2 {
		t.Fatalf("code=%d attendu 2; out=%s err=%s", code, out.String(), errw.String())
	}
	if !strings.Contains(errw.String(), "n'est pas un dépôt git") {
		t.Fatalf("stderr inattendu : %s", errw.String())
	}

	orig := defaultRootFunc
	defaultRootFunc = func() string { return "" }
	defer func() { defaultRootFunc = orig }()
	out.Reset()
	errw.Reset()
	if code := Run(nil, &out, &errw); code != 2 {
		t.Fatalf("code=%d attendu 2", code)
	}
	if !strings.Contains(errw.String(), "n'est pas un dépôt git") {
		t.Fatalf("stderr inattendu : %s", errw.String())
	}
}

func TestRacineEtExceptions(t *testing.T) {
	dir := nouveauDepotConforme(t)
	ecrireFichier(t, dir, "README.fr.md", "x\n")
	assertAucunEcart(t, dir)

	ecrireFichier(t, dir, "notes.md", "x\n")
	assertEcart(t, dir, "notes.md : hors de la liste fermée de la racine")
	_ = os.Remove(filepath.Join(dir, "notes.md"))

	// Entrées retirées de la racine fermée MCA : bin/, .shellcheckrc, .zed/
	for _, interdit := range []struct {
		rel, entree string
	}{
		{"bin/tool.txt", "bin/"},
		{".shellcheckrc", ".shellcheckrc"},
		{".zed/settings.json", ".zed/"},
	} {
		ecrireFichier(t, dir, interdit.rel, "x\n")
		assertEcart(t, dir, interdit.entree+" : hors de la liste fermée de la racine")
		_ = os.RemoveAll(filepath.Join(dir, strings.Split(interdit.rel, "/")[0]))
	}

	// legacy/ est toléré s'il existe plus tard
	ecrireFichier(t, dir, "legacy/VIEUX_document.md", "Archive : "+refT+".\n")
	assertAucunEcart(t, dir)
	_ = os.RemoveAll(filepath.Join(dir, "legacy"))

	ecrireFichier(t, dir, "extra/x.go", "package extra\n")
	assertEcart(t, dir, "extra/ : hors de la liste fermée de la racine")

	exc := Exceptions{
		Racine:              map[string]string{"extra/": "test"},
		Noms:                map[string]string{},
		AnciennesReferences: map[string]string{},
	}
	ecarts, err := VerifierAvecExceptions(dir, exc)
	if err != nil || len(ecarts) != 0 {
		t.Fatalf("avec exception attendu [], obtenu %v (err=%v)", ecarts, err)
	}
	_ = os.Remove(filepath.Join(dir, "extra/x.go"))
	ecarts, err = VerifierAvecExceptions(dir, exc)
	if err != nil || len(ecarts) != 1 || !strings.Contains(ecarts[0], "exception devenue inutile (racine) : extra/ (test)") {
		t.Fatalf("exception inutile attendue, obtenu %v", ecarts)
	}
}

func TestGardeFouCentPourCentGo(t *testing.T) {
	for _, tc := range []struct {
		rel, ext string
	}{
		{"code/internal/sample/helper.py", ".py"},
		{"code/internal/sample/run.sh", ".sh"},
		{"code/internal/sample/tool.rb", ".rb"},
	} {
		t.Run(tc.ext, func(t *testing.T) {
			dir := nouveauDepotConforme(t)
			ecrireFichier(t, dir, tc.rel, "x\n")
			assertEcart(t, dir, tc.rel+" : extension interdite "+tc.ext)
		})
	}
}

func TestNoms(t *testing.T) {
	cases := []struct {
		rel      string
		expected string
	}{
		{"docs/MANUEL.md", "docs/MANUEL.md : majuscules hors de la liste fermée"},
		{"docs/AGENTS.md", "n'existe qu'à la racine"},
		{"docs/README.fr.md", "ce nom en majuscules n'existe qu'à la racine"},
		{"docs/SKILL.md", "SKILL.md n'existe que dans .claude/skills/<nom>/"},
		{"CLAUDE.local.md", "nom interdit"},
		{"docs/business_rules.md", "document : minuscules et tirets"},
		{"code/tests/test_data/a.json", "dossier « test_data » : minuscules et tirets"},
		{"code/internal/outils/x.go", "dossier « outils » en français : nom anglais attendu"},
		{"code/internal/recette/x.go", "dossier « recette » en français : nom anglais attendu"},
		{"docs/réseau.md", "espace, accent ou caractère spécial"},
		{"docs/vision-v2.md", "suffixe de version ou d'état"},
		{"code/run_final.go", "suffixe de version ou d'état"},
		{"config/mca.env.bak", "suffixe de version ou d'état"},
		{"code/old.go~", "suffixe de version ou d'état"},
	}
	for _, tc := range cases {
		t.Run(tc.rel, func(t *testing.T) {
			dir := nouveauDepotConforme(t)
			ecrireFichier(t, dir, tc.rel, "x\n")
			assertEcart(t, dir, tc.expected)
		})
	}
	dir := nouveauDepotConforme(t)
	ecrireFichier(t, dir, "legacy/AUTRE ancien.md", "x\n")
	assertAucunEcart(t, dir)
}

func TestIssuesEtFil(t *testing.T) {
	t.Run("structure_issues", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		ecrireFichier(t, dir, "issues/past/42/issue.md", issuePastText)
		assertEcart(t, dir, "numéro d'issue à 4 chiffres, à partir de 0001, attendu, pas « 42 »")
		_ = os.RemoveAll(filepath.Join(dir, "issues/past/42"))

		ecrireFichier(t, dir, "issues/past/0000/issue.md", issuePastText)
		assertEcart(t, dir, "numéro d'issue à 4 chiffres, à partir de 0001, attendu, pas « 0000 »")
		_ = os.RemoveAll(filepath.Join(dir, "issues/past/0000"))

		ecrireFichier(t, dir, "issues/present/0001/issue.md", issuePastText)
		assertEcart(t, dir, "numéro déjà pris")
		_ = os.RemoveAll(filepath.Join(dir, "issues/present/0001"))

		ecrireFichier(t, dir, "issues/present/0003/comments.md", commentsText)
		assertEcart(t, dir, "issues/present/0003 : issue.md absent")
		_ = os.RemoveAll(filepath.Join(dir, "issues/present/0003"))

		ecrireFichier(t, dir, "issues/milestones.yaml", "[]\n")
		assertEcart(t, dir, "issues/ ne contient que")
		_ = os.Remove(filepath.Join(dir, "issues/milestones.yaml"))

		ecrireFichier(t, dir, "issues/future/notes.md", "x\n")
		assertEcart(t, dir, "issues/future/notes.md : un temps ne contient que des dossiers d'issue")
	})

	t.Run("en_tete_et_titre", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		for _, v := range []string{"yes", "No", "true", "FALSE", "on", "off", "null", "~", "2026", "3.14", "0x1F", "2026-10-30"} {
			ecrireFichier(t, dir, "issues/past/0002/issue.md",
				strings.ReplaceAll(issuePastText, `title: "Corriger l'arrêt : un cas limite"`, "title: "+v))
			assertEcart(t, dir, "YAML la lirait comme un booléen, un nombre, une date ou une valeur vide")
		}
		for _, good := range []string{`title: "yes"`, `title: '2026'`, `title: Oui, le 2026-10-30`, `title: Version 2`} {
			ecrireFichier(t, dir, "issues/past/0002/issue.md",
				strings.ReplaceAll(issuePastText, `title: "Corriger l'arrêt : un cas limite"`, good))
			assertAucunEcart(t, dir)
		}
	})

	t.Run("relations_mca", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		remplacerFichier(t, dir, "issues/future/0001/issue.md", "Partie de : MCA-2.", "Partie de : "+legacyRef+".")
		assertEcart(t, dir, "relation mal formée")
		assertEcart(t, dir, "mention résiduelle "+legacyPrefix+" interdite")
	})

	t.Run("redaction_et_cas_limites", func(t *testing.T) {
		cas := []struct{ apres, attendu string }{
			{"[plan](plan.md)", "lien relatif (plan.md)"},
			{"![schéma](schema.png)", "image"},
			{"voir #42", "référence #n"},
			{"merci @relecteur", "mention @nom"},
			{"`issues/" + "future/0001/`", "chemin d'une issue précise"},
			{"`design.md`).\n\n> [!NOTE]\n> Attention.\n\n(suite", "encadré > [!…]"},
			{"<details><summary>plus</summary>texte</details>", "section repliable <details>"},
			{"$$x^2$$", "formule mathématique $$"},
		}
		for _, tc := range cas {
			dir := nouveauDepotConforme(t)
			remplacerFichier(t, dir, "issues/future/0001/issue.md", "`design.md`", tc.apres)
			assertEcart(t, dir, tc.attendu)
		}

		// Cas limites conformes
		dir := nouveauDepotConforme(t)
		remplacerFichier(t, dir, "issues/future/0001/issue.md", "Pourquoi cette issue",
			"Une note[^1].\n\n[^1]: Voir.\n\nRemplace l'ancien composant par un nouveau.\n\nPartie de la reprise, sans relation.\n\nPourquoi cette issue")
		assertAucunEcart(t, dir)

		// Paragraphe sur deux lignes
		dir2 := nouveauDepotConforme(t)
		remplacerFichier(t, dir2, "issues/future/0001/issue.md",
			"Pourquoi cette issue existe, un paragraphe par ligne",
			"Pourquoi cette issue existe,\nun paragraphe par ligne")
		assertEcart(t, dir2, "issues/future/0001/issue.md:10 : paragraphe sur plusieurs lignes ;")
	})

	t.Run("supervision_branche_et_in_progress", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		dossier := "issues/present/0003"
		ecrireFichier(t, dir, dossier+"/issue.md", strings.ReplaceAll(issuePastText, "[bug]", "[bug, in progress]"))
		ecrireFichier(t, dir, dossier+"/plan.md", "Plan.\n")
		assertEcart(t, dir, dossier+" : plan.md sans supervision.md (PROJECT_RULES.md §4.3)")
		ecrireFichier(t, dir, dossier+"/supervision.md", "Lots.\n")
		assertAucunEcart(t, dir)

		cmd := exec.Command("git", "-C", dir, "checkout", "-qb", "mca-1-sujet")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git checkout: %v: %s", err, out)
		}
		ecrireFichier(t, dir, "issues/future/0001/plan.md", "Plan.\n")
		assertEcart(t, dir, "issues/future/0001 : plan.md sans supervision.md (PROJECT_RULES.md §4.3)")
		ecrireFichier(t, dir, "issues/future/0001/supervision.md", "Lots.\n")
		assertAucunEcart(t, dir)
	})
}

func TestSecretsAnciennesRefsAncienNomContenuVivantEtAgentsMD(t *testing.T) {
	t.Run("secrets", func(t *testing.T) {
		secrets := []string{
			"-----BEGIN OPENSSH " + "PRIVATE KEY-----",
			"ghp_" + strings.Repeat("a1", 18),
			"glpat-" + strings.Repeat("x1", 10),
			"sqp_" + strings.Repeat("0a", 20),
			"AKIA" + "ABCDEFGH12345678",
			"xoxb-" + "1234567890-abcdef",
			"password: " + "Hunter2" + "2x",
			"mot de passe = " + "s3cr3t" + "Pass",
			"WOODPECKER_TOKEN=" + jwt,
		}
		for _, s := range secrets {
			dir := nouveauDepotConforme(t)
			ecrireFichier(t, dir, "issues/future/0001/research.md", "avant\n"+s+"\n")
			assertEcart(t, dir, "issues/future/0001/research.md:2 : motif de secret")
		}
	})

	t.Run("anciennes_references_zero_et_ancien_nom", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		ecrireFichier(t, dir, "docs/vision.md", "voir "+refU+"\n")
		assertEcart(t, dir, "ancienne référence "+refU)

		ecrireFichier(t, dir, "docs/vision.md", "voir U"+"8\n")
		assertAucunEcart(t, dir)

		ecrireFichier(t, dir, "docs/vision.md", strings.Repeat("voir "+refD+"\n", 7))
		assertEcart(t, dir, "docs/vision.md:5 : ancienne référence")
		assertEcart(t, dir, "docs/vision.md : … et 2 autres lignes avec une ancienne référence")

		ecrireFichier(t, dir, "docs/vision.md", "Voir "+zeroMCA+".\n")
		assertEcart(t, dir, "docs/vision.md:1 : "+zeroMCA+" : sans zéro de tête, MCA-2")

		// Mention résiduelle de l'ancien nom interdite dans docs/, code/ et issues/ (y compris documents d'issue)
		ecrireFichier(t, dir, "docs/vision.md", "Voir "+legacyRef+".\n")
		assertEcart(t, dir, "docs/vision.md:1 : mention résiduelle "+legacyPrefix+" interdite")

		ecrireFichier(t, dir, "docs/vision.md", "Ancien nom : "+legacyPrefix+" et "+legacyLong+".\n")
		assertEcart(t, dir, "docs/vision.md:1 : mention résiduelle "+legacyPrefix+" interdite")

		ecrireFichier(t, dir, "docs/vision.md", "Ancien préfixe long : "+legacyLong+".\n")
		assertEcart(t, dir, "docs/vision.md:1 : mention résiduelle "+legacyLong+" interdite")

		ecrireFichier(t, dir, "docs/vision.md", "Texte propre : faire, nécessaire, binaire, repair, airgap.\n")
		assertAucunEcart(t, dir)

		// Interdit aussi dans un document d'issue (design.md)
		ecrireFichier(t, dir, "issues/future/0001/design.md", "Référence résiduelle : "+legacyRef+".\n")
		assertEcart(t, dir, "issues/future/0001/design.md:1 : mention résiduelle "+legacyPrefix+" interdite")
	})

	t.Run("agents_md", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		ecrireFichier(t, dir, "AGENTS.md", strings.Repeat("ligne\n", 200))
		assertEcart(t, dir, "AGENTS.md : 200 lignes")

		ecrireFichier(t, dir, "AGENTS.md", strings.Repeat("x", 15000)+"\n")
		assertEcart(t, dir, "15001 octets")
	})
}

func TestAncienNomProjetDansLesFichiersIndexes(t *testing.T) {
	minuscule := strings.ToLower(legacyPrefix)
	titre := legacyPrefix[:1] + minuscule[1:]
	for _, tc := range []struct {
		nom, chemin, contenu, atome string
	}{
		{"majuscules", "README.md", legacyPrefix, legacyPrefix},
		{"minuscules", "code/exemple.go", minuscule, minuscule},
		{"casse mixte", "config/exemple.yaml", titre, titre},
		{"casse mixte irrégulière", "config/exemple.yaml", minuscule[:1] + legacyPrefix[1:], minuscule[:1] + legacyPrefix[1:]},
		{"ticket", "issues/past/0002/annexe.txt", legacyRef, legacyPrefix},
		{"camel case", ".claude/exemple.txt", "setup" + titre + "Key", titre},
		{"suite de majuscules", "code/exemple.go", "list" + legacyPrefix + "Files", legacyPrefix},
		{"début d’identifiant", "code/exemple.go", minuscule + "OwnedFile", minuscule},
		{"underscore", "docs/vision.md", legacyPrefix + "_TEST", legacyPrefix},
		{"chiffres", "docs/vision.md", "clone-" + minuscule + "62", minuscule},
		{"variante longue", "docs/vision.md", "guide" + strings.ToUpper(legacyLong[:3]) + legacyLong[3:], strings.ToUpper(legacyLong[:3]) + legacyLong[3:]},
		{"nom de fichier", "docs/" + minuscule + "-guide.md", "Texte conforme.", minuscule},
		{"nom de dossier", "code/" + minuscule + "/exemple.go", "package exemple", minuscule},
		{"nom de fichier long", "docs/guide-" + legacyLong + ".md", "Texte conforme.", legacyLong},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			dir := nouveauDepotConforme(t)
			ecrireFichier(t, dir, tc.chemin, tc.contenu+"\n")
			indexerPourControle(t, dir, tc.chemin)
			assertEcart(t, dir, "mention résiduelle "+tc.atome+" interdite")
		})
	}

	t.Run("termes autorisés", func(t *testing.T) {
		dir := nouveauDepotConforme(t)
		chemin := "docs/ai-repair.md"
		ecrireFichier(t, dir, chemin, "faire, nécessaire, temporaire, clair, binaire, commentaire, pair, repair, mca-worker-repair, airgap, aiRaw, aiRequired, UIAIResult, DelaiRelevePlateformeS\n")
		indexerPourControle(t, dir, chemin)
		assertAucunEcart(t, dir)
	})
}

func TestAncienNomAuteurDansLesFichiersIndexes(t *testing.T) {
	ancien := string([]byte{103, 105, 108, 98, 101, 114, 116})
	mixte := ancien[:2] + strings.ToUpper(ancien[2:4]) + ancien[4:]
	for _, tc := range []struct {
		nom, chemin, contenu, attendu string
	}{
		{"majuscules", "README.md", strings.ToUpper(ancien), "README.md:1 : ancien nom de l'auteur interdit"},
		{"minuscules", "code/exemple.go", "// " + ancien, "code/exemple.go:1 : ancien nom de l'auteur interdit"},
		{"casse mixte", "docs/exemple.md", mixte, "docs/exemple.md:1 : ancien nom de l'auteur interdit"},
		{"courriel", "docs/exemple.md", "prenom" + ancien + "42@example.org", "docs/exemple.md:1 : ancien nom de l'auteur interdit"},
		{"chemin", "docs/" + mixte + "-guide.md", "Texte conforme.", "docs/[masqué]-guide.md : ancien nom de l'auteur interdit dans le chemin"},
		{"ticket", "issues/past/0002/annexe.txt", ancien, "issues/past/0002/annexe.txt:1 : ancien nom de l'auteur interdit"},
		{"résumé", "docs/exemple.md", strings.Repeat(ancien+"\n", 7), "docs/exemple.md : … et 2 autres lignes avec l'ancien nom de l'auteur"},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			dir := nouveauDepotConforme(t)
			ecrireFichier(t, dir, tc.chemin, tc.contenu+"\n")
			indexerPourControle(t, dir, tc.chemin)
			ecarts, err := Verifier(dir)
			if err != nil {
				t.Fatal("le contrôle du dépôt a échoué")
			}
			var attenduTrouve bool
			var lignesSignalees int
			for _, ecart := range ecarts {
				if strings.Contains(strings.ToLower(ecart), ancien) {
					t.Fatal("un écart réaffiche l'ancien nom de l'auteur")
				}
				attenduTrouve = attenduTrouve || strings.Contains(ecart, tc.attendu)
				if strings.HasPrefix(ecart, "docs/exemple.md:") && strings.Contains(ecart, "ancien nom de l'auteur interdit") {
					lignesSignalees++
				}
			}
			if !attenduTrouve {
				t.Fatalf("écart attendu %q, obtenu %v", tc.attendu, ecarts)
			}
			if tc.nom == "résumé" && lignesSignalees != 5 {
				t.Fatalf("5 lignes détaillées attendues, obtenu %d", lignesSignalees)
			}
		})
	}
}

func indexerPourControle(t *testing.T, dir, chemin string) {
	t.Helper()
	for _, args := range [][]string{{"add", "--", chemin}, {"ls-files", "--error-unmatch", "--", chemin}} {
		if sortie, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v : %v\n%s", args, err, sortie)
		}
	}
}
