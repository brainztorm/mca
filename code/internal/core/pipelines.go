package core

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Constantes des pipelines centraux MCA.
const (
	mcaURL         = "http://mca-controller.mca-system.svc.cluster.local:8000"
	coverageReport = ".mca/lcov.info"
	osvImage       = "ghcr.io/google/osv-scanner:v2.6.0"
	sonarCIURL     = "http://sonarqube.mca.local"
	kanikoImage    = "ghcr.io/osscontainertools/kaniko:v1.28.5-debug"
	nodeImage      = "docker.io/library/node:20.12.2-bookworm-slim"
	nodeCoverage   = "node --test --experimental-test-coverage --test-reporter=spec --test-reporter-destination=stdout --test-reporter=lcov --test-reporter-destination=" + coverageReport
)

var localImageVars = map[string]string{
	"ci_tools":      "MCA_IMAGE_CI_TOOLS",
	"ui_runner":     "MCA_IMAGE_UI_RUNNER",
	"repair_node":   "MCA_IMAGE_REPAIR_NODE",
	"sonar_scanner": "MCA_IMAGE_SONAR_SCANNER",
}

// LocalImage est la référence de l'image locale `key` posée par le Day-0 ; sans elle, une panique typée (réponse 500).
func LocalImage(key string) string {
	varName := localImageVars[key]
	v := strings.TrimSpace(os.Getenv(varName))
	if v == "" {
		panic(&MissingImageSettingError{Missing: []string{varName}})
	}
	return os.Getenv(varName)
}

func profileImage(project *Project) string {
	// PROFILE_IMAGES ne connaît que « node » : tout autre profil retombe sur NODE_IMAGE.
	_ = project
	return nodeImage
}

// SonarSettings rend les réglages Sonar effectifs : invalide ou absent = désactivé.
func SonarSettings(project *Project) (enabled bool, sources, exclusions string) {
	enabled, sources, exclusions = false, ".", "node_modules/**,.mca/**,package-lock.json"
	if project == nil || len(ValidateProjectQuality(project)) > 0 {
		return
	}
	if project.Quality == nil || project.Quality.Sonar == nil {
		return
	}
	sn := project.Quality.Sonar
	if sn.Enabled != nil {
		enabled = *sn.Enabled
	}
	if sn.Sources != nil {
		sources = *sn.Sources
	}
	if sn.Exclusions != nil {
		exclusions = *sn.Exclusions
	}
	return
}

func uiAIEnabled(project *Project) bool {
	ui := UISettings(project)
	if ui == nil || ui.AI == nil {
		return false
	}
	return ui.AI.IsEnabled() && len(ui.AI.Journeys) > 0
}

func coverageCommand(project *Project) string {
	if project != nil {
		if c := StripSpace(project.Build.Coverage); c != "" && !strings.Contains(project.Build.Coverage, "\n") {
			return c
		}
		if project.Profile != "" && project.Profile != "node" {
			return ""
		}
	}
	return nodeCoverage
}

func coverageShell(project *Project, runDir string) string {
	cmd := coverageCommand(project)
	if cmd == "" {
		return ""
	}
	return fmt.Sprintf("%s > %s/coverage.log 2>&1 && echo \"couverture mesurée : %s\" || echo \"couverture non mesurée (sans effet sur le verdict) : voir %s/coverage.log\"",
		cmd, runDir, coverageReport, runDir)
}

func toolsStep(name, command string, when *PipelineWhen, image string) PipelineStep {
	if image == "" {
		image = LocalImage("ci_tools")
	}
	return PipelineStep{
		Name:  name,
		Image: image,
		Environment: EnvList{
			{Name: "MCA_URL", Value: mcaURL},
			{Name: "MCA_TOKEN", FromSecret: "mca_api_token"},
		},
		Commands: []string{command},
		When:     when,
	}
}

func sonarSteps(project *Project, runDir string) []PipelineStep {
	enabled, sources, exclusions := SonarSettings(project)
	if !enabled {
		return nil
	}
	key := fmt.Sprintf("%s-pr${CI_COMMIT_PULL_REQUEST}", project.Name)
	scan := fmt.Sprintf("rc=0; sonar-scanner -Dsonar.host.url=%s -Dsonar.token=$SONAR_TOKEN -Dproject.settings=/dev/null "+
		"-Dsonar.projectKey=%s -Dsonar.projectName=%s -Dsonar.sources=%s "+
		"-Dsonar.exclusions=%s -Dsonar.sourceEncoding=UTF-8 -Dsonar.working.directory=/tmp/scannerwork "+
		"-Dsonar.javascript.lcov.reportPaths=%s "+
		"-Dsonar.scanner.metadataFilePath=$PWD/%s/report-task.txt || rc=$?; echo $rc > %s/sonar.rc",
		sonarCIURL, key, key, sources, exclusions, coverageReport, runDir, runDir)
	return []PipelineStep{
		{
			Name:        "sonar-scan",
			Image:       LocalImage("sonar_scanner"),
			Environment: EnvList{{Name: "SONAR_TOKEN", FromSecret: "sonar_token"}},
			Commands:    []string{"mkdir -p " + runDir, scan},
		},
		toolsStep("quality-gate", "mca-ci-step quality-gate", nil, ""),
	}
}

func uiSteps(project *Project, runDir string) []PipelineStep {
	ui := UISettings(project)
	if ui == nil {
		return nil
	}
	cfg := ""
	if ui.Fixed != nil {
		cfg = ui.Fixed.Config
	}
	steps := []PipelineStep{
		{
			Name:        "playwright-fixed",
			Image:       LocalImage("ui_runner"),
			Environment: EnvList{{Name: "CI", Value: "true"}},
			Commands: []string{
				"mkdir -p " + runDir + "/playwright",
				"export BASE_URL=$(cat .mca/preview.url)",
				fmt.Sprintf("cd $CI_WORKSPACE && playwright test --config %s --output %s/playwright/results", cfg, runDir),
			},
		},
	}
	if uiAIEnabled(project) {
		steps = append(steps, toolsStep("ui-agent-request", "mca-ci-step ui-agent-request", nil, ""))
	}
	return steps
}

func requireRawPath(raw json.RawMessage, keys ...string) {
	if len(raw) == 0 {
		return
	}
	cur := raw
	for _, k := range keys {
		kvs, ok := parseJSONObject(cur)
		if !ok {
			panic(fmt.Sprintf("KeyError: %q", strings.Join(keys, ".")))
		}
		next, found := lookupKV(kvs, k)
		if !found {
			panic(fmt.Sprintf("KeyError: %q", strings.Join(keys, ".")))
		}
		cur = next
	}
}

// RenderCandidatePipeline est le workflow des PR (étapes centrales sur mca-ci-step).
func RenderCandidatePipeline(project *Project) PipelineDoc {
	requireRawPath(project.RawJSON, "build", "install")
	requireRawPath(project.RawJSON, "build", "test")
	requireRawPath(project.RawJSON, "runtime", "readiness_timeout_seconds")
	requireRawPath(project.RawJSON, "image")
	requireRawPath(project.RawJSON, "security", "osv", "lockfile")
	requireRawPath(project.RawJSON, "dockerfile")
	if UISettings(project) != nil {
		requireRawPath(project.RawJSON, "ui", "fixed", "config")
	}
	runDir := ".mca"
	pImage := profileImage(project)
	registry := project.EffectiveRegistry()
	always := &PipelineWhen{Status: []string{"success", "failure"}}

	regCmds := []string{
		"mkdir -p " + runDir,
		fmt.Sprintf("%s > %s/regression.log 2>&1 || { cat %s/regression.log; exit 1; }", project.Build.Test, runDir, runDir),
		"cat " + runDir + "/regression.log",
	}
	if enabled, _, _ := SonarSettings(project); enabled {
		if cs := coverageShell(project, runDir); cs != "" {
			regCmds = append(regCmds, cs)
		}
	}
	loops := project.Runtime.ReadinessTimeoutSeconds / 5
	if loops < 1 {
		loops = 1
	}
	steps := []PipelineStep{
		toolsStep("candidate-policy", "mca-ci-step call /api/candidate/policy", nil, ""),
		{
			Name:  "security",
			Image: osvImage,
			Commands: []string{
				"mkdir -p " + runDir,
				fmt.Sprintf("rc=0; /osv-scanner scan source --lockfile %s --format json --output-file %s/osv.json || rc=$?; echo $rc > %s/osv.rc", project.Security.OSV.Lockfile, runDir, runDir),
			},
		},
		toolsStep("security-gate", "mca-ci-step security-gate", nil, ""),
		{Name: "install", Image: pImage, Commands: []string{project.Build.Install}},
		{Name: "regression", Image: pImage, Commands: regCmds},
	}
	steps = append(steps, sonarSteps(project, runDir)...)
	steps = append(steps,
		PipelineStep{
			Name:  "build-image",
			Image: kanikoImage,
			Environment: EnvList{
				{Name: "REGISTRY_USER", FromSecret: "registry_user"},
				{Name: "REGISTRY_TOKEN", FromSecret: "registry_token"},
			},
			Commands: []string{
				"mkdir -p " + runDir + " /kaniko/.docker",
				`AUTH=$(printf "%s:%s" "$REGISTRY_USER" "$REGISTRY_TOKEN" | base64 | tr -d "\n")`,
				fmt.Sprintf(`printf '{"auths":{"%s":{"auth":"%%s"}}}' "$AUTH" > /kaniko/.docker/config.json`, registry),
				fmt.Sprintf("/kaniko/executor --context $CI_WORKSPACE --dockerfile $CI_WORKSPACE/%s --destination %s:${CI_COMMIT_SHA:0:12}-${CI_PIPELINE_NUMBER} --insecure-registry %s --digest-file $CI_WORKSPACE/%s/image.digest --cleanup",
					project.Dockerfile, project.Image, registry, runDir),
				"rm -f /kaniko/.docker/config.json",
				"test -s " + runDir + "/image.digest",
			},
		},
		toolsStep("preview-request", "mca-ci-step preview-request", nil, ""),
		toolsStep("preview-ready", fmt.Sprintf("mca-ci-step preview-ready --loops %d", loops), nil, ""),
	)
	steps = append(steps, uiSteps(project, runDir)...)
	steps = append(steps,
		toolsStep("publish-evidence", "mca-ci-step publish-evidence", always, ""),
		toolsStep("candidate-result", "mca-ci-step call /api/candidate-result", always, ""),
	)
	return PipelineDoc{
		When:   []PipelineWhen{{Event: "pull_request"}},
		Labels: OrderedStringMap{{Key: "mca", Value: "true"}},
		Steps:  steps,
	}
}

func sonarMainSteps(project *Project) []PipelineStep {
	enabled, sources, exclusions := SonarSettings(project)
	if !enabled {
		return nil
	}
	cmd := fmt.Sprintf("sonar-scanner -Dsonar.host.url=%s -Dsonar.token=$SONAR_TOKEN -Dproject.settings=/dev/null "+
		"-Dsonar.projectKey=%s -Dsonar.projectName=%s -Dsonar.sources=%s "+
		"-Dsonar.exclusions=%s -Dsonar.sourceEncoding=UTF-8 -Dsonar.working.directory=/tmp/scannerwork "+
		"-Dsonar.javascript.lcov.reportPaths=%s", sonarCIURL, project.Name, project.Name, sources, exclusions, coverageReport)
	var steps []PipelineStep
	if cov := coverageShell(project, ".mca"); cov != "" {
		steps = append(steps, PipelineStep{
			Name:     "coverage-main",
			Image:    profileImage(project),
			Failure:  "ignore",
			Commands: []string{"mkdir -p .mca", project.Build.Install, cov},
		})
	}
	return append(steps, PipelineStep{
		Name:        "sonar-main",
		Image:       LocalImage("sonar_scanner"),
		Failure:     "ignore",
		Environment: EnvList{{Name: "SONAR_TOKEN", FromSecret: "sonar_token"}},
		Commands:    []string{cmd},
	})
}

// RenderMainPipeline est le pipeline de vérification de `main` après fusion.
func RenderMainPipeline(project *Project) PipelineDoc {
	requireRawPath(project.RawJSON, "default_branch")
	steps := append([]PipelineStep{toolsStep("verify-main", "mca-ci-step call /api/main/verify", nil, "")}, sonarMainSteps(project)...)
	return PipelineDoc{
		When:   []PipelineWhen{{Event: "push", Branch: project.DefaultBranch}},
		Labels: OrderedStringMap{{Key: "mca", Value: "true"}},
		Steps:  steps,
	}
}

// RenderReferencePipeline prouve que le scanner détecte bien les vulnérabilités connues de la baseline.
func RenderReferencePipeline(project *Project) PipelineDoc {
	requireRawPath(project.RawJSON, "security", "osv", "lockfile")
	requireRawPath(project.RawJSON, "build", "install")
	return PipelineDoc{
		When:   []PipelineWhen{{Event: "manual"}},
		Labels: OrderedStringMap{{Key: "mca", Value: "true"}},
		Steps: []PipelineStep{
			{Name: "install", Image: profileImage(project), Commands: []string{project.Build.Install}},
			{
				Name:  "security",
				Image: osvImage,
				Commands: []string{
					"mkdir -p .mca",
					fmt.Sprintf("rc=0; /osv-scanner scan source --lockfile %s --format json --output-file .mca/osv.json || rc=$?; echo $rc > .mca/osv.rc", project.Security.OSV.Lockfile),
				},
			},
			toolsStep("security-reference", "mca-ci-step security-reference", nil, ""),
		},
	}
}

// RenderNoopPipeline est le pipeline des pushes hors branche principale.
func RenderNoopPipeline() PipelineDoc {
	return PipelineDoc{
		When:   []PipelineWhen{{Event: "push"}},
		Labels: OrderedStringMap{{Key: "mca", Value: "true"}},
		Steps: []PipelineStep{
			{
				Name:     "noop",
				Image:    LocalImage("ci_tools"),
				Commands: []string{"mca-ci-step noop"},
			},
		},
	}
}

// RenderInfraCheckPipeline contrôle les deux graphiques du dépôt d'infra avant fusion.
func RenderInfraCheckPipeline() PipelineDoc {
	return PipelineDoc{
		When:   PipelineWhen{Event: []string{"push", "pull_request"}},
		Labels: OrderedStringMap{{Key: "mca", Value: "true"}},
		Steps: []PipelineStep{
			{
				Name:     "render-charts",
				Image:    LocalImage("ci_tools"),
				Commands: []string{"mca-ci-step infra-check"},
			},
		},
	}
}

// GitopsPipeline est le pipeline du dépôt apps-gitops (exécuté dans local/mca-ci-tools).
func GitopsPipeline() PipelineDoc {
	return PipelineDoc{
		When:   []PipelineWhen{{Event: []string{"push", "pull_request"}}},
		Labels: OrderedStringMap{{Key: "mca", Value: "true"}},
		Steps: []PipelineStep{
			{
				Name:     "validate-manifests",
				Image:    LocalImage("ci_tools"),
				Commands: []string{"mca-ci-step apps-gitops-validate"},
			},
		},
	}
}
