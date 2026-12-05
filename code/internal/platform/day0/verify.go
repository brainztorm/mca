package day0

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// StatusSummary regroupe les six rubriques de compte rendu du Day-0 (C-114).
type StatusSummary struct {
	guidance   map[int]failureGuidance
	Installed  []string
	Configured []string
	Tested     []string
	Pending    []string
	Failed     []string
	Skipped    []string
}

func (s *StatusSummary) AddInstalled(msg string)  { s.Installed = append(s.Installed, msg) }
func (s *StatusSummary) AddConfigured(msg string) { s.Configured = append(s.Configured, msg) }
func (s *StatusSummary) AddTested(msg string)     { s.Tested = append(s.Tested, msg) }
func (s *StatusSummary) AddPending(msg string)    { s.Pending = append(s.Pending, msg) }
func (s *StatusSummary) AddFailed(msg string)     { s.Failed = append(s.Failed, msg) }
func (s *StatusSummary) AddSkipped(msg string)    { s.Skipped = append(s.Skipped, msg) }

// ExitCode applique le contrat C-114 :
//   - 1 si au moins un contrôle a échoué (`Failed`),
//   - 3 si aucun échec mais un contrôle LLM/oMLX n'a pas pu être joué (`Skipped`),
//   - 0 sinon.
func (s *StatusSummary) ExitCode() int {
	if len(s.Failed) > 0 {
		return 1
	}
	if len(s.Skipped) > 0 {
		return 3
	}
	return 0
}

type failureGuidance struct{ action, note string }

func (s *StatusSummary) addFailureWithGuidance(msg, action, note string) {
	if s.guidance == nil {
		s.guidance = make(map[int]failureGuidance)
	}
	s.guidance[len(s.Failed)] = failureGuidance{action, note}
	s.AddFailed(msg)
}

// PrintSummary affiche le compte rendu final et le verdict MCA-397 (C-114), sans ANSI.
func (s *StatusSummary) PrintSummary(w io.Writer, cfg *Config) {
	s.printSummary(w, cfg, false)
}

func (s *StatusSummary) printSummary(w io.Writer, cfg *Config, verify bool) {
	_, _ = fmt.Fprintln(w, "\n=== Résumé ===")
	_, _ = fmt.Fprintln(w, "RÉSUMÉ — ne pas lire « installé » comme « validé de bout en bout »")
	printSection := func(title, mark string, items []string) {
		if len(items) == 0 && (title == "EN ATTENTE D'AMORÇAGE" || title == "NON JOUÉ (oMLX indisponible)" || title == "ÉCHECS / NON CONCLUANT") {
			return
		}
		_, _ = fmt.Fprintf(w, "%s :\n", title)
		for _, it := range items {
			_, _ = fmt.Fprintf(w, "  %s %s\n", mark, it)
		}
	}
	printSection("INSTALLÉ", "✔", s.Installed)
	printSection("CONFIGURÉ", "✔", s.Configured)
	printSection("TESTÉ (preuve obtenue pendant cette exécution)", "✔", s.Tested)
	printSection("EN ATTENTE D'AMORÇAGE", "⏳", s.Pending)
	printSection("NON JOUÉ (oMLX indisponible)", "↷", s.Skipped)
	if !verify {
		printSection("ÉCHECS / NON CONCLUANT", "✖", s.Failed)
	}

	_, _ = fmt.Fprintf(w, "\nForgejo : http://%s     Woodpecker : http://%s     SonarQube : http://%s\n", cfg.ForgejoHost, cfg.WoodpeckerHost, cfg.SonarQubeHost)
	_, _ = fmt.Fprintln(w, "Non testé par cette commande (suivi du travail : issues/) : mise à jour Renovate nominale,")
	_, _ = fmt.Fprintln(w, "régression → agent OpenHands → commit, plafond de tentatives, panne oMLX/OSV, promotion et rollback, concurrence.")
	if cfg.AdminPass == "ChangeMe123!" || cfg.SonarAdminPass == "SonarChangeMe123!" {
		_, _ = fmt.Fprintln(w, "⚠ Mots de passe administrateur PAR DÉFAUT en service (Forgejo ci-admin et/ou SonarQube admin).")
		_, _ = fmt.Fprintln(w, "  Pour une installation durable : mkdir -p .local/secrets && cp config/mca.secrets.env.example .local/secrets/mca.secrets.env, changez les valeurs,")
		_, _ = fmt.Fprintln(w, "  puis réinstallez (ou changez-les dans l'interface ET dans mca.secrets.env). Voir docs/manuals/administrator/operating-principles.md.")
	}
	if slices.ContainsFunc(s.Pending, func(msg string) bool { return strings.Contains(msg, "token Woodpecker") }) {
		_, _ = fmt.Fprintf(w, "\nInfrastructure installée ; activation de la boucle MCA en attente du token Woodpecker.\n  1. http://%s → connexion avec %s\n  2. http://%s → Login → autoriser l'OAuth2\n", cfg.ForgejoHost, cfg.AdminUser, cfg.WoodpeckerHost)
		_, _ = fmt.Fprintln(w, "  3. Woodpecker : avatar → Paramètres du compte utilisateur → Ligne de commande et API → Jeton d'accès personnel : copiez le jeton")
		_, _ = fmt.Fprintf(w, "  4. Relancer : mca-platform day0 --finalize (collez le jeton ou Entrée pour lire le presse-papier ; il est enregistré dans %s)\n", cfg.WoodpeckerTokenFile)
	}
	if verify {
		s.printVerdict(w)
	}
}

func counted(n int, noun, adj string) string {
	suffix := "s"
	if n == 1 {
		suffix = ""
	}
	phrase := fmt.Sprintf("%d %s%s", n, noun, suffix)
	if adj != "" {
		phrase += " " + adj + suffix
	}
	return phrase
}

func (s *StatusSummary) printVerdict(w io.Writer) {
	const sep = "========================================================================="
	ok := counted(len(s.Tested), "contrôle", "réussi")
	pending := counted(len(s.Pending), "point", "") + " à connaître dans « EN ATTENTE D'AMORÇAGE » ci-dessus."
	var line string
	switch {
	case len(s.Failed) > 0:
		line = fmt.Sprintf("✗ VERDICT : %s, %s en échec sur %d.", ok, counted(len(s.Failed), "contrôle", ""), len(s.Tested)+len(s.Failed))
		if len(s.Skipped) > 0 {
			line += " En plus, le contrôle d'oMLX n'a pas été joué."
		}
	case len(s.Skipped) > 0:
		line = "✔ VERDICT : LES TESTS PASSENT SAUF oMLX — " + ok + ", aucun échec ; " + counted(len(s.Skipped), "contrôle", "non joué") + " faute d'oMLX, détail dans « NON JOUÉ » ci-dessus"
		if len(s.Pending) > 0 {
			line += " ; " + pending
		} else {
			line += "."
		}
	case len(s.Pending) > 0:
		line = "✔ VERDICT : CONTRÔLES RÉUSSIS AVEC RÉSERVES — " + ok + ", aucun échec ; " + pending
	default:
		line = "✔ VERDICT : TOUT FONCTIONNE — " + ok + ", aucun échec."
	}
	_, _ = fmt.Fprintf(w, "\n%s\n %s\n", sep, line)
	if len(s.Failed) > 0 {
		_, _ = fmt.Fprintln(w, "\nÉCHECS ET ACTIONS :")
		for i, msg := range s.Failed {
			if i > 0 {
				_, _ = fmt.Fprintln(w)
			}
			g := s.guidance[i]
			_, _ = fmt.Fprintf(w, "  ✗ ÉCHEC — %s\n    À faire : %s\n", msg, firstNonEmpty(g.action, "Consultez le détail de ce contrôle dans le journal de vérification."))
			if g.note != "" {
				_, _ = fmt.Fprintln(w, "    "+g.note)
			}
		}
	}
	_, _ = fmt.Fprintln(w, sep)
}

// ControllerOperations représente les informations lues sur le contrôleur via le texte `sh -c` commun C-124.
type ControllerOperations struct {
	Healthz struct {
		Status          string `json:"status"`
		SignatureKey    *bool  `json:"signature_key"`
		WoodpeckerToken *bool  `json:"woodpecker_token"`
		Paused          bool   `json:"paused"`
		StateVolume     *struct {
			UsedPct        *int   `json:"used_pct"`
			StateJSONBytes *int64 `json:"state_json_bytes"`
			FreeMB         *int64 `json:"free_mb"`
		} `json:"state_volume"`
	} `json:"healthz"`
	Halted        map[string]json.RawMessage `json:"halted"`
	PlatformPause *struct {
		Pose json.RawMessage `json:"pose"`
		Par  string          `json:"par"`
	} `json:"platform_pause"`
	OldPreviews  []string         `json:"old_previews"`
	ReopenFailed []string         `json:"reopen_failed"`
	MaxAge       int              `json:"max_age"`
	Poll         int              `json:"poll"`
	Now          *float64         `json:"now"`
	Renovate     *renovateWitness `json:"renovate"`
}

func observedFlag(value *bool) string {
	if value == nil {
		return "null"
	}
	return strconv.FormatBool(*value)
}
func (o *ControllerOperations) controllerCredentialsPresent() bool {
	return o.Healthz.SignatureKey != nil && *o.Healthz.SignatureKey && o.Healthz.WoodpeckerToken != nil && *o.Healthz.WoodpeckerToken
}

// Verify exécute les contrôles non destructifs `--verify` (C-114) et rend 0, 1 ou 3.
func Verify(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) int {
	if !HasContext(ctx, cfg, r) {
		_, _ = fmt.Fprintf(stderr, "Erreur : contexte %s introuvable.\n", cfg.KubeContext)
		return 1
	}
	imageRefsErr := cfg.LoadLocalImageRefs()
	imageConfig := *cfg
	syncClusterGoImageRefs(ctx, cfg, r)

	summary := &StatusSummary{}
	_, _ = fmt.Fprintln(stdout, "\n=== Contrôles non destructifs ===")
	emitJalon(cfg, stdout, "verify-config", "Elle relit sa configuration : protections de main, SonarQube, Renovate, contrôleur")

	// 1. Pods en anomalie (avertissement seulement).
	if podsOut, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "pods", "-A", "--no-headers")...); err == nil {
		for _, line := range splitNonEmptyLines(podsOut) {
			fields := strings.Fields(line)
			if len(fields) >= 4 {
				st := fields[3]
				if st != "Running" && st != "Completed" && st != "Succeeded" {
					_, _ = fmt.Fprintf(stderr, "  ⚠ %s/%s : %s\n", fields[0], fields[1], st)
				}
			}
		}
	}

	// 2. ApplicationSets Argo CD.
	if _, diag, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "argocd", "get", "applicationset", "apps-previews", "apps-production")...); err == nil {
		summary.AddTested("ApplicationSets previews/production présents")
	} else {
		_, _ = fmt.Fprint(stderr, diag)
	}

	// 3. Protections de branche Forgejo (infra-gitops + projets).
	verifyInfraBranchProtection(ctx, cfg, r, summary)

	var projects []Project
	var projErr error
	if cfg.Platform == PlatformMacOSKiac {
		projects, projErr = LoadAndValidateProjects(cfg.ProjectsConfigFile)
	} else {
		projects, projErr = loadProjectsForRun(ctx, cfg, r)
	}
	if projErr != nil {
		summary.AddFailed(fmt.Sprintf("contrat des projets illisible : %v", projErr))
	}
	for _, p := range projects {
		verifyProjectBranchProtection(ctx, cfg, r, p, summary)
	}

	verifyServiceChains(ctx, cfg, r, projects, summary)

	// 4. Contrôles d'exploitation via le texte `sh -c` commun dans le pod contrôleur (C-114 & C-124).
	verifyOperations(ctx, cfg, r, summary, stderr)
	verifySecurityDebt(ctx, cfg, r, summary, stderr)
	emitJalon(cfg, stdout, "verify-disques", "Elle vérifie la place disque du Mac et des machines virtuelles, et les noms *.local")
	if cfg.Platform == PlatformMacOSKiac {
		verifyVMDisks(ctx, cfg, r, summary, stderr)
		verifyMacHosts(ctx, cfg, r, summary)
		verifyNeighbors(ctx, cfg, r, summary, stdout)
	}

	// 5. Synchronisation GitOps de l'infrastructure.
	if rep, err := collectInfraSync(ctx, cfg, r); err == nil {
		if rep.Verdict == "À JOUR" {
			summary.AddTested(fmt.Sprintf("infrastructure GitOps : À JOUR (main sur %s)", shortSHA(rep.MainSHA)))
		} else {
			summary.addFailureWithGuidance(fmt.Sprintf("infrastructure GitOps : %s — %s", rep.Verdict, strings.Join(rep.Issues, " ; ")), "mca-platform day0 --verify", "")
		}
	} else {
		summary.AddFailed(fmt.Sprintf("infrastructure GitOps : lecture impossible (%v)", err))
	}

	if cfg.Platform == PlatformMacOSKiac {
		verifyLocalImageAlignment(ctx, &imageConfig, r, summary, imageRefsErr, projects)
	}

	verifyKubernetesProbes(ctx, cfg, r, summary, stdout, stderr)

	emitJalon(cfg, stdout, "verify-internet", "Elle vérifie que le cluster joint Internet (base des failles, paquets)")
	verifyInternet(ctx, cfg, r, summary)

	// 9. Santé de la production par projet.
	if projErr == nil {
		verifyProductionHealth(ctx, cfg, r, projects, summary, stderr)
	}

	emitJalon(cfg, stdout, "fin", "Contrôle terminé")
	summary.printSummary(stdout, cfg, true)
	return summary.ExitCode()
}

func verifyKubernetesProbes(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stdout, stderr io.Writer) {
	type probeOutput struct {
		stdout bytes.Buffer
		stderr bytes.Buffer
	}
	var registry, isolation, llm probeOutput
	var okNodes, totalNodes, llmCode int
	var registryErr error
	var networkOK bool
	var llmCause string

	// Each probe owns its output buffers. Publish them in report order once the probes finish.
	var probes sync.WaitGroup
	probes.Go(func() {
		emitJalon(cfg, &registry.stdout, "verify-registre", "Elle envoie puis télécharge une image depuis chaque nœud du cluster")
		okNodes, totalNodes, registryErr = testRegistryPull(ctx, cfg, r, &registry.stdout, &registry.stderr)
	})
	probes.Go(func() {
		emitJalon(cfg, &isolation.stdout, "verify-isolation", "Elle vérifie qu'un agent d'IA ne peut rien atteindre d'interdit")
		networkOK = verifyNetworkIsolation(ctx, cfg, r, &isolation.stdout, &isolation.stderr)
	})
	probes.Go(func() {
		emitJalon(cfg, &llm.stdout, "verify-ia", "Elle interroge l'IA configurée")
		if !cfg.SkipLLMPreflight {
			llmCode, llmCause = PreflightLLM(ctx, cfg, r, &llm.stdout, &llm.stderr)
		}
	})
	probes.Wait()

	for _, output := range []*probeOutput{&registry, &isolation, &llm} {
		_, _ = output.stdout.WriteTo(stdout)
		_, _ = output.stderr.WriteTo(stderr)
	}

	if registryErr != nil {
		summary.AddFailed(fmt.Sprintf("registre local : échec du tirage d'image sur les nœuds (%d/%d OK : %v)", okNodes, totalNodes, registryErr))
	} else {
		summary.AddTested(fmt.Sprintf("registre local : tirage d'image vérifié sur %d/%d nœuds", okNodes, totalNodes))
	}
	if networkOK {
		summary.AddTested("isolation réseau d'un worker conforme")
	} else {
		summary.AddFailed("isolation réseau d'un worker NON conforme")
	}
	if cfg.SkipLLMPreflight {
		return
	}
	switch llmCode {
	case 0:
		summary.AddTested("préflight oMLX réussi")
	case 3:
		summary.AddSkipped(fmt.Sprintf("préflight oMLX : oMLX indisponible (%s)", llmCause))
	default:
		summary.addFailureWithGuidance("préflight oMLX en échec", "Vérifiez dans le journal l’accès à oMLX depuis les pods de travail.", "")
	}
}

func verifyInfraBranchProtection(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary) {
	code, body := forgejoAPI(ctx, cfg, r, "GET", fmt.Sprintf("/repos/%s/infra-gitops/branch_protections/main", cfg.AdminUser), "")
	if code != 200 {
		summary.AddFailed("protection de main du dépôt d'infra NON conforme")
		return
	}
	var bp struct {
		EnablePush              *bool    `json:"enable_push"`
		EnableMergeWhitelist    bool     `json:"enable_merge_whitelist"`
		MergeWhitelistUsernames []string `json:"merge_whitelist_usernames"`
		EnableStatusCheck       bool     `json:"enable_status_check"`
		StatusCheckContexts     []string `json:"status_check_contexts"`
		RequiredApprovals       *int     `json:"required_approvals"`
		ApplyToAdmins           bool     `json:"apply_to_admins"`
	}
	if err := json.Unmarshal([]byte(body), &bp); err != nil {
		summary.AddFailed("protection de main du dépôt d'infra NON conforme")
		return
	}
	if bp.EnablePush != nil && !*bp.EnablePush && bp.EnableMergeWhitelist &&
		len(bp.MergeWhitelistUsernames) == 1 && bp.MergeWhitelistUsernames[0] == cfg.AdminUser &&
		bp.EnableStatusCheck &&
		len(bp.StatusCheckContexts) == 1 && bp.StatusCheckContexts[0] == cfg.InfraCheckContext &&
		bp.RequiredApprovals != nil && *bp.RequiredApprovals == 0 && bp.ApplyToAdmins {
		summary.AddTested(fmt.Sprintf("protection de main du dépôt d'infra conforme (poussée directe interdite, statut %s requis, fusion réservée à %s, administrateurs compris)", cfg.InfraCheckContext, cfg.AdminUser))
	} else {
		summary.AddFailed("protection de main du dépôt d'infra NON conforme")
	}
}

func verifyProjectBranchProtection(ctx context.Context, cfg *Config, r Runner, p Project, summary *StatusSummary) {
	code, body := forgejoAPI(ctx, cfg, r, "GET", fmt.Sprintf("/repos/%s/branch_protections/main", p.Repo), "")
	if code != 200 {
		summary.AddFailed(fmt.Sprintf("protection de main de %s NON conforme", p.Name))
		return
	}
	var bp struct {
		EnablePush            *bool    `json:"enable_push"`
		EnableStatusCheck     bool     `json:"enable_status_check"`
		StatusCheckContexts   []string `json:"status_check_contexts"`
		BlockOnOutdatedBranch bool     `json:"block_on_outdated_branch"`
	}
	if err := json.Unmarshal([]byte(body), &bp); err != nil {
		summary.AddFailed(fmt.Sprintf("protection de main de %s NON conforme", p.Name))
		return
	}
	if bp.EnablePush != nil && !*bp.EnablePush && bp.EnableStatusCheck && bp.BlockOnOutdatedBranch && containsLine(bp.StatusCheckContexts, "mca/validated") {
		summary.AddTested(fmt.Sprintf("protection de main de %s conforme (push direct interdit, statut mca/validated requis, branche à jour requise)", p.Name))
	} else {
		summary.AddFailed(fmt.Sprintf("protection de main de %s NON conforme", p.Name))
	}
}

func verifyOperations(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stderr io.Writer) {
	// 1. Dernier Job Renovate.
	jobsOut, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "jobs", "-o", "json")...)
	if err != nil {
		summary.AddFailed("Renovate : liste des Jobs illisible (cluster injoignable ?)")
	} else {
		var jl struct {
			Items []struct {
				Metadata struct {
					Name              string `json:"name"`
					CreationTimestamp string `json:"creationTimestamp"`
				} `json:"metadata"`
				Status struct {
					Succeeded int `json:"succeeded"`
					Failed    int `json:"failed"`
				} `json:"status"`
			} `json:"items"`
		}
		if err := json.Unmarshal([]byte(jobsOut), &jl); err != nil {
			summary.AddPending("Renovate : aucune exécution encore (le CronJob passe toutes les 15 min)")
		} else {
			lastIdx := -1
			for i, it := range jl.Items {
				if strings.HasPrefix(it.Metadata.Name, "renovate") {
					if lastIdx < 0 || it.Metadata.CreationTimestamp > jl.Items[lastIdx].Metadata.CreationTimestamp {
						lastIdx = i
					}
				}
			}
			if lastIdx < 0 {
				summary.AddPending("Renovate : aucune exécution encore (le CronJob passe toutes les 15 min)")
			} else {
				last := jl.Items[lastIdx]
				if last.Status.Succeeded == 0 && last.Status.Failed > 0 {
					summary.AddFailed(fmt.Sprintf("Renovate : la dernière exécution (%s) est en échec (kubectl -n mca-system logs job/<nom>)", last.Metadata.Name))
				} else {
					summary.AddTested(fmt.Sprintf("Renovate : dernière exécution non en échec (%s)", last.Metadata.Name))
				}
			}
		}
	}

	// 2. Lecture du contrôleur via le texte `sh -c` commun C-124 (zéro Python).
	ops, err := queryControllerOperations(ctx, cfg, r)
	if err != nil || ops == nil {
		summary.AddFailed("contrôleur : /healthz ou /api/state illisible (pod absent ou en redémarrage ?)")
		return
	}

	if ops.Healthz.Status == "ok" && ops.controllerCredentialsPresent() {
		summary.AddTested("contrôleur : /healthz ok (clé de signature et jeton Woodpecker présents)")
	} else {
		summary.AddFailed(fmt.Sprintf("contrôleur : /healthz anormal (%s signature_key=%s woodpecker_token=%s) ; relancer --finalize si le jeton Woodpecker manque",
			firstNonEmpty(ops.Healthz.Status, "null"), observedFlag(ops.Healthz.SignatureKey), observedFlag(ops.Healthz.WoodpeckerToken)))
	}

	if sv := ops.Healthz.StateVolume; sv != nil && sv.UsedPct != nil {
		pct := *sv.UsedPct
		free := int64(0)
		if sv.FreeMB != nil {
			free = *sv.FreeMB
		}
		kb := int64(0)
		if sv.StateJSONBytes != nil {
			kb = *sv.StateJSONBytes / 1024
		}
		if pct >= 70 {
			_, _ = fmt.Fprintf(stderr, "  ⚠ volume d'état du contrôleur rempli à %d %% (%d Mo libres ; state.json : %d Ko) : archives de code et journaux s'y accumulent (purge quotidienne après ARTIFACT_RETENTION_DAYS jours)\n", pct, free, kb)
		} else {
			summary.AddTested(fmt.Sprintf("volume d'état du contrôleur : %d %% utilisé (%d Mo libres ; state.json : %d Ko)", pct, free, kb))
		}
	}

	paused := reportPlatformState(ctx, cfg, r, ops, summary, stderr)
	refreshRenovateWitness(ctx, cfg, r, ops)
	reportRenovateWitness(ops, summary, stderr)

	if len(ops.Halted) == 0 {
		summary.AddTested("aucun projet arrêté (halted)")
	} else {
		for _, proj := range slices.Sorted(maps.Keys(ops.Halted)) {
			raw := ops.Halted[proj]
			var reason string
			if err := json.Unmarshal(raw, &reason); err != nil || string(raw) == "null" {
				reason = string(raw)
			}
			summary.AddFailed(fmt.Sprintf("projet %s arrêté (promotions automatiques suspendues) : %s ; voir --resume-project", proj, reason))
		}
	}

	if len(ops.ReopenFailed) > 0 {
		summary.AddFailed(fmt.Sprintf("PR fermée pour relancer son pipeline et jamais rouverte : %s ; rouvrez-la dans Forgejo (bouton « Rouvrir »), son pipeline repartira", strings.Join(ops.ReopenFailed, " ")))
	}

	if len(ops.OldPreviews) == 0 {
		summary.AddTested(fmt.Sprintf("aucune préproduction active depuis plus de %d s", ops.MaxAge))
	} else if paused {
		summary.AddPending(fmt.Sprintf("préproduction(s) gardée(s) pendant la Pause (plus de %d s) : la fusion attend la Production : %s", ops.MaxAge, strings.Join(ops.OldPreviews, " ")))
	} else {
		summary.AddFailed(fmt.Sprintf("préproduction(s) active(s) depuis plus de %d s : %s (elles bloquent les autres PR ; voir le manuel administrateur)", ops.MaxAge, strings.Join(ops.OldPreviews, " ")))
	}
}

func staleRenovateWitness(ops *ControllerOperations) bool {
	return ops.Renovate != nil && ops.Renovate.Checked != nil && ops.Now != nil && math.Floor(*ops.Now-*ops.Renovate.Checked) > 2*float64(ops.Poll)+30
}

func refreshRenovateWitness(ctx context.Context, cfg *Config, r Runner, ops *ControllerOperations) {
	seconds := envInt(cfg.Env, "VERIFY_ATTENTE_TEMOIN_SECONDES", 20)
	if seconds <= 0 || !staleRenovateWitness(ops) {
		return
	}
	limit := time.Duration(seconds) * time.Second
	refreshCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	first := true
	_ = waitForCondition(refreshCtx, cfg, "rafraîchissement du témoin Renovate", limit, 2*time.Second, func() (bool, string) {
		if first {
			first = false // Un premier témoin vient d'être lu par verifyOperations.
			return false, ""
		}
		current, err := queryControllerOperations(refreshCtx, cfg, r)
		if err == nil {
			ops.Renovate, ops.Now, ops.Poll = current.Renovate, current.Now, current.Poll
		}
		return !staleRenovateWitness(ops), ""
	})
}

func verifyNetworkIsolation(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) bool {
	_, _ = fmt.Fprintln(stdout, "\n=== Isolation réseau d'un worker (test d'un worker « compromis ») ===")
	_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "delete", "job", "mca-netpol-test", "--ignore-not-found")...)
	defer func() {
		_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "delete", "job", "mca-netpol-test", "--ignore-not-found")...)
	}()
	jobManifest := RenderNetpolTestJob(cfg)
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(jobManifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		_, _ = fmt.Fprintf(stderr, "  ⚠ création du Job mca-netpol-test impossible : %v (%s)\n", err, strings.TrimSpace(serr))
		return false
	}
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "wait", "--for=condition=Complete", "job/mca-netpol-test", "--timeout=150s")...); err != nil {
		return false
	}
	logs, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "logs", "job/mca-netpol-test")...)
	lines := strings.Split(strings.TrimSuffix(logs, "\n"), "\n")
	for _, line := range lines {
		_, _ = fmt.Fprintln(stdout, "  "+line)
	}
	valid := true
	require := func(witness, warning string) {
		if !slices.Contains(lines, witness) {
			_, _ = fmt.Fprintln(stderr, "  ⚠ "+warning)
			valid = false
		}
	}
	for _, service := range []string{"apiserver", "forgejo", "argocd", "woodpecker"} {
		require("BLOCKED "+service, "le worker atteint "+service+" (NetworkPolicy non appliquée ?)")
	}
	require("REACHABLE controller-health", "le worker n'atteint pas le contrôleur (nécessaire pour ses rapports)")
	require("NO-TOKEN", "un token de ServiceAccount est monté")
	return valid
}

// PreflightLLM exécute le contrôle LLM/oMLX via le Job `mca-llm-preflight` (binaire Go `mca-llm-preflight`).
// Codes de retour (C-114 / C-065) :
//   - 0 : prêt,
//   - 3 : LLM/oMLX indisponible (arrêté, injoignable ou clé refusée) -> non joué,
//   - 1 : échec de la plateforme (modèle absent, NetworkPolicy bloquante alors que l'hôte atteint le LLM, erreur Job).
func PreflightLLM(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) (int, string) {
	RestartLocalModelIfNeeded(ctx, cfg, r, stdout, stderr)
	_, _ = fmt.Fprintln(stdout, "\n=== Préflight oMLX depuis un pod worker ===")
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "delete", "job", "mca-llm-preflight", "--ignore-not-found")...); err != nil {
		return 1, "suppression du Job précédent impossible"
	}
	defer func() {
		_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "delete", "job", "mca-llm-preflight", "--ignore-not-found")...)
	}()
	jobManifest := RenderLLMPreflightJob(cfg)
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(jobManifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		_, _ = fmt.Fprintf(stderr, "  ⚠ création du Job mca-llm-preflight impossible : %v (%s)\n", err, strings.TrimSpace(serr))
		return 1, "création Job impossible"
	}

	var jobFailed bool
	waitErr := waitForCondition(ctx, cfg, "résultat du Job mca-llm-preflight", 300*time.Second, 3*time.Second, func() (bool, string) {
		raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "get", "job", "mca-llm-preflight", "-o", "json")...)
		var job struct {
			Status struct{ Succeeded, Failed *int }
		}
		if err != nil || json.Unmarshal([]byte(raw), &job) != nil {
			return false, "lecture Job"
		}
		jobFailed = job.Status.Succeeded == nil && job.Status.Failed != nil
		return job.Status.Succeeded != nil || jobFailed, ""
	})
	logs, detail, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "logs", "job/mca-llm-preflight")...)
	lines := strings.Split(strings.TrimRight(logs+detail, "\r\n"), "\n")
	if waitErr == nil && !jobFailed {
		for _, line := range lines {
			_, _ = fmt.Fprintln(stdout, "  "+line)
		}
		return 0, ""
	}
	for _, line := range lines[max(0, len(lines)-15):] {
		_, _ = fmt.Fprintln(stderr, line)
	}
	if waitErr != nil {
		return 1, "délai du Job dépassé"
	}
	exitOut, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "get", "pods",
		"-l", "job-name=mca-llm-preflight",
		"-o", "jsonpath={.items[0].status.containerStatuses[0].state.terminated.exitCode}")...)
	exitCode, _ := strconv.Atoi(strings.TrimSpace(exitOut))
	if exitCode != 3 {
		return 1, "échec préflight"
	}
	if strings.Contains(logs, "oMLX INDISPONIBLE : clé refusée ou absente") {
		return 3, "clé refusée ou absente"
	}
	if strings.Contains(logs, "oMLX INDISPONIBLE : arrêté ou injoignable") {
		if hostCanReachLLM(ctx, cfg, r) {
			_, _ = fmt.Fprintf(stderr, "  ⚠ LLM répond à l'hôte mais pas aux pods (%s) : le réseau des workers (NetworkPolicy, OMLX_ALLOW_CIDR) est en cause\n", cfg.EffectiveLLMBaseURL())
			return 1, "réseau workers"
		}
		return 3, "arrêté ou injoignable"
	}
	return 1, "échec préflight"
}

func hostCanReachLLM(ctx context.Context, cfg *Config, r Runner) bool {
	base := strings.TrimRight(cfg.EffectiveLLMBaseURL(), "/")
	if base == "" {
		return false
	}
	out, _, err := r.Run(ctx, "curl", "-s", "-o", "/dev/null", "-m", "10", "-w", "%{http_code}", base+"/models")
	if err != nil {
		return false
	}
	code := strings.TrimSpace(out)
	return code != "" && code != "000"
}

func verifyProductionHealth(ctx context.Context, cfg *Config, r Runner, projects []Project, summary *StatusSummary, stderr io.Writer) {
	for _, p := range projects {
		if p.Name == "demo-app" && !cfg.DemoEnabled {
			continue
		}
		ns := p.GitOps.ProductionNamespace
		wl := p.GitOps.Workload
		if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "ns", ns)...); err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ namespace %s absent : santé de la production de %s non contrôlée (aucune promotion encore effectuée ?)\n", ns, p.Name)
			continue
		}
		imgOut, _, derr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "get", "deploy", wl, "-o", "jsonpath={.spec.template.spec.containers[0].image}")...)
		img := strings.TrimSpace(imgOut)
		if derr == nil && strings.HasSuffix(img, ":unpromoted") {
			_, _ = fmt.Fprintf(stderr, "  ⚠ production %s : aucune promotion encore effectuée (image %s, 0 réplique) : normal avant la première PR validée\n", p.Name, img)
			continue
		}
		readyOut, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "get", "deploy", wl, "-o", "jsonpath={.status.readyReplicas}")...)
		ready, _ := strconv.Atoi(strings.TrimSpace(readyOut))
		if derr == nil && ready >= 1 && strings.Contains(img, "@sha256:") {
			summary.AddTested(fmt.Sprintf("production %s saine (%d pod prêt, image par digest)", p.Name, ready))
		} else {
			summary.AddFailed(fmt.Sprintf("production %s : pod non prêt ou image non épinglée par digest (%s)", p.Name, img))
		}
	}
}

// Phase2Done vérifie en lecture seule si la finalisation (--finalize) est achevée (C-113).
func Phase2Done(ctx context.Context, cfg *Config, r Runner) bool {
	if !HasContext(ctx, cfg, r) {
		return false
	}
	tok, err := readWoodpeckerToken(cfg)
	if err != nil || tok == "" {
		return false
	}
	code, body := woodpeckerAPI(ctx, cfg, r, tok, "GET", "/user", "")
	if code != 200 {
		return false
	}
	var u struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal([]byte(body), &u); err != nil || u.Login == "" {
		return false
	}
	projects, err := loadProjectsForRun(ctx, cfg, r)
	if err == nil && SonarEnabledCount(projects) > 0 {
		sCode, _ := woodpeckerAPI(ctx, cfg, r, tok, "GET", "/secrets/sonar_token", "")
		if sCode != 200 {
			return false
		}
	}
	return true
}

func readWoodpeckerToken(cfg *Config) (string, error) {
	raw, err := os.ReadFile(cfg.WoodpeckerTokenFile)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

// syncClusterGoImageRefs aligne les références d'images utilisées par les Jobs de vérification
// (`mca-netpol-test`, `mca-llm-preflight`) sur celles réellement déployées dans le cluster.
func syncClusterGoImageRefs(ctx context.Context, cfg *Config, r Runner) {
	if out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs(
		"-n", "mca-system", "get", "deploy", "mca-controller",
		"-o", "jsonpath={.spec.template.spec.containers[0].image}",
	)...); err == nil {
		if img := strings.TrimSpace(out); img != "" {
			cfg.Images.Controller = img
		}
	}
	if out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs(
		"-n", "mca-system", "get", "deploy", "mca-controller",
		"-o", `jsonpath={.spec.template.spec.containers[0].env[?(@.name=="MCA_IMAGE_REPAIR_NODE")].value}`,
	)...); err == nil {
		if img := strings.TrimSpace(out); img != "" {
			cfg.Images.RepairNode = img
		}
	}
}
