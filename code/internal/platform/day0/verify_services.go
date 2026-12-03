package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func verifyServiceChains(ctx context.Context, cfg *Config, r Runner, projects []Project, summary *StatusSummary) {
	token := verifyWoodpeckerToken(ctx, cfg, r)
	repos := []string{cfg.AdminUser + "/apps-gitops", cfg.AdminUser + "/infra-gitops"}
	for _, p := range projects {
		repos = append(repos, p.Repo)
	}
	for _, repo := range repos {
		verifyRepoChain(ctx, cfg, r, token, repo, summary)
	}
	if SonarEnabledCount(projects) > 0 {
		verifySonar(ctx, cfg, r, summary)
	}
}

func verifyWoodpeckerToken(ctx context.Context, cfg *Config, r Runner) string {
	token, _ := readWoodpeckerToken(cfg)
	token = strings.Join(strings.Fields(token), "")
	if token == "" {
		return ""
	}
	code, raw := woodpeckerAPI(ctx, cfg, r, token, "GET", "/user", "")
	var user struct {
		Login string `json:"login"`
	}
	if code != 200 || json.Unmarshal([]byte(raw), &user) != nil || user.Login == "" ||
		cfg.GitOpsManaged && user.Login != cfg.AdminUser {
		return ""
	}
	return token
}

func verifyRepoChain(ctx context.Context, cfg *Config, r Runner, token, repo string, summary *StatusSummary) {
	path := "/repos/" + repo
	code, raw := forgejoAPI(ctx, cfg, r, "GET", path, "")
	var forge forgejoRepoResp
	if code != 200 || json.Unmarshal([]byte(raw), &forge) != nil || forge.ID <= 0 {
		summary.AddFailed(fmt.Sprintf("%s : dépôt Forgejo illisible (HTTP %03d)", repo, code))
		return
	}
	code, raw = forgejoAPI(ctx, cfg, r, "GET", path+"/hooks", "")
	if code != 200 {
		summary.AddFailed(fmt.Sprintf("%s : webhooks illisibles (HTTP %03d)", repo, code))
		return
	}
	var hooks []forgejoHook
	if json.Unmarshal([]byte(raw), &hooks) != nil || !slices.ContainsFunc(hooks, func(h forgejoHook) bool { return h.Active && strings.Contains(h.Config.URL, cfg.WoodpeckerHost) }) {
		summary.AddFailed(repo + " : aucun webhook actif vers Woodpecker")
		return
	}
	if token == "" {
		summary.AddPending(repo + " : webhook présent, rattachement Woodpecker non contrôlé (jeton absent)")
		return
	}
	code, raw = woodpeckerAPI(ctx, cfg, r, token, "GET", "/repos/lookup/"+repo, "")
	var wp woodpeckerRepoResp
	switch {
	case code == 404:
		summary.AddFailed(repo + " : inconnu de Woodpecker")
	case code != 200:
		summary.AddFailed(fmt.Sprintf("%s : Woodpecker injoignable (HTTP %03d)", repo, code))
	case json.Unmarshal([]byte(raw), &wp) != nil || !wp.Active:
		summary.AddFailed(repo + " : enregistrement Woodpecker inactif")
	case wp.ForgeRemoteID != strconv.Itoa(forge.ID):
		summary.AddFailed(fmt.Sprintf("%s : enregistrement Woodpecker orphelin (forge_remote_id %s ≠ dépôt Forgejo %d)", repo, firstNonEmpty(wp.ForgeRemoteID, "absent"), forge.ID))
	default:
		summary.AddTested(fmt.Sprintf("%s : webhook actif, enregistrement Woodpecker rattaché au dépôt Forgejo %d", repo, forge.ID))
	}
}

func verifySonar(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary) {
	base := "http://" + cfg.SonarQubeHost
	response, _, err := curlWithResolve(ctx, cfg, r, "-sS", "-m", "15", "-w", "\n%{http_code}", base+"/api/system/status")
	code, body := splitHTTPResponse(response)
	var service sonarStatusResp
	if err != nil || code != 200 || json.Unmarshal([]byte(body), &service) != nil || service.Status != "UP" {
		summary.AddFailed("SonarQube indisponible (analyse de code impossible)")
		return
	}
	summary.AddTested("SonarQube disponible")
	response, _, err = curlWithResolve(ctx, cfg, r, "-sS", "-m", "15", "-w", "\n%{http_code}", "-u", "admin:"+cfg.SonarAdminPass, base+"/api/qualitygates/list")
	code, body = splitHTTPResponse(response)
	var gates struct {
		Gates []struct {
			Name    string `json:"name"`
			Default bool   `json:"isDefault"`
		} `json:"qualitygates"`
	}
	count := 0
	if err == nil && code == 200 && json.Unmarshal([]byte(body), &gates) == nil {
		for _, gate := range gates.Gates {
			if gate.Name == "MCA" && gate.Default {
				count++
			}
		}
	}
	if count == 1 {
		summary.AddTested("SonarQube : porte MCA par défaut")
	} else {
		summary.AddFailed("SonarQube : porte MCA absente ou non par défaut")
	}
	if sonarTokenValid(ctx, cfg, r, readKubeSecretKey(ctx, cfg, r, "mca-system", "mca-sonar-token", "token")) {
		summary.AddTested("SonarQube : jeton du contrôleur valide")
	} else {
		summary.AddFailed("SonarQube : jeton du contrôleur absent ou invalide (Secret mca-sonar-token)")
	}
	token := verifyWoodpeckerToken(ctx, cfg, r)
	if token == "" {
		return
	}
	code, body = woodpeckerAPI(ctx, cfg, r, token, "GET", "/secrets", "")
	var secrets []struct {
		Name string `json:"name"`
	}
	count = 0
	if code == 200 && json.Unmarshal([]byte(body), &secrets) == nil {
		for _, secret := range secrets {
			if secret.Name == "sonar_token" {
				count++
			}
		}
	}
	if count == 1 {
		summary.AddTested("Woodpecker : secret sonar_token défini")
	} else {
		summary.AddFailed("Woodpecker : secret sonar_token absent (relancer --finalize)")
	}
}

type projectDebt struct {
	Vulnerabilities int             `json:"vulnerabilities"`
	QualityIssues   int             `json:"quality_issues"`
	Waiting         []int           `json:"waiting_prs"`
	Overdue         int             `json:"overdue_fixable"`
	Excepted        int             `json:"excepted"`
	Undeployed      int             `json:"undeployed_pr"`
	Cause           string          `json:"undeployed_cause"`
	LastScan        json.RawMessage `json:"last_scan"`
	ScanError       string          `json:"scan_error"`
}

func verifySecurityDebt(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, w io.Writer) {
	var report struct {
		Debt map[string]projectDebt `json:"security_debt"`
	}
	if err := controllerState(ctx, cfg, r, &report); err != nil {
		_, _ = fmt.Fprintln(w, "  ⚠ dette de sécurité : état du contrôleur illisible")
		return
	}
	for _, name := range slices.Sorted(maps.Keys(report.Debt)) {
		d := report.Debt[name]
		warn := func(format string, args ...any) {
			_, _ = fmt.Fprintf(w, "  ⚠ "+format+"\n", args...)
		}
		if d.ScanError != "" {
			warn("scan périodique de la production de %s en échec : %s (la dette affichée peut être périmée)", name, d.ScanError)
		}
		if len(d.LastScan) == 0 || string(d.LastScan) == "null" {
			warn("scan périodique de la production de %s : aucun encore effectué", name)
		}
		if d.Overdue > 0 {
			warn("%d faille(s) de %s ont un correctif disponible depuis plus de 24 h : à traiter en priorité (PR Renovate ouvertes ou escaladées)", d.Overdue, name)
		}
		if d.Undeployed > 0 {
			switch d.Cause {
			case "retry":
				warn("la correction de la PR #%d de %s est fusionnée dans main mais pas encore en production : nouvel essai automatique (10 min au plus entre deux essais) ; si cela dure, vérifiez Forgejo et le dépôt apps-gitops", d.Undeployed, name)
			case "rollback-pending":
				warn("la nouvelle version de la PR #%d de %s ne démarre pas en production et son retour arrière n'a pas encore pu être écrit : projet arrêté, retour arrière retenté automatiquement ; si cela dure, vérifiez Forgejo et le dépôt apps-gitops", d.Undeployed, name)
			default:
				warn("la correction de la PR #%d de %s est fusionnée dans main mais NON déployée (retour arrière) : la production est en retard sur main", d.Undeployed, name)
			}
		}
		if d.Excepted > 0 {
			warn("dette de sécurité de %s : %d faille(s) présente(s) mais sous exception de l'administrateur (allowed_vulnerabilities) : acceptées, pas corrigées (voir l'issue « MCA — dette de sécurité »)", name, d.Excepted)
		}
		if d.Vulnerabilities > 0 || d.QualityIssues > 0 || len(d.Waiting) > 0 || d.Undeployed > 0 {
			waitingSuffix := ""
			if len(d.Waiting) > 0 {
				pending := make([]string, 0, len(d.Waiting))
				for _, pr := range d.Waiting {
					pending = append(pending, fmt.Sprintf("#%d", pr))
				}
				waitingSuffix = ", PR de sécurité en attente de décision : " + strings.Join(pending, " ")
			}
			warn("dette de sécurité de %s : %d faille(s) de dépendances connue(s), %d problème(s) Sonar non corrigé(s)%s (voir l'issue « MCA — dette de sécurité »)", name, d.Vulnerabilities, d.QualityIssues, waitingSuffix)
		} else if d.Excepted == 0 {
			summary.AddTested("dette de sécurité de " + name + " : aucune (ni faille connue, ni problème Sonar, ni PR de sécurité en attente)")
		}
	}
}
