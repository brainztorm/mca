package openhands

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coder/websocket"
)

const (
	defaultPollInterval  = 500 * time.Millisecond
	defaultReadyInterval = 150 * time.Millisecond
)

// LLMConfig configure le modèle OpenAI-compatible utilisé par l'agent OpenHands.
type LLMConfig struct {
	UsageID string `json:"usage_id,omitempty"`
	Model   string `json:"model"`
	BaseURL string `json:"base_url,omitempty"`
	APIKey  string `json:"api_key,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

// ToolSpec identifie un outil exposé à l'agent (ex. terminal, file_editor).
type ToolSpec struct {
	Name   string          `json:"name"`
	Params json.RawMessage `json:"params,omitempty"`
}

// MCPServerConfig décrit un serveur MCP lancé par OpenHands (ex. playwright-mcp).
type MCPServerConfig struct {
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// AgentConfig décrit l'agent OpenHands à instancier pour une conversation.
type AgentConfig struct {
	LLM              LLMConfig                  `json:"llm"`
	Tools            []ToolSpec                 `json:"tools"`
	MCPConfig        map[string]MCPServerConfig `json:"mcp_config,omitempty"`
	FilterToolsRegex string                     `json:"filter_tools_regex,omitempty"`
}

// WorkspaceConfig décrit l'espace de travail local du conteneur.
type WorkspaceConfig struct {
	Kind       string `json:"kind,omitempty"`
	WorkingDir string `json:"working_dir"`
}

// CreateConversationRequest est le corps de POST /api/conversations.
type CreateConversationRequest struct {
	Agent              AgentConfig     `json:"agent"`
	Workspace          WorkspaceConfig `json:"workspace"`
	MaxIterationPerRun int             `json:"max_iteration_per_run,omitempty"`
}

type createConversationResponse struct {
	ID             json.RawMessage `json:"id"`
	ConversationID json.RawMessage `json:"conversation_id"`
}

type setSecretsRequest struct {
	Secrets map[string]string `json:"secrets"`
}

type messageContentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type sendMessageRequest struct {
	Role    string               `json:"role"`
	Content []messageContentPart `json:"content"`
	Run     bool                 `json:"run"`
}

// Event représente un événement reçu d'openhands-agent-server (via WebSocket ou polling HTTP).
type Event struct {
	ID              string
	Kind            string
	Source          string
	ExecutionStatus string
	ActionMessage   string
	AssistantText   string
	ObservationText string
	ErrorType       string
	ErrorCode       string
	ErrorDetail     string
	ErrorStatus     int
	Raw             json.RawMessage
}

// TurnResult synthétise la fin d'un tour d'exécution dans une conversation OpenHands.
type TurnResult struct {
	ExecutionStatus     string
	FinalText           string
	Events              []Event
	UsedPollingFallback bool
}

// Client communique avec openhands-agent-server en REST et WebSocket.
type Client struct {
	BaseURL          string
	SessionAPIKey    string
	HTTPClient       *http.Client
	PollInterval     time.Duration
	ReadyInterval    time.Duration
	DisableWebSocket bool
}

// NewClient crée un client OpenHands prêt à l'emploi.
func NewClient(baseURL, sessionAPIKey string) *Client {
	return &Client{
		BaseURL:       strings.TrimRight(baseURL, "/"),
		SessionAPIKey: sessionAPIKey,
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		PollInterval:  defaultPollInterval,
		ReadyInterval: defaultReadyInterval,
	}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func (c *Client) pollInterval() time.Duration {
	if c.PollInterval > 0 {
		return c.PollInterval
	}
	return defaultPollInterval
}

func (c *Client) readyInterval() time.Duration {
	if c.ReadyInterval > 0 {
		return c.ReadyInterval
	}
	return defaultReadyInterval
}

func (c *Client) authHeader() http.Header {
	h := make(http.Header)
	if c.SessionAPIKey != "" {
		h.Set("X-Session-API-Key", c.SessionAPIKey)
	}
	return h
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, op string) (int, []byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(payload); err != nil {
			return 0, nil, fmt.Errorf("%s: marshal: %w", op, err)
		}
		bodyReader = bytes.NewReader(buf.Bytes())
	}

	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.SessionAPIKey != "" {
		req.Header.Set("X-Session-API-Key", c.SessionAPIKey)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, respBody, nil
}

// WaitReady attend que GET /ready réponde HTTP 200 (ou échoue si exitCh signale la fin du sous-processus).
func (c *Client) WaitReady(ctx context.Context, exitCh <-chan error) error {
	interval := c.readyInterval()
	var lastErr error
	for {
		status, body, err := c.doJSON(ctx, http.MethodGet, "/ready", nil, "WaitReady")
		if err == nil && status == http.StatusOK {
			return nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = ParseAPIError(status, body, "WaitReady")
		}

		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			if lastErr != nil && !errors.Is(ctx.Err(), context.Canceled) {
				return fmt.Errorf("openhands-agent-server indisponible (%w) : %w", lastErr, ctx.Err())
			}
			return ctx.Err()
		case exitErr, ok := <-exitCh:
			timer.Stop()
			if ok && exitErr != nil {
				return &APIError{Operation: "WaitReady", ErrorType: "ServerExited", Message: fmt.Sprintf("openhands-agent-server arrêté prématurément : %v", exitErr), Err: exitErr}
			}
			return &APIError{Operation: "WaitReady", ErrorType: "ServerExited", Message: "openhands-agent-server arrêté prématurément"}
		case <-timer.C:
		}
	}
}

// CreateConversation crée une nouvelle conversation (POST /api/conversations) et retourne son identifiant.
func (c *Client) CreateConversation(ctx context.Context, req CreateConversationRequest) (string, error) {
	if req.Agent.Tools == nil {
		req.Agent.Tools = []ToolSpec{}
	}
	status, body, err := c.doJSON(ctx, http.MethodPost, "/api/conversations", req, "CreateConversation")
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", ParseAPIError(status, body, "CreateConversation")
	}
	var parsed createConversationResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", &APIError{Operation: "CreateConversation", ErrorType: "InvalidJSON", Message: err.Error()}
	}
	id := rawToString(parsed.ID)
	if id == "" {
		id = rawToString(parsed.ConversationID)
	}
	if id == "" {
		return "", &APIError{Operation: "CreateConversation", ErrorType: "MissingID", Message: "réponse sans identifiant de conversation"}
	}
	return id, nil
}

// SetSecrets injecte les secrets de conversation (POST /api/conversations/{id}/secrets) si non vide.
func (c *Client) SetSecrets(ctx context.Context, conversationID string, secrets map[string]string) error {
	if len(secrets) == 0 {
		return nil
	}
	path := fmt.Sprintf("/api/conversations/%s/secrets", url.PathEscape(conversationID))
	status, body, err := c.doJSON(ctx, http.MethodPost, path, setSecretsRequest{Secrets: secrets}, "SetSecrets")
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return ParseAPIError(status, body, "SetSecrets")
	}
	return nil
}

// SendMessage publie un message utilisateur et déclenche l'exécution de l'agent (POST /api/conversations/{id}/events).
func (c *Client) SendMessage(ctx context.Context, conversationID, content string) error {
	path := fmt.Sprintf("/api/conversations/%s/events", url.PathEscape(conversationID))
	payload := sendMessageRequest{
		Role:    "user",
		Content: []messageContentPart{{Type: "text", Text: content}},
		Run:     true,
	}
	status, body, err := c.doJSON(ctx, http.MethodPost, path, payload, "SendMessage")
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return ParseAPIError(status, body, "SendMessage")
	}
	return nil
}

// GetEvents lit les événements d'une conversation (GET /api/conversations/{id}/events).
func (c *Client) GetEvents(ctx context.Context, conversationID string) ([]Event, error) {
	path := fmt.Sprintf("/api/conversations/%s/events", url.PathEscape(conversationID))
	status, body, err := c.doJSON(ctx, http.MethodGet, path, nil, "GetEvents")
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, ParseAPIError(status, body, "GetEvents")
	}
	return parseEventList(body)
}

func (c *Client) wsURL(conversationID string) string {
	base := strings.TrimRight(c.BaseURL, "/")
	if strings.HasPrefix(base, "https://") {
		base = "wss://" + strings.TrimPrefix(base, "https://")
	} else if strings.HasPrefix(base, "http://") {
		base = "ws://" + strings.TrimPrefix(base, "http://")
	}
	return fmt.Sprintf("%s/sockets/events/%s", base, url.PathEscape(conversationID))
}

// Session suit l'état des événements déjà observés pour une conversation multi-tours.
type Session struct {
	Client         *Client
	ConversationID string
	seenIDs        map[string]bool
	seenCount      int
}

// NewSession crée une session de suivi pour conversationID.
func NewSession(client *Client, conversationID string) *Session {
	return &Session{
		Client:         client,
		ConversationID: conversationID,
		seenIDs:        make(map[string]bool),
	}
}

// RunTurn envoie un message puis suit le flux WebSocket (avec repli automatique en polling HTTP) jusqu'à terminaison.
func (s *Session) RunTurn(ctx context.Context, message string, onEvent func(Event)) (*TurnResult, error) {
	result := &TurnResult{}
	var lastErrEvent *Event

	handleEvent := func(ev Event) (done bool, termErr error) {
		result.Events = append(result.Events, ev)
		if ev.ActionMessage != "" {
			result.FinalText = ev.ActionMessage
		} else if ev.AssistantText != "" {
			result.FinalText = ev.AssistantText
		}
		if onEvent != nil {
			onEvent(ev)
		}
		if ev.ErrorDetail != "" || ev.ErrorType != "" || ev.ErrorCode != "" || ev.ErrorStatus > 0 {
			evCopy := ev
			lastErrEvent = &evCopy
		}
		switch strings.ToLower(ev.ExecutionStatus) {
		case "finished", "completed":
			result.ExecutionStatus = "finished"
			return true, nil
		case "stopped":
			result.ExecutionStatus = "stopped"
			return true, nil
		case "error":
			result.ExecutionStatus = "error"
			return true, eventToAPIError(ev, lastErrEvent)
		}
		return false, nil
	}

	var wsConn *websocket.Conn
	usedPolling := false
	if !s.Client.DisableWebSocket {
		dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		conn, resp, err := websocket.Dial(dialCtx, s.Client.wsURL(s.ConversationID), &websocket.DialOptions{
			HTTPHeader: s.Client.authHeader(),
		})
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		cancel()
		if err != nil {
			usedPolling = true
		} else {
			wsConn = conn
			wsConn.SetReadLimit(16 * 1024 * 1024)
		}
	} else {
		usedPolling = true
	}

	if err := s.Client.SendMessage(ctx, s.ConversationID, message); err != nil {
		if wsConn != nil {
			_ = wsConn.CloseNow()
		}
		return result, err
	}

	wsHandledIDs := make(map[string]bool)

	// Phase 1 : écoute WebSocket temps réel
	if wsConn != nil {
		for {
			_, data, err := wsConn.Read(ctx)
			if err != nil {
				_ = wsConn.CloseNow()
				if ctx.Err() != nil {
					return result, ctx.Err()
				}
				usedPolling = true
				break
			}
			ev, ok := parseEvent(data)
			if !ok {
				continue
			}
			if ev.ID != "" {
				if s.seenIDs[ev.ID] {
					continue
				}
				s.seenIDs[ev.ID] = true
				wsHandledIDs[ev.ID] = true
			}
			s.seenCount++
			if done, termErr := handleEvent(ev); done {
				_ = wsConn.CloseNow()
				return result, termErr
			}
		}
	}

	// Phase 2 : repli automatique en polling GET /api/conversations/{id}/events
	result.UsedPollingFallback = usedPolling
	interval := s.Client.pollInterval()
	for {
		events, err := s.Client.GetEvents(ctx, s.ConversationID)
		if err != nil {
			if ctx.Err() != nil {
				return result, ctx.Err()
			}
			return result, err
		}
		for s.seenCount < len(events) {
			ev := events[s.seenCount]
			s.seenCount++
			if ev.ID != "" {
				if wsHandledIDs[ev.ID] {
					continue
				}
				s.seenIDs[ev.ID] = true
			}
			if done, termErr := handleEvent(ev); done {
				return result, termErr
			}
		}

		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return result, ctx.Err()
		case <-timer.C:
		}
	}
}

func eventToAPIError(ev Event, fallback *Event) *APIError {
	src := ev
	if src.ErrorDetail == "" && src.ErrorType == "" && src.ErrorCode == "" && src.ErrorStatus == 0 && fallback != nil {
		src = *fallback
	}
	apiErr := &APIError{
		Operation:  "Conversation",
		StatusCode: src.ErrorStatus,
		ErrorType:  src.ErrorType,
		ErrorCode:  src.ErrorCode,
		Message:    src.ErrorDetail,
	}
	if apiErr.ErrorType == "" && apiErr.ErrorCode == "" && apiErr.Message == "" {
		apiErr.ErrorType = "ConversationError"
		apiErr.Message = "la conversation s'est terminée en erreur"
	}
	return apiErr
}

func parseEventList(body []byte) ([]Event, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil, nil
	}
	var rawList []json.RawMessage
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &rawList); err != nil {
			return nil, &APIError{Operation: "GetEvents", ErrorType: "InvalidJSON", Message: err.Error()}
		}
	} else {
		var wrapper struct {
			Items  []json.RawMessage `json:"items"`
			Events []json.RawMessage `json:"events"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err != nil {
			return nil, &APIError{Operation: "GetEvents", ErrorType: "InvalidJSON", Message: err.Error()}
		}
		if len(wrapper.Items) > 0 {
			rawList = wrapper.Items
		} else {
			rawList = wrapper.Events
		}
	}
	out := make([]Event, 0, len(rawList))
	for _, raw := range rawList {
		if ev, ok := parseEvent(raw); ok {
			out = append(out, ev)
		}
	}
	return out, nil
}

type rawEventAction struct {
	Message string `json:"message"`
}

type rawLLMMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type rawEventExtras struct {
	AgentState      string `json:"agent_state"`
	ExecutionStatus string `json:"execution_status"`
	Reason          string `json:"reason"`
}

type rawStateValue struct {
	ExecutionStatus string `json:"execution_status"`
	AgentState      string `json:"agent_state"`
}

type rawEvent struct {
	ID              json.RawMessage `json:"id"`
	Kind            string          `json:"kind"`
	Type            string          `json:"type"`
	Source          string          `json:"source"`
	ExecutionStatus string          `json:"execution_status"`
	AgentState      string          `json:"agent_state"`
	State           string          `json:"state"`
	Observation     json.RawMessage `json:"observation"`
	Key             string          `json:"key"`
	Value           json.RawMessage `json:"value"`
	Action          *rawEventAction `json:"action"`
	LLMMessage      *rawLLMMessage  `json:"llm_message"`
	Role            string          `json:"role"`
	Content         json.RawMessage `json:"content"`
	Extras          *rawEventExtras `json:"extras"`
	Error           json.RawMessage `json:"error"`
	ErrorType       string          `json:"error_type"`
	Code            json.RawMessage `json:"code"`
	Detail          json.RawMessage `json:"detail"`
	Message         json.RawMessage `json:"message"`
	StatusCode      int             `json:"status_code"`
}

// ParseEvent analyse un objet JSON d'événement OpenHands.
func ParseEvent(raw []byte) (Event, bool) {
	return parseEvent(raw)
}

func parseEvent(raw []byte) (Event, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Event{}, false
	}
	var parsed rawEvent
	if err := json.Unmarshal(trimmed, &parsed); err != nil {
		return Event{}, false
	}

	ev := Event{
		ID:     rawToString(parsed.ID),
		Kind:   parsed.Kind,
		Source: parsed.Source,
		Raw:    unescapeJSONStrings(trimmed),
	}
	if ev.Kind == "" {
		ev.Kind = parsed.Type
	}
	if ev.Source == "" {
		ev.Source = "unknown"
	}

	// 1. Statut d'exécution / AgentStateChangedObservation / ConversationStateUpdateEvent
	ev.ExecutionStatus = extractExecutionStatus(&parsed, ev.Kind)

	// 2. Message de l'action finish : action.message
	if parsed.Action != nil && parsed.Action.Message != "" {
		ev.ActionMessage = parsed.Action.Message
	}

	// 3. Message assistant : llm_message.role == "assistant"
	if parsed.LLMMessage != nil {
		if strings.EqualFold(parsed.LLMMessage.Role, "assistant") {
			ev.AssistantText = extractTextContent(parsed.LLMMessage.Content)
		}
	} else if ev.Source == "agent" && strings.EqualFold(parsed.Role, "assistant") {
		ev.AssistantText = extractTextContent(parsed.Content)
	}

	// 4. Contenu d'observation (ObservationEvent.observation : chaîne, objet {text/content/message} ou JSON brut)
	ev.ObservationText = extractObservationText(parsed.Observation)

	// 5. Informations d'erreur (ConversationErrorEvent, AgentErrorEvent, AgentStateChangedObservation en erreur)
	extractErrorInfo(&parsed, &ev)

	return ev, true
}

func extractExecutionStatus(parsed *rawEvent, kind string) string {
	if parsed.ExecutionStatus != "" {
		return parsed.ExecutionStatus
	}
	if parsed.AgentState != "" {
		return parsed.AgentState
	}
	if parsed.Extras != nil {
		if parsed.Extras.AgentState != "" {
			return parsed.Extras.AgentState
		}
		if parsed.Extras.ExecutionStatus != "" {
			return parsed.Extras.ExecutionStatus
		}
	}
	// ConversationStateUpdateEvent : {"key": "execution_status", "value": "finished"} ou {"value": {"execution_status": "..."}}
	valTrimmed := bytes.TrimSpace(parsed.Value)
	if parsed.Key == "execution_status" {
		if v := rawToString(valTrimmed); v != "" && len(valTrimmed) > 0 && valTrimmed[0] != '{' {
			return v
		}
	}
	if len(valTrimmed) > 0 && valTrimmed[0] == '{' {
		var sv rawStateValue
		if json.Unmarshal(valTrimmed, &sv) == nil {
			if sv.ExecutionStatus != "" {
				return sv.ExecutionStatus
			}
			if sv.AgentState != "" {
				return sv.AgentState
			}
		}
	}
	if strings.EqualFold(kind, "AgentStateChangedObservation") || rawToString(parsed.Observation) == "agent_state_changed" {
		if parsed.State != "" {
			return parsed.State
		}
	}
	return ""
}

type rawObservationPayload struct {
	Text    string          `json:"text"`
	Content json.RawMessage `json:"content"`
	Message string          `json:"message"`
}

func extractObservationText(obs json.RawMessage) string {
	trimmed := bytes.TrimSpace(obs)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	switch trimmed[0] {
	case '"':
		var s string
		if json.Unmarshal(trimmed, &s) == nil {
			return s
		}
	case '{':
		var payload rawObservationPayload
		if json.Unmarshal(trimmed, &payload) == nil {
			if payload.Text != "" {
				return payload.Text
			}
			if txt := extractTextContent(payload.Content); txt != "" {
				return txt
			}
			if payload.Message != "" {
				return payload.Message
			}
		}
	}
	return string(unescapeJSONStrings(trimmed))
}

// unescapeJSONStrings réécrit les littéraux JSON contenant \uXXXX en UTF-8 direct (équivalent
// de `json.dumps(json.loads(...), ensure_ascii=False)` en Python) sans perdre la validité JSON.
func unescapeJSONStrings(raw []byte) []byte {
	if !bytes.Contains(raw, []byte(`\u`)) {
		return append(json.RawMessage(nil), raw...)
	}
	out := make([]byte, 0, len(raw))
	i := 0
	for i < len(raw) {
		if raw[i] != '"' {
			out = append(out, raw[i])
			i++
			continue
		}
		start := i
		i++
		for i < len(raw) {
			if raw[i] == '\\' && i+1 < len(raw) {
				i += 2
				continue
			}
			if raw[i] == '"' {
				i++
				break
			}
			i++
		}
		lit := raw[start:i]
		if !bytes.Contains(lit, []byte(`\u`)) {
			out = append(out, lit...)
			continue
		}
		var s string
		if err := json.Unmarshal(lit, &s); err != nil {
			out = append(out, lit...)
			continue
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(s); err != nil {
			out = append(out, lit...)
			continue
		}
		out = append(out, bytes.TrimSuffix(buf.Bytes(), []byte("\n"))...)
	}
	return out
}

func extractTextContent(content json.RawMessage) string {
	trimmed := bytes.TrimSpace(content)
	if len(trimmed) == 0 {
		return ""
	}
	switch trimmed[0] {
	case '"':
		var s string
		if json.Unmarshal(trimmed, &s) == nil {
			return s
		}
	case '[':
		var parts []messageContentPart
		if json.Unmarshal(trimmed, &parts) == nil {
			var sb strings.Builder
			for _, part := range parts {
				if part.Type == "text" {
					sb.WriteString(part.Text)
				}
			}
			return sb.String()
		}
	}
	return ""
}

func extractErrorInfo(parsed *rawEvent, ev *Event) {
	errTrimmed := bytes.TrimSpace(parsed.Error)
	if len(errTrimmed) > 0 && errTrimmed[0] == '{' {
		var nested rawNestedError
		if json.Unmarshal(errTrimmed, &nested) == nil {
			ev.ErrorType = rawToString(nested.Type)
			ev.ErrorCode = rawToString(nested.Code)
			ev.ErrorDetail = rawToString(nested.Message)
			if ev.ErrorDetail == "" {
				ev.ErrorDetail = rawToString(nested.Detail)
			}
			if nested.StatusCode != 0 {
				ev.ErrorStatus = nested.StatusCode
			}
		}
	}
	if ev.ErrorType == "" {
		ev.ErrorType = parsed.ErrorType
	}
	if ev.ErrorCode == "" {
		ev.ErrorCode = rawToString(parsed.Code)
	}
	if ev.ErrorStatus == 0 && parsed.StatusCode != 0 {
		ev.ErrorStatus = parsed.StatusCode
	}
	if ev.ErrorDetail == "" {
		if d := rawToString(parsed.Detail); d != "" {
			ev.ErrorDetail = d
		} else if len(errTrimmed) > 0 && errTrimmed[0] == '"' {
			if eStr := rawToString(errTrimmed); eStr != "" {
				ev.ErrorDetail = eStr
			}
		} else if strings.Contains(strings.ToLower(ev.Kind), "error") || strings.EqualFold(ev.ExecutionStatus, "error") {
			if msg := rawToString(parsed.Message); msg != "" {
				ev.ErrorDetail = msg
			} else if parsed.Extras != nil && parsed.Extras.Reason != "" {
				ev.ErrorDetail = parsed.Extras.Reason
			}
		}
	}
}
