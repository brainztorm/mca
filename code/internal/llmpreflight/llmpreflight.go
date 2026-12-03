// Package llmpreflight est le portage Go de `internal/llmpreflight` (MCA-389, lot 4, contrat C-065) : contrôle de bout en
// bout du serveur de modèle compatible OpenAI (liste des modèles, complétion minimale, appel d'outil).
//
// Codes de sortie (MCA-371) : 0 tout est bon ; 3 serveur indisponible (arrêté, injoignable, clé refusée ou absente) ; 1 tout autre échec.
// Jamais le texte d'une erreur réseau (il peut citer l'en-tête, donc la clé) : seulement sa catégorie.
package llmpreflight

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// ExitUnavailable est le code « le modèle n'est pas disponible » lu par le Day-0.
const ExitUnavailable = 3

var illegalHeader = regexp.MustCompile(`\n[^ \t]|\r[^ \t\n]|\n$|\r$`)

// Preflight porte les paramètres d'un contrôle.
type Preflight struct {
	BaseURL string
	APIKey  string
	Models  []string
	Out     io.Writer
	Timeout time.Duration
}

type modelsResponse struct {
	Data []modelEntry `json:"data"`
}

type modelEntry struct {
	ID string `json:"id"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatToolParamProp struct {
	Type string `json:"type"`
}

type chatToolParams struct {
	Type       string                       `json:"type"`
	Properties map[string]chatToolParamProp `json:"properties"`
	Required   []string                     `json:"required"`
}

type chatToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  chatToolParams `json:"parameters"`
}

type chatTool struct {
	Type     string           `json:"type"`
	Function chatToolFunction `json:"function"`
}

type chatToolChoiceFunc struct {
	Name string `json:"name"`
}

type chatToolChoice struct {
	Type     string             `json:"type"`
	Function chatToolChoiceFunc `json:"function"`
}

type chatCompletionRequest struct {
	Model      string          `json:"model"`
	MaxTokens  int             `json:"max_tokens"`
	Tools      []chatTool      `json:"tools,omitempty"`
	ToolChoice *chatToolChoice `json:"tool_choice,omitempty"`
	Messages   []chatMessage   `json:"messages"`
}

type chatCompletionResponse struct {
	Choices []chatChoice `json:"choices"`
}

type chatChoice struct {
	Message chatChoiceMessage `json:"message"`
}

type chatChoiceMessage struct {
	ToolCalls []json.RawMessage `json:"tool_calls"`
}

// LoadEnvDefaults charge `config/mca.env` pour les variables absentes de l'environnement (comme la version Python), en cherchant le
// fichier d'abord au-dessus de l'exécutable (copie de travail du projet), puis dans le dossier courant.
func LoadEnvDefaults(exePath string) {
	var candidates []string
	for d := filepath.Dir(exePath); d != "/" && d != "."; d = filepath.Dir(d) {
		candidates = append(candidates, filepath.Join(d, "config", "mca.env"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "config", "mca.env"))
	}
	for _, path := range candidates {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		home, _ := os.UserHomeDir()
		if h := os.Getenv("HOME"); h != "" {
			home = h
		}
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
				continue
			}
			key, val, _ := strings.Cut(line, "=")
			key = strings.TrimSpace(key)
			val = strings.Trim(strings.TrimSpace(val), "\"'")
			val = strings.ReplaceAll(val, "${HOME}", home)
			if _, present := os.LookupEnv(key); !present && val != "" {
				_ = os.Setenv(key, val)
			}
		}
		_ = f.Close()
		return
	}
}

// FromEnv lit les paramètres de l'environnement, avec les mêmes replis que la version Python.
func FromEnv(out io.Writer) *Preflight {
	p := &Preflight{Out: out, Timeout: 180 * time.Second}
	p.BaseURL = strings.TrimRight(envOr("OMLX_BASE_URL", "http://127.0.0.1:8000/v1"), "/")
	p.APIKey = os.Getenv("OMLX_API_KEY")
	if p.APIKey == "" {
		path := os.Getenv("OMLX_API_KEY_FILE")
		if path == "" {
			path = "~/.omlx/api_key"
		}
		if strings.HasPrefix(path, "~") {
			home := os.Getenv("HOME")
			path = filepath.Join(home, strings.TrimPrefix(path, "~"))
		}
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			if b, err := os.ReadFile(path); err == nil {
				p.APIKey = strings.NewReplacer("\r", "", "\n", "").Replace(string(b))
			}
		}
	}
	for _, name := range []string{"OMLX_CODE_MODEL", "OMLX_UI_MODEL"} {
		if v := os.Getenv(name); v != "" {
			p.Models = append(p.Models, v)
		}
	}
	if len(p.Models) == 0 {
		p.Models = []string{"Qwen3.5-9B-MLX-4bit"}
	}
	return p
}

func envOr(name, def string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return def
}

func (p *Preflight) printf(format string, a ...any) { _, _ = fmt.Fprintf(p.Out, format+"\n", a...) }

func encodeASCIIJSON(v any) ([]byte, error) {
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	compact := bytes.TrimSuffix(raw.Bytes(), []byte("\n"))
	var out bytes.Buffer
	out.Grow(len(compact) + 32)
	inStr := false
	escaped := false
	for i := 0; i < len(compact); {
		b := compact[i]
		if !inStr {
			out.WriteByte(b)
			i++
			switch b {
			case '"':
				inStr = true
			case ',', ':':
				out.WriteByte(' ')
			}
			continue
		}
		if escaped {
			out.WriteByte(b)
			escaped = false
			i++
			continue
		}
		if b == '\\' {
			out.WriteByte(b)
			escaped = true
			i++
			continue
		}
		if b == '"' {
			out.WriteByte(b)
			inStr = false
			i++
			continue
		}
		if b < 0x80 {
			out.WriteByte(b)
			i++
			continue
		}
		r, size := utf8.DecodeRune(compact[i:])
		if r <= 0xFFFF {
			_, _ = fmt.Fprintf(&out, `\u%04x`, r)
		} else {
			r1, r2 := utf16.EncodeRune(r)
			_, _ = fmt.Fprintf(&out, `\u%04x\u%04x`, r1, r2)
		}
		i += size
	}
	return out.Bytes(), nil
}

// callResult est la réponse d'un appel : statut HTTP (0 = pas de réponse) et catégorie d'erreur quand il n'y en a pas.
type callResult struct {
	status        int
	errType       string
	headerInvalid bool
}

func (p *Preflight) call(method, path string, payload any, dst any) callResult {
	targetURL := p.BaseURL + path
	var data io.Reader
	if payload != nil {
		encoded, err := encodeASCIIJSON(payload)
		if err != nil {
			return callResult{errType: "ValueError", headerInvalid: true}
		}
		data = bytes.NewReader(encoded)
	}
	auth := "Bearer " + p.APIKey
	if illegalHeader.MatchString(auth) {
		return callResult{errType: "ValueError", headerInvalid: true}
	}
	ctx, cancel := context.WithTimeout(context.Background(), p.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, targetURL, data)
	if err != nil {
		return callResult{errType: "ValueError", headerInvalid: true}
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Transport: &http.Transport{DisableCompression: true, Proxy: nil}}
	resp, err := client.Do(req)
	if err != nil {
		return callResult{errType: errorKind(err)}
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<26))
	if resp.StatusCode >= 400 {
		return callResult{status: resp.StatusCode}
	}
	if err != nil {
		return callResult{errType: errorKind(err)}
	}
	if len(raw) == 0 {
		return callResult{status: resp.StatusCode}
	}
	if !json.Valid(raw) {
		return callResult{errType: "JSONDecodeError", headerInvalid: true} // erreur de valeur : classée « en-tête invalide » comme la référence
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return callResult{errType: "AttributeError"} // corps JSON qui n'est pas un objet : la version Python s'arrête sur une exception non gérée
	}
	if dst != nil {
		_ = json.Unmarshal(trimmed, dst)
	}
	return callResult{status: resp.StatusCode}
}

func errorKind(err error) string {
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return "TimeoutError"
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return "RemoteDisconnected"
	}
	return "URLError"
}

// Run joue les contrôles et rend le code de sortie.
func (p *Preflight) Run() int {
	all := true
	var models modelsResponse
	r := p.call(http.MethodGet, "/models", nil, &models)
	p.printf("1. GET /models -> %d", r.status)
	if r.status == 0 {
		if r.errType == "AttributeError" {
			p.printf("AttributeError : 'list' object has no attribute 'get'")
			return 1
		}
		if r.headerInvalid {
			p.printf("   en-tête d'authentification invalide (%s) : la clé contient un caractère interdit (saut de ligne ?)", r.errType)
			return 1
		}
		p.printf("   oMLX injoignable (%s)", r.errType)
		p.printf("   oMLX INDISPONIBLE : arrêté ou injoignable")
		return ExitUnavailable
	}
	if r.status == http.StatusUnauthorized || r.status == http.StatusForbidden {
		p.printf("   accès refusé (HTTP %d) : clé oMLX refusée ou absente", r.status)
		p.printf("   oMLX INDISPONIBLE : clé refusée ou absente")
		return ExitUnavailable
	}
	if r.status != http.StatusOK {
		p.printf("   oMLX répond mais /models est en erreur (HTTP %d)", r.status)
		return 1
	}
	available := make([]string, 0, len(models.Data))
	for _, m := range models.Data {
		available = append(available, m.ID)
	}
	for _, name := range p.Models {
		present := false
		for _, a := range available {
			present = present || a == name
		}
		word := "ABSENT"
		if present {
			word = "présent"
		}
		p.printf("2. modèle %s: %s", name, word)
		all = all && present
	}
	unique := map[string]bool{}
	for _, m := range p.Models {
		unique[m] = true
	}
	names := make([]string, 0, len(unique))
	for m := range unique {
		names = append(names, m)
	}
	sort.Strings(names)
	for _, name := range names {
		ping := chatCompletionRequest{
			Model:     name,
			MaxTokens: 8,
			Messages:  []chatMessage{{Role: "user", Content: "Réponds: ok"}},
		}
		var pingResp chatCompletionResponse
		r = p.call(http.MethodPost, "/chat/completions", ping, &pingResp)
		hasChoices := r.status == http.StatusOK && len(pingResp.Choices) > 0
		if hasChoices {
			p.printf("3. appel minimal %s: ok", name)
		} else {
			p.printf("3. appel minimal %s: ÉCHEC (%d)", name, r.status)
		}
		all = all && hasChoices

		toolPayload := chatCompletionRequest{
			Model:     name,
			MaxTokens: 512,
			Tools: []chatTool{{
				Type: "function",
				Function: chatToolFunction{
					Name:        "mca_ping",
					Description: "Appelle cet outil avec value='pong'.",
					Parameters: chatToolParams{
						Type: "object",
						Properties: map[string]chatToolParamProp{
							"value": {Type: "string"},
						},
						Required: []string{"value"},
					},
				},
			}},
			ToolChoice: &chatToolChoice{
				Type:     "function",
				Function: chatToolChoiceFunc{Name: "mca_ping"},
			},
			Messages: []chatMessage{{Role: "user", Content: "Appelle l'outil mca_ping avec value='pong'."}},
		}
		var toolResp chatCompletionResponse
		r = p.call(http.MethodPost, "/chat/completions", toolPayload, &toolResp)
		hasTool := r.status == http.StatusOK && len(toolResp.Choices) > 0 && len(toolResp.Choices[0].Message.ToolCalls) > 0
		if hasTool {
			p.printf("4. appel d'outil %s: ok", name)
		} else {
			p.printf("4. appel d'outil %s: ÉCHEC (%d) — le modèle ne sait pas appeler d outils", name, r.status)
		}
		all = all && hasTool
	}
	if all {
		return 0
	}
	return 1
}
