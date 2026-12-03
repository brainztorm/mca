package core

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

func globToRegex(pattern string) *regexp.Regexp {
	var b strings.Builder
	b.WriteByte('^')
	for i := 0; i < len(pattern); {
		switch {
		case strings.HasPrefix(pattern[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 3
		case strings.HasPrefix(pattern[i:], "**"):
			b.WriteString(".*")
			i += 2
		case pattern[i] == '*':
			b.WriteString("[^/]*")
			i++
		case pattern[i] == '?':
			b.WriteString("[^/]")
			i++
		default:
			r, size := utf8.DecodeRuneInString(pattern[i:])
			b.WriteString(regexp.QuoteMeta(string(r)))
			i += size
		}
	}
	b.WriteByte('$')
	return regexp.MustCompile(b.String())
}

// PathMatches dit si `path` correspond à au moins un motif glob (avec `**`, les motifs sans `/` ne correspondent qu'à la racine).
func PathMatches(path string, patterns []string) bool {
	path = strings.TrimPrefix(path, "./")
	for _, p := range patterns {
		if globToRegex(p).MatchString(path) {
			return true
		}
	}
	return false
}

// ProtectedPatterns réunit les fichiers protégés par défaut et les chemins interdits du projet.
func ProtectedPatterns(project *Project, defaults *Defaults) []string {
	var out []string
	if defaults != nil {
		out = append(out, defaults.ProtectedFiles...)
	}
	if project != nil {
		out = append(out, project.Paths.Forbidden...)
	}
	return out
}

// CheckPaths retourne les violations de chemins pour un ensemble de fichiers modifiés (`actor` ∈ renovate | agent | human).
func CheckPaths(changed []string, project *Project, defaults *Defaults, actor PolicyActor, agentFiles []string) []string {
	forbidden := ProtectedPatterns(project, defaults)
	var protected []string
	if defaults != nil {
		protected = defaults.ProtectedFiles
	}
	agentSet := make(map[string]bool, len(agentFiles))
	for _, af := range agentFiles {
		agentSet[af] = true
	}
	violations := []string{}
	for _, f := range changed {
		if actor == PolicyActorHuman {
			if PathMatches(f, protected) {
				violations = append(violations, fmt.Sprintf("%s: chemin de pipeline/politique protégé", f))
			}
			continue
		}
		if PathMatches(f, forbidden) {
			violations = append(violations, fmt.Sprintf("%s: chemin interdit", f))
			continue
		}
		who := actor
		if actor == PolicyActorRenovate && agentSet[f] {
			who = PolicyActorAgent
		}
		var allowed []string
		if project != nil {
			switch who {
			case PolicyActorRenovate:
				allowed = project.Paths.RenovateModifiable
			case PolicyActorAgent, PolicyActorHuman:
				allowed = project.Paths.AgentModifiable
			}
		}
		if !PathMatches(f, allowed) {
			violations = append(violations, fmt.Sprintf("%s: hors des chemins modifiables pour '%s'", f, string(who)))
		}
	}
	return violations
}

// PolicyFor retourne la politique effective pour l'auteur d'une PR : {mode, tolerated_steps, osv}.
func PolicyFor(project *Project, actor PolicyActor) EffectivePolicy {
	strict := EffectivePolicy{
		Mode:           PolicyModeStrict,
		ToleratedSteps: []TolerableStep{},
		OSV:            OSVModeAbsolute,
	}
	if project == nil || project.Policy == nil || len(ValidateProjectPolicy(project)) > 0 {
		return strict
	}
	if project.Policy.Mode != PolicyModeSecurityFirst {
		return strict
	}
	actors := []PolicyActor{PolicyActorRenovate}
	steps := []TolerableStep{TolerableStepPlaywrightFixed, TolerableStepUIAgentRequest}
	osv := OSVModeProgressive
	if sf := project.Policy.SecurityFirst; sf != nil {
		if sf.Actors != nil {
			actors = sf.Actors
		}
		if sf.ToleratedSteps != nil {
			steps = sf.ToleratedSteps
		}
		if sf.OSV != "" {
			osv = sf.OSV
		}
	}
	matched := false
	for _, a := range actors {
		if a == actor {
			matched = true
			break
		}
	}
	if !matched {
		return strict
	}
	stepsCopy := make([]TolerableStep, len(steps))
	copy(stepsCopy, steps)
	return EffectivePolicy{
		Mode:           PolicyModeSecurityFirst,
		ToleratedSteps: stepsCopy,
		OSV:            osv,
	}
}

// UIAIEnabled indique si l'inspection IA de l'interface est active pour ce projet.
func UIAIEnabled(project *Project) bool {
	if project == nil {
		return false
	}
	return uiAIEnabled(project)
}

// RepairUISettings extrait les réglages UI transmis au worker de réparation, ou nil sans bloc `ui`.
func RepairUISettings(project *Project) *RepairUIConfig {
	if project == nil {
		return nil
	}
	ui := UISettings(project)
	if ui == nil {
		return nil
	}
	cfg := ""
	timeout := 180
	replay := LocalReplayAlways
	if ui.Fixed != nil {
		cfg = ui.Fixed.Config
		if ui.Fixed.TimeoutSeconds != nil {
			timeout = *ui.Fixed.TimeoutSeconds
		}
		if ui.Fixed.LocalReplay != "" {
			replay = ui.Fixed.LocalReplay
		}
	}
	start := project.Build.Start
	if start == "" {
		start = "npm start"
	}
	out := &RepairUIConfig{
		Config:         cfg,
		Start:          start,
		HealthPath:     project.Runtime.HealthPath,
		TimeoutSeconds: timeout,
	}
	if replay != LocalReplayAlways {
		out.Replay = replay
	}
	return out
}

// RequireLocalImages vérifie au démarrage que les variables d'environnement des images locales sont posées.
func RequireLocalImages(projects []*Project) error {
	hasUI := false
	for _, p := range projects {
		if p != nil && UISettings(p) != nil {
			hasUI = true
			break
		}
	}
	order := []string{"ci_tools", "ui_runner", "repair_node", "sonar_scanner"}
	var missing []string
	for _, k := range order {
		if k == "ui_runner" && !hasUI {
			continue
		}
		varName := localImageVars[k]
		if strings.TrimSpace(os.Getenv(varName)) == "" {
			missing = append(missing, varName)
		}
	}
	if len(missing) > 0 {
		return &MissingImageSettingError{Missing: missing}
	}
	return nil
}

// CoverageCommand retourne la commande de mesure de couverture, ou "" si le profil n'en a pas.
func CoverageCommand(project *Project) string {
	return coverageCommand(project)
}

// CoverageShell retourne la ligne shell mesurant la couverture sans jamais faire échouer l'étape.
func CoverageShell(project *Project, runDir string) string {
	if runDir == "" {
		runDir = ".mca"
	}
	return coverageShell(project, runDir)
}

// UISteps retourne les étapes Playwright / inspection IA pour le contrat du projet.
func UISteps(project *Project, runDir string) []PipelineStep {
	if runDir == "" {
		runDir = ".mca"
	}
	return uiSteps(project, runDir)
}

// SonarSteps retourne les étapes `sonar-scan` et `quality-gate` si Sonar est activé.
func SonarSteps(project *Project, runDir string) []PipelineStep {
	if runDir == "" {
		runDir = ".mca"
	}
	return sonarSteps(project, runDir)
}

// SonarMainSteps retourne les étapes d'analyse informative de `main` si Sonar est activé.
func SonarMainSteps(project *Project) []PipelineStep {
	return sonarMainSteps(project)
}
