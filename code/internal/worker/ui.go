package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/openhands"
)

const (
	// AllowedUIToolsRegex restreint l'agent UI aux seuls outils Playwright autorisés (aucun shell ni éditeur).
	AllowedUIToolsRegex = `.*browser_(navigate|snapshot|click|type|fill_form|take_screenshot|console_messages|wait_for|press_key)$`
	// UIReportRetries fixe le nombre de rappels envoyés si l'agent omet le bloc <report> obligatoire.
	UIReportRetries = 2
	// DefaultMaxUIArtifacts borne le nombre de captures envoyées au contrôleur dans l'ordre alphabétique.
	DefaultMaxUIArtifacts = 40

	defaultUIOutDir               = "/tmp/mcp-out"
	defaultUIWorkDir              = "/workspace"
	defaultUITimeout              = 900 * time.Second
	defaultPlaywrightBrowsersPath = "/ms-playwright"
)

var reportTagRe = regexp.MustCompile(`(?s)<report>(.*?)</report>`)

// JourneySpec décrit un parcours utilisateur attendu par le contrat du projet.
type JourneySpec struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	MustObserve []string `json:"must_observe,omitempty"`
}

// Observation associe la source d'un événement ("agent", "agent-report", "environment", "user") à son texte.
type Observation struct {
	Source string
	Text   string
}

// AttributedScreenshots indique les captures retenues pour un parcours et le mode d'attribution ("nom", "ordre", "aucune").
type AttributedScreenshots struct {
	Screenshots []string `json:"screenshots"`
	Attribution string   `json:"attribution"`
}

// DeclaredJourneyReport représente une entrée de parcours dans le bloc <report> émis par l'agent UI.
type DeclaredJourneyReport struct {
	ID           string   `json:"id"`
	Executed     bool     `json:"executed"`
	Observations string   `json:"observations"`
	Screenshots  []string `json:"screenshots"`
}

// DeclaredUIReport représente le bloc <report> structuré renvoyé par l'agent UI.
type DeclaredUIReport struct {
	Status        string                  `json:"status"`
	Journeys      []DeclaredJourneyReport `json:"journeys"`
	ConsoleErrors []string                `json:"console_errors"`
}

// UICheck représente le résultat déterministe d'une vérification `must_observe`.
type UICheck struct {
	Text  string `json:"text"`
	Found bool   `json:"found"`
}

// UIJourneySummary représente le bilan d'un parcours dans le rapport final envoyé au contrôleur.
type UIJourneySummary struct {
	ID           string    `json:"id"`
	Executed     bool      `json:"executed"`
	Checks       []UICheck `json:"checks"`
	Observations string    `json:"observations"`
	Screenshots  []string  `json:"screenshots"`
	Attribution  string    `json:"attribution"`
}

// UIInfraReport est envoyé au contrôleur lorsqu'un obstacle d'infrastructure empêche l'inspection.
type UIInfraReport struct {
	Status    string          `json:"status"`
	Reason    string          `json:"reason"`
	Candidate json.RawMessage `json:"candidate"`
}

// UIInconclusiveReport est envoyé au contrôleur lors d'un dépassement de délai ou d'une erreur non transitoire.
type UIInconclusiveReport struct {
	Status    string             `json:"status"`
	Candidate json.RawMessage    `json:"candidate"`
	Journeys  []UIJourneySummary `json:"journeys"`
	Reason    string             `json:"reason"`
}

// UIReport est le rapport nominal complet envoyé à POST /api/worker/ui-report.
type UIReport struct {
	Status                string             `json:"status"`
	Candidate             json.RawMessage    `json:"candidate"`
	Journeys              []UIJourneySummary `json:"journeys"`
	ConsoleErrors         []string           `json:"console_errors"`
	ConsoleErrorsBlocking bool               `json:"console_errors_blocking"`
	StepsObserved         int                `json:"steps_observed"`
}

// BuildPlaywrightMCPConfig génère la configuration MCP Playwright attendue par OpenHands.
func BuildPlaywrightMCPConfig(targetOrigin, outDir, browsersPath string) map[string]openhands.MCPServerConfig {
	if browsersPath == "" {
		browsersPath = defaultPlaywrightBrowsersPath
	}
	return map[string]openhands.MCPServerConfig{
		"playwright": {
			Command: "playwright-mcp",
			Args: []string{
				"--headless",
				"--isolated",
				"--no-sandbox",
				"--browser",
				"chromium",
				"--allowed-origins",
				targetOrigin,
				"--output-dir",
				outDir,
			},
			Env: map[string]string{
				"PLAYWRIGHT_BROWSERS_PATH": browsersPath,
			},
		},
	}
}

// RecordEvent sépare les preuves du navigateur du rapport textuel émis par l'assistant (parité run_ui_agent.py).
func RecordEvent(observations *[]Observation, ev openhands.Event) {
	source := ev.Source
	if source == "" {
		source = "unknown"
	}
	rawText := string(ev.Raw)
	if rawText == "" {
		if ev.ObservationText != "" {
			rawText = ev.ObservationText
		} else {
			rawText = "{}"
		}
	}
	*observations = append(*observations, Observation{Source: source, Text: rawText})
	if source != "agent" {
		return
	}
	if ev.ActionMessage != "" {
		*observations = append(*observations, Observation{Source: "agent-report", Text: ev.ActionMessage})
	}
	if ev.AssistantText != "" {
		*observations = append(*observations, Observation{Source: "agent-report", Text: ev.AssistantText})
	}
}

// ParseReport extrait le dernier bloc <report>{json}</report> valide écrit par l'agent (jamais par nos propres messages).
func ParseReport(observations []Observation) *DeclaredUIReport {
	// Source privilégiée : texte brut issu de action.message ou llm_message.content (source "agent-report").
	var plainParts []string
	for _, obs := range observations {
		if obs.Source == "agent-report" {
			plainParts = append(plainParts, obs.Text)
		}
	}
	if rep := findLastValidReport(strings.Join(plainParts, "\n")); rep != nil {
		return rep
	}

	// Repli historique : dump JSON brut des événements source "agent" avec dés-échappement \n et \".
	var agentParts []string
	for _, obs := range observations {
		if obs.Source == "agent" {
			agentParts = append(agentParts, obs.Text)
		}
	}
	agentText := strings.Join(agentParts, "\n")
	agentText = strings.ReplaceAll(agentText, `\n`, "\n")
	agentText = strings.ReplaceAll(agentText, `\"`, `"`)
	return findLastValidReport(agentText)
}

type rawDeclaredJourney struct {
	ID           json.RawMessage `json:"id"`
	Executed     json.RawMessage `json:"executed"`
	Observations json.RawMessage `json:"observations"`
	Screenshots  json.RawMessage `json:"screenshots"`
}

type rawDeclaredReport struct {
	Status        json.RawMessage `json:"status"`
	Journeys      json.RawMessage `json:"journeys"`
	ConsoleErrors json.RawMessage `json:"console_errors"`
}

func decodeStringListLenient(raw json.RawMessage) []string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil
	}
	var items []json.RawMessage
	if json.Unmarshal(trimmed, &items) != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		var s string
		if json.Unmarshal(item, &s) == nil {
			out = append(out, s)
		}
	}
	return out
}

func findLastValidReport(text string) *DeclaredUIReport {
	matches := reportTagRe.FindAllStringSubmatch(text, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		block := bytes.TrimSpace([]byte(matches[i][1]))
		if len(block) == 0 || block[0] != '{' {
			continue
		}
		var raw rawDeclaredReport
		if err := unmarshalJSONLenient(block, &raw); err != nil {
			continue
		}
		var st string
		if json.Unmarshal(raw.Status, &st) != nil {
			continue
		}
		if st != "pass" && st != "fail" && st != "inconclusive" {
			continue
		}
		rep := &DeclaredUIReport{
			Status:        st,
			ConsoleErrors: decodeStringListLenient(raw.ConsoleErrors),
		}
		jTrimmed := bytes.TrimSpace(raw.Journeys)
		if len(jTrimmed) > 0 && jTrimmed[0] == '[' {
			var rawJourneys []json.RawMessage
			if json.Unmarshal(jTrimmed, &rawJourneys) == nil {
				for _, rj := range rawJourneys {
					var dj rawDeclaredJourney
					if json.Unmarshal(rj, &dj) != nil {
						continue
					}
					var id, obsText string
					var executed bool
					_ = json.Unmarshal(dj.ID, &id)
					_ = json.Unmarshal(dj.Executed, &executed)
					_ = json.Unmarshal(dj.Observations, &obsText)
					rep.Journeys = append(rep.Journeys, DeclaredJourneyReport{
						ID:           id,
						Executed:     executed,
						Observations: obsText,
						Screenshots:  decodeStringListLenient(dj.Screenshots),
					})
				}
			}
		}
		return rep
	}
	return nil
}

// unmarshalJSONLenient reproduit `json.loads(block, strict=False)` de Python en tolérant les caractères
// de contrôle bruts (\n, \r, \t) à l'intérieur des littéraux de chaîne JSON.
func unmarshalJSONLenient(data []byte, dst any) error {
	if err := json.Unmarshal(data, dst); err == nil {
		return nil
	}
	sanitized := escapeControlCharsInStrings(data)
	return json.Unmarshal(sanitized, dst)
}

func escapeControlCharsInStrings(data []byte) []byte {
	var out bytes.Buffer
	out.Grow(len(data) + 16)
	inStr := false
	escaped := false
	for _, b := range data {
		if !inStr {
			if b == '"' {
				inStr = true
			}
			out.WriteByte(b)
			continue
		}
		if escaped {
			escaped = false
			out.WriteByte(b)
			continue
		}
		switch b {
		case '\\':
			escaped = true
			out.WriteByte(b)
		case '"':
			inStr = false
			out.WriteByte(b)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			if b < 0x20 {
				_, _ = fmt.Fprintf(&out, `\u%04x`, b)
			} else {
				out.WriteByte(b)
			}
		}
	}
	return out.Bytes()
}

// DiagnoseReport explique pourquoi ParseReport n'a pas trouvé de rapport valide (compteurs par source et erreur JSON).
func DiagnoseReport(observations []Observation) string {
	counts := make(map[string]int)
	var plainParts, agentParts []string
	for _, obs := range observations {
		counts[obs.Source]++
		switch obs.Source {
		case "agent-report":
			plainParts = append(plainParts, obs.Text)
		case "agent":
			agentParts = append(agentParts, obs.Text)
		}
	}

	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sourceEntries := make([]string, len(keys))
	for i, k := range keys {
		sourceEntries[i] = fmt.Sprintf("'%s': %d", k, counts[k])
	}
	sourcesStr := "{" + strings.Join(sourceEntries, ", ") + "}"

	matches := reportTagRe.FindAllStringSubmatch(strings.Join(plainParts, "\n"), -1)
	if len(matches) == 0 {
		agentText := strings.Join(agentParts, "\n")
		agentText = strings.ReplaceAll(agentText, `\n`, "\n")
		agentText = strings.ReplaceAll(agentText, `\"`, `"`)
		matches = reportTagRe.FindAllStringSubmatch(agentText, -1)
	}

	detail := fmt.Sprintf("sources=%s blocs<report>=%d", sourcesStr, len(matches))
	if len(matches) > 0 {
		lastBlock := matches[len(matches)-1][1]
		trimmed := bytes.TrimSpace([]byte(lastBlock))
		var obj any
		if err := json.Unmarshal(trimmed, &obj); err != nil {
			excerpt := truncateString(strings.TrimSpace(lastBlock), 120)
			detail += fmt.Sprintf(" ; JSON invalide (%v) extrait=%q", err, excerpt)
		} else if len(trimmed) > 0 && trimmed[0] == '{' {
			var probe struct {
				Status json.RawMessage `json:"status"`
			}
			_ = json.Unmarshal(trimmed, &probe)
			var statusVal any
			if len(probe.Status) > 0 {
				_ = json.Unmarshal(probe.Status, &statusVal)
			}
			detail += fmt.Sprintf(" ; dernier bloc JSON valide mais statut=%#v", statusVal)
		} else {
			detail += " ; dernier bloc n'est pas un objet"
		}
	}
	return detail
}

// FindScreenshots recense les captures (*.png, *.jpeg, *.jpg) dans l'ordre des répertoires (premier trouvé l'emporte).
func FindScreenshots(directories []string) map[string]string {
	found := make(map[string]string)
	exts := []string{"png", "jpeg", "jpg"}
	for _, dir := range directories {
		if dir == "" {
			continue
		}
		for _, ext := range exts {
			paths, err := filepath.Glob(filepath.Join(dir, "*."+ext))
			if err != nil {
				continue
			}
			sort.Strings(paths)
			for _, p := range paths {
				base := filepath.Base(p)
				if _, exists := found[base]; !exists {
					found[base] = p
				}
			}
		}
	}
	return found
}

// AttributeScreenshots rattache les captures sur disque aux parcours attendus :
// 1. « nom » (citée dans le rapport et présente sur disque, ou préfixée par l'id du parcours) ;
// 2. « ordre » (repli chronologique sur mtime, puis nom).
func AttributeScreenshots(journeys []JourneySpec, declaredByID map[string]DeclaredJourneyReport, files map[string]string) map[string]AttributedScreenshots {
	result := make(map[string]AttributedScreenshots, len(journeys))
	used := make(map[string]bool)

	for _, j := range journeys {
		jid := j.ID
		var cited []string
		if decl, ok := declaredByID[jid]; ok {
			for _, name := range decl.Screenshots {
				if _, exists := files[name]; exists {
					cited = append(cited, name)
				}
			}
		}
		shots := cited
		if len(shots) == 0 {
			for name := range files {
				if strings.HasPrefix(name, jid) {
					shots = append(shots, name)
				}
			}
			sort.Strings(shots)
		}
		for _, s := range shots {
			used[s] = true
		}
		attr := "aucune"
		if len(shots) > 0 {
			attr = "nom"
		} else {
			shots = []string{}
		}
		result[jid] = AttributedScreenshots{Screenshots: shots, Attribution: attr}
	}

	type fileEntry struct {
		name  string
		mtime int64
	}
	var remaining []fileEntry
	for name, path := range files {
		if used[name] {
			continue
		}
		var mtime int64
		if st, err := os.Stat(path); err == nil {
			mtime = st.ModTime().UnixNano()
		}
		remaining = append(remaining, fileEntry{name: name, mtime: mtime})
	}
	sort.Slice(remaining, func(i, j int) bool {
		if remaining[i].mtime != remaining[j].mtime {
			return remaining[i].mtime < remaining[j].mtime
		}
		return remaining[i].name < remaining[j].name
	})

	for _, j := range journeys {
		entry := result[j.ID]
		if len(entry.Screenshots) == 0 && len(remaining) > 0 {
			entry.Screenshots = []string{remaining[0].name}
			entry.Attribution = "ordre"
			remaining = remaining[1:]
			result[j.ID] = entry
		}
	}
	return result
}

// BuildUIPrompt construit la consigne d'inspection d'interface identique à run_ui_agent.py.
func BuildUIPrompt(target string, journeys []JourneySpec) string {
	lines := make([]string, len(journeys))
	for i, j := range journeys {
		lines[i] = fmt.Sprintf("- [%s] %s", j.ID, j.Description)
	}
	journeysDescription := strings.Join(lines, "\n")

	return fmt.Sprintf(`Tu inspectes l'application web hébergée à %s à l'aide des outils navigateur (browser_*).
Tu ne disposes d'aucun autre accès système.

Exécute CHAQUE parcours utilisateur ci-dessous, dans l'ordre, sans en omettre aucun :
%s

Consignes pour chaque parcours :
1. Navigue vers la page cible (browser_navigate).
2. Examine le contenu et la structure de la page (browser_snapshot).
3. Réalise les interactions nécessaires (browser_click, browser_type).
4. Prends au moins une capture d'écran via browser_take_screenshot en passant OBLIGATOIREMENT le paramètre filename égal à l'identifiant du parcours suivi de .png (ex : filename « home.png » pour le parcours home), et cite exactement ce nom dans le rapport.
5. Vérifie l'absence d'erreurs critiques dans la console (browser_console_messages).

Pour terminer, appelle l'outil finish : son message doit contenir UNIQUEMENT le bloc ci-dessous, sans autre texte.
Sans ce bloc, l'inspection est considérée comme non exécutée, même si tous les parcours ont été faits.
Conclus obligatoirement par UN SEUL bloc JSON strict entouré des balises <report> et </report> :
{
  "status": "pass|fail|inconclusive",
  "journeys": [
    {
      "id": "identifiant-du-parcours",
      "executed": true,
      "observations": "description de ce qui a été constaté",
      "screenshots": ["capture.png"]
    }
  ],
  "console_errors": ["erreur 1"]
}

Indique "fail" uniquement si un dysfonctionnement est avéré ; "inconclusive" si un obstacle technique a empêché la vérification.`, target, journeysDescription)
}

type uiReminderJourney struct {
	ID           string   `json:"id"`
	Executed     string   `json:"executed"`
	Observations string   `json:"observations"`
	Screenshots  []string `json:"screenshots"`
}

type uiReminderTemplate struct {
	Status        string              `json:"status"`
	Journeys      []uiReminderJourney `json:"journeys"`
	ConsoleErrors []string            `json:"console_errors"`
}

// BuildUIReminder construit le message de rappel envoyé lorsque l'agent omet le bloc <report>.
func BuildUIReminder(journeys []JourneySpec) string {
	jItems := make([]uiReminderJourney, len(journeys))
	for i, j := range journeys {
		jItems[i] = uiReminderJourney{
			ID:           j.ID,
			Executed:     "true|false",
			Observations: "...",
			Screenshots:  []string{"..."},
		}
	}
	tplObj := uiReminderTemplate{
		Status:        "pass|fail|inconclusive",
		Journeys:      jItems,
		ConsoleErrors: []string{},
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	_ = enc.Encode(tplObj)
	reportTemplate := "<report>\n" + strings.TrimSuffix(buf.String(), "\n") + "\n</report>"

	return "Ta réponse finale ne contient pas le rapport obligatoire. Ne refais aucune action navigateur. " +
		"Appelle maintenant l'outil finish avec pour message UNIQUEMENT le bloc suivant, rempli avec ce que tu as " +
		"réellement constaté (JSON strict : true/false sans guillemets, un seul statut, noms exacts des captures prises) :\n" +
		reportTemplate
}

// UIAgentRequest contient la configuration de conversation pour l'agent UI.
type UIAgentRequest struct {
	WorkDir          string
	OutDir           string
	Model            string
	BaseURL          string
	APIKey           string
	MCPConfig        map[string]openhands.MCPServerConfig
	FilterToolsRegex string
}

// UIAgentSession représente une conversation UI multi-tours ouverte auprès d'OpenHands.
type UIAgentSession interface {
	SendTurn(ctx context.Context, message string, onEvent func(openhands.Event)) error
	Close() error
}

// UIAgentStarter démarre le moteur OpenHands et ouvre la conversation UI.
type UIAgentStarter interface {
	StartUISession(ctx context.Context, req UIAgentRequest) (UIAgentSession, error)
}

// OpenHandsUIStarter implémente UIAgentStarter via openhands-agent-server éphémère (HTTP/WS).
type OpenHandsUIStarter struct {
	ServerConfig openhands.ServerConfig
}

type openHandsUISession struct {
	srv  *openhands.ManagedServer
	sess *openhands.Session
}

func (s *openHandsUISession) SendTurn(ctx context.Context, message string, onEvent func(openhands.Event)) error {
	_, err := s.sess.RunTurn(ctx, message, onEvent)
	return err
}

func (s *openHandsUISession) Close() error {
	return s.srv.Stop()
}

func (st OpenHandsUIStarter) StartUISession(ctx context.Context, req UIAgentRequest) (UIAgentSession, error) {
	srvCfg := st.ServerConfig
	// Fait tourner openhands-agent-server et playwright-mcp dans OutDir : playwright-mcp
	// écrit les captures nommées (ex. home.png) dans son répertoire courant.
	if srvCfg.WorkDir == "" && req.OutDir != "" {
		srvCfg.WorkDir = req.OutDir
	}
	srv, err := openhands.StartServer(ctx, srvCfg)
	if err != nil {
		return nil, err
	}
	client := srv.Client()
	convID, err := client.CreateConversation(ctx, openhands.CreateConversationRequest{
		Agent: openhands.AgentConfig{
			LLM: openhands.LLMConfig{
				UsageID: "mca-ui",
				Model:   formatModelIdentifier(req.Model),
				BaseURL: req.BaseURL,
				APIKey:  req.APIKey,
				Timeout: 300,
			},
			Tools:            []openhands.ToolSpec{}, // Aucun terminal ni éditeur local
			MCPConfig:        req.MCPConfig,
			FilterToolsRegex: req.FilterToolsRegex,
		},
		Workspace: openhands.WorkspaceConfig{
			Kind:       "LocalWorkspace",
			WorkingDir: req.WorkDir,
		},
	})
	if err != nil {
		_ = srv.Stop()
		return nil, err
	}
	return &openHandsUISession{
		srv:  srv,
		sess: openhands.NewSession(client, convID),
	}, nil
}

// UIConfig regroupe la configuration et les dépendances injectables du worker UI (C-067).
type UIConfig struct {
	ControllerURL      string
	Token              string
	BaseURL            string
	Model              string
	APIKey             string
	TargetURL          string
	Candidate          json.RawMessage
	Journeys           []JourneySpec
	Timeout            time.Duration
	OutDir             string
	WorkDir            string
	Cwd                string
	PlaywrightBrowsers string
	MaxArtifacts       int
	KeepOutDir         bool
	OpenHands          openhands.ServerConfig
	HTTPClient         *http.Client
	AgentStarter       UIAgentStarter
	SkipPurgeEnv       bool
	Stdout             io.Writer
	Stderr             io.Writer
}

// UIConfigFromEnv charge la configuration du worker UI depuis l'environnement du Job Kubernetes.
func UIConfigFromEnv() (UIConfig, error) {
	cfg := UIConfig{
		ControllerURL:      strings.TrimRight(os.Getenv("MCA_URL"), "/"),
		Token:              os.Getenv("MCA_JOB_TOKEN"),
		BaseURL:            os.Getenv("OMLX_BASE_URL"),
		Model:              os.Getenv("OMLX_MODEL"),
		APIKey:             os.Getenv("OMLX_API_KEY"),
		TargetURL:          strings.TrimRight(os.Getenv("TARGET_URL"), "/"),
		Timeout:            defaultUITimeout,
		OutDir:             defaultUIOutDir,
		WorkDir:            defaultUIWorkDir,
		PlaywrightBrowsers: os.Getenv("PLAYWRIGHT_BROWSERS_PATH"),
		MaxArtifacts:       DefaultMaxUIArtifacts,
		OpenHands:          openhands.ServerConfigFromEnv(),
		Stdout:             os.Stdout,
		Stderr:             os.Stderr,
	}
	if cfg.PlaywrightBrowsers == "" {
		cfg.PlaywrightBrowsers = defaultPlaywrightBrowsersPath
	}
	if v := strings.TrimSpace(os.Getenv("MCA_UI_OUT_DIR")); v != "" {
		cfg.OutDir = v
	}
	if v := strings.TrimSpace(os.Getenv("MCA_WORK_DIR")); v != "" {
		cfg.WorkDir = v
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_TIMEOUT_SECONDS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("AGENT_TIMEOUT_SECONDS invalide : %q", v)
		}
		cfg.Timeout = time.Duration(n) * time.Second
	}

	for _, req := range []struct {
		name string
		val  string
	}{
		{"MCA_JOB_TOKEN", cfg.Token},
		{"OMLX_BASE_URL", cfg.BaseURL},
		{"OMLX_MODEL", cfg.Model},
		{"OMLX_API_KEY", cfg.APIKey},
		{"TARGET_URL", cfg.TargetURL},
	} {
		if req.val == "" {
			return cfg, fmt.Errorf("variable d'environnement obligatoire manquante : %s", req.name)
		}
	}

	rawCand := strings.TrimSpace(os.Getenv("CANDIDATE"))
	if rawCand == "" {
		return cfg, fmt.Errorf("variable d'environnement obligatoire manquante : CANDIDATE")
	}
	if !json.Valid([]byte(rawCand)) || rawCand[0] != '{' {
		return cfg, fmt.Errorf("CANDIDATE JSON invalide : objet JSON attendu")
	}
	cfg.Candidate = json.RawMessage(rawCand)

	rawJourneys := os.Getenv("JOURNEYS")
	if rawJourneys == "" {
		return cfg, fmt.Errorf("variable d'environnement obligatoire manquante : JOURNEYS")
	}
	if err := json.Unmarshal([]byte(rawJourneys), &cfg.Journeys); err != nil {
		return cfg, fmt.Errorf("JOURNEYS JSON invalide : %w", err)
	}

	if cwd, err := os.Getwd(); err == nil {
		cfg.Cwd = cwd
	}
	return cfg, nil
}

// RunUI exécute le cycle complet d'inspection visuelle/fonctionnelle UI (C-067) et retourne le code de sortie Unix.
func RunUI(ctx context.Context, cfg UIConfig) int {
	stdout := cfg.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	if cfg.OutDir == "" {
		cfg.OutDir = defaultUIOutDir
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = defaultUIWorkDir
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultUITimeout
	}
	if cfg.MaxArtifacts <= 0 {
		cfg.MaxArtifacts = DefaultMaxUIArtifacts
	}
	if cfg.Cwd == "" {
		if wd, err := os.Getwd(); err == nil {
			cfg.Cwd = wd
		}
	}
	if len(bytes.TrimSpace(cfg.Candidate)) == 0 {
		cfg.Candidate = json.RawMessage("{}")
	}
	starter := cfg.AgentStarter
	if starter == nil {
		starter = OpenHandsUIStarter{ServerConfig: cfg.OpenHands}
	}

	ctrl := NewControllerClient(cfg.ControllerURL, cfg.Token)
	if cfg.HTTPClient != nil {
		ctrl.HTTPClient = cfg.HTTPClient
	}

	sendUIReport := func(payload any) {
		status, body, err := ctrl.Do(context.Background(), http.MethodPost, "/api/worker/ui-report", "", payload, nil, 120*time.Second)
		if err != nil {
			Log(stdout, fmt.Sprintf("Rapport d'inspection UI transmis au contrôleur : erreur %v", err))
			return
		}
		preview := truncateString(string(body), 200)
		Log(stdout, fmt.Sprintf("Rapport d'inspection UI transmis au contrôleur : HTTP %d %q", status, preview))
	}

	// 1. Préflight LLM
	if ok, reason := LLMPreflight(ctx, cfg.HTTPClient, cfg.BaseURL, cfg.APIKey, cfg.Model); !ok {
		sendUIReport(UIInfraReport{
			Status:    "infra",
			Reason:    reason,
			Candidate: cfg.Candidate,
		})
		return 0
	}

	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		sendUIReport(UIInfraReport{
			Status:    "infra",
			Reason:    fmt.Sprintf("Création du dossier temporaire impossible : %v", err),
			Candidate: cfg.Candidate,
		})
		return 0
	}
	if !cfg.KeepOutDir {
		defer cleanupDirContents(cfg.OutDir)
	}

	parsedTarget, err := url.Parse(cfg.TargetURL)
	targetOrigin := cfg.TargetURL
	if err == nil && parsedTarget.Scheme != "" && parsedTarget.Host != "" {
		targetOrigin = fmt.Sprintf("%s://%s", parsedTarget.Scheme, parsedTarget.Host)
	}

	mcpConfig := BuildPlaywrightMCPConfig(targetOrigin, cfg.OutDir, cfg.PlaywrightBrowsers)

	if !cfg.SkipPurgeEnv {
		PurgeSecretsFromEnv()
	}

	// 2. Démarrage de la session OpenHands + boucle principale et rappels <report>
	runCtx, cancelRun := context.WithTimeout(ctx, cfg.Timeout)
	defer cancelRun()

	sess, err := starter.StartUISession(runCtx, UIAgentRequest{
		WorkDir:          cfg.WorkDir,
		OutDir:           cfg.OutDir,
		Model:            cfg.Model,
		BaseURL:          cfg.BaseURL,
		APIKey:           cfg.APIKey,
		MCPConfig:        mcpConfig,
		FilterToolsRegex: AllowedUIToolsRegex,
	})
	if err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			sendUIReport(UIInconclusiveReport{
				Status:    "inconclusive",
				Candidate: cfg.Candidate,
				Journeys:  []UIJourneySummary{},
				Reason:    fmt.Sprintf("Délai maximal alloué dépassé (%ds)", int(cfg.Timeout.Seconds())),
			})
			return 0
		}
		if openhands.IsInfraError(err) {
			sendUIReport(UIInfraReport{
				Status:    "infra",
				Reason:    fmt.Sprintf("Erreur LLM transitoire : %s", openhands.ErrorTypeName(err)),
				Candidate: cfg.Candidate,
			})
			return 0
		}
		sendUIReport(UIInconclusiveReport{
			Status:    "inconclusive",
			Candidate: cfg.Candidate,
			Journeys:  []UIJourneySummary{},
			Reason:    openhands.ErrorTypeName(err),
		})
		return 0
	}
	defer func() { _ = sess.Close() }()

	var observations []Observation
	onEvent := func(ev openhands.Event) {
		RecordEvent(&observations, ev)
	}

	prompt := BuildUIPrompt(cfg.TargetURL, cfg.Journeys)
	agentErr := sess.SendTurn(runCtx, prompt, onEvent)

	reminder := BuildUIReminder(cfg.Journeys)
	for i := 0; i < UIReportRetries; i++ {
		if agentErr != nil || runCtx.Err() != nil || ParseReport(observations) != nil {
			break
		}
		Log(stdout, "Rapport <report> absent : rappel envoyé à l'agent ("+DiagnoseReport(observations)+")")
		agentErr = sess.SendTurn(runCtx, reminder, onEvent)
	}

	// 3. Gestion du dépassement de délai ou d'une erreur d'exécution
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		sendUIReport(UIInconclusiveReport{
			Status:    "inconclusive",
			Candidate: cfg.Candidate,
			Journeys:  []UIJourneySummary{},
			Reason:    fmt.Sprintf("Délai maximal alloué dépassé (%ds)", int(cfg.Timeout.Seconds())),
		})
		return 0
	}

	if agentErr != nil {
		if openhands.IsInfraError(agentErr) {
			sendUIReport(UIInfraReport{
				Status:    "infra",
				Reason:    fmt.Sprintf("Erreur LLM transitoire : %s", openhands.ErrorTypeName(agentErr)),
				Candidate: cfg.Candidate,
			})
			return 0
		}
		sendUIReport(UIInconclusiveReport{
			Status:    "inconclusive",
			Candidate: cfg.Candidate,
			Journeys:  []UIJourneySummary{},
			Reason:    openhands.ErrorTypeName(agentErr),
		})
		return 0
	}

	// 4. Extraction du rapport et des traces déterministes du navigateur
	declaredReport := ParseReport(observations)
	if declaredReport == nil {
		declaredReport = &DeclaredUIReport{}
	}

	var envTexts []string
	for _, obs := range observations {
		if obs.Source == "environment" {
			envTexts = append(envTexts, obs.Text)
		}
	}
	toolText := strings.Join(envTexts, "\n")

	// 5. Téléversement des captures dans l'ordre alphabétique (plafond 40)
	allScreenshots := FindScreenshots([]string{cfg.OutDir, cfg.Cwd})
	sortedNames := make([]string, 0, len(allScreenshots))
	for name := range allScreenshots {
		sortedNames = append(sortedNames, name)
	}
	sort.Strings(sortedNames)
	if len(sortedNames) > cfg.MaxArtifacts {
		sortedNames = sortedNames[:cfg.MaxArtifacts]
	}

	uploadedFiles := make(map[string]string, len(sortedNames))
	for _, name := range sortedNames {
		path := allScreenshots[name]
		data, err := os.ReadFile(path)
		if err != nil {
			Log(stdout, fmt.Sprintf("Capture illisible ignorée (%s) : %v", name, err))
			continue
		}
		_, _, err = ctrl.Do(
			context.Background(),
			http.MethodPost,
			"/api/worker/ui-artifact",
			"?name="+url.QueryEscape(name),
			nil,
			data,
			120*time.Second,
		)
		if err != nil {
			Log(stdout, fmt.Sprintf("Échec téléversement capture %s : %v", name, err))
			continue
		}
		uploadedFiles[name] = path
	}

	// 6. Recalcul déterministe des vérifications attendues (must_observe) et attribution des captures
	declaredByID := make(map[string]DeclaredJourneyReport, len(declaredReport.Journeys))
	for _, item := range declaredReport.Journeys {
		if item.ID != "" {
			declaredByID[item.ID] = item
		}
	}

	attributed := AttributeScreenshots(cfg.Journeys, declaredByID, uploadedFiles)
	journeysSummary := make([]UIJourneySummary, 0, len(cfg.Journeys))

	for _, expected := range cfg.Journeys {
		jid := expected.ID
		reportData, hasReport := declaredByID[jid]
		attr := attributed[jid]
		shots := attr.Screenshots
		if shots == nil {
			shots = []string{}
		}

		checks := make([]UICheck, 0, len(expected.MustObserve))
		for _, needle := range expected.MustObserve {
			checks = append(checks, UICheck{
				Text:  needle,
				Found: strings.Contains(toolText, needle),
			})
		}

		executed := false
		obsText := ""
		if hasReport {
			executed = reportData.Executed
			obsText = truncateString(reportData.Observations, 500)
		}

		journeysSummary = append(journeysSummary, UIJourneySummary{
			ID:           jid,
			Executed:     executed,
			Checks:       checks,
			Observations: obsText,
			Screenshots:  shots,
			Attribution:  attr.Attribution,
		})
	}

	// 7. Filtrage des erreurs console (hors favicon), plafond 20
	consoleErrors := make([]string, 0)
	for _, errMsg := range declaredReport.ConsoleErrors {
		if strings.Contains(strings.ToLower(errMsg), "favicon") {
			continue
		}
		consoleErrors = append(consoleErrors, errMsg)
	}
	consoleBlocking := len(consoleErrors) > 0
	if len(consoleErrors) > 20 {
		consoleErrors = consoleErrors[:20]
	}

	reportStatus := declaredReport.Status
	if reportStatus == "" {
		reportStatus = "inconclusive"
	}

	sendUIReport(UIReport{
		Status:                reportStatus,
		Candidate:             cfg.Candidate,
		Journeys:              journeysSummary,
		ConsoleErrors:         consoleErrors,
		ConsoleErrorsBlocking: consoleBlocking,
		StepsObserved:         len(observations),
	})
	return 0
}

func cleanupDirContents(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		_ = os.RemoveAll(filepath.Join(dir, entry.Name()))
	}
}
