package openhands

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type testEventAction struct {
	Kind    string `json:"kind,omitempty"`
	Message string `json:"message,omitempty"`
}

type testLLMMessage struct {
	Role    string               `json:"role,omitempty"`
	Content []messageContentPart `json:"content,omitempty"`
}

type testEvent struct {
	ID              string           `json:"id,omitempty"`
	Kind            string           `json:"kind,omitempty"`
	Source          string           `json:"source,omitempty"`
	Output          string           `json:"output,omitempty"`
	Action          *testEventAction `json:"action,omitempty"`
	LLMMessage      *testLLMMessage  `json:"llm_message,omitempty"`
	AgentState      string           `json:"agent_state,omitempty"`
	Key             string           `json:"key,omitempty"`
	Value           string           `json:"value,omitempty"`
	ExecutionStatus string           `json:"execution_status,omitempty"`
	ErrorType       string           `json:"error_type,omitempty"`
	StatusCode      int              `json:"status_code,omitempty"`
	Detail          string           `json:"detail,omitempty"`
}

type testEventListResponse struct {
	Items []json.RawMessage `json:"items"`
}

type fakeOpenHandsServer struct {
	expectedKey      string
	readyAfter       atomic.Int32
	readyCalls       atomic.Int32
	mu               sync.Mutex
	secretsReceived  map[string]string
	messagesReceived []string
	events           []json.RawMessage
	wsSubscribers    []chan json.RawMessage
	dropWSAfter      int // >0 : coupe la connexion WS après N événements
	rejectWS         bool
	turnHandler      func(turn int, msg string, push func(testEvent))
	turnCount        int
}

func newFakeOpenHandsServer(key string) *fakeOpenHandsServer {
	return &fakeOpenHandsServer{
		expectedKey: key,
	}
}

func (f *fakeOpenHandsServer) handler() http.Handler {
	mux := http.NewServeMux()

	checkAuth := func(w http.ResponseWriter, r *http.Request) bool {
		if f.expectedKey != "" && r.Header.Get("X-Session-API-Key") != f.expectedKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"detail":"invalid session api key"}`))
			return false
		}
		return true
	}

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(w, r) {
			return
		}
		n := f.readyCalls.Add(1)
		if n <= f.readyAfter.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"detail":"starting"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	mux.HandleFunc("/api/conversations", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(w, r) {
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"conv-42"}`))
	})

	mux.HandleFunc("/api/conversations/conv-42/secrets", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(w, r) {
			return
		}
		var body struct {
			Secrets map[string]string `json:"secrets"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.secretsReceived = body.Secrets
		f.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	mux.HandleFunc("/api/conversations/conv-42/events", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(w, r) {
			return
		}
		switch r.Method {
		case http.MethodGet:
			f.mu.Lock()
			items := append([]json.RawMessage(nil), f.events...)
			f.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(testEventListResponse{Items: items})
		case http.MethodPost:
			var body struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			text := ""
			if len(body.Content) > 0 {
				text = body.Content[0].Text
			}
			f.mu.Lock()
			f.messagesReceived = append(f.messagesReceived, text)
			f.turnCount++
			turn := f.turnCount
			handler := f.turnHandler
			f.mu.Unlock()

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"ok":true}`))

			if handler != nil {
				go handler(turn, text, f.pushEvent)
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/sockets/events/conv-42", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(w, r) {
			return
		}
		if f.rejectWS {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close(websocket.StatusNormalClosure, "") }()

		ch := make(chan json.RawMessage, 32)
		f.mu.Lock()
		f.wsSubscribers = append(f.wsSubscribers, ch)
		dropAfter := f.dropWSAfter
		f.mu.Unlock()

		sent := 0
		for {
			select {
			case <-r.Context().Done():
				return
			case raw, ok := <-ch:
				if !ok {
					return
				}
				if err := conn.Write(r.Context(), websocket.MessageText, raw); err != nil {
					return
				}
				sent++
				if dropAfter > 0 && sent >= dropAfter {
					_ = conn.Close(websocket.StatusGoingAway, "simulated drop")
					return
				}
			}
		}
	})

	return mux
}

func (f *fakeOpenHandsServer) pushEvent(ev testEvent) {
	b, _ := json.Marshal(ev)
	raw := json.RawMessage(b)
	f.mu.Lock()
	f.events = append(f.events, raw)
	subs := append([]chan json.RawMessage(nil), f.wsSubscribers...)
	f.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- raw:
		default:
		}
	}
}

func TestWaitReadyAndNominalWSConversation(t *testing.T) {
	fake := newFakeOpenHandsServer("secret-session-key")
	fake.readyAfter.Store(2) // 2 réponses 503 avant 200
	fake.turnHandler = func(turn int, msg string, push func(testEvent)) {
		time.Sleep(15 * time.Millisecond)
		push(testEvent{
			ID:     fmt.Sprintf("ev-%d-1", turn),
			Kind:   "ObservationEvent",
			Source: "environment",
			Output: "tests ok",
		})
		push(testEvent{
			ID:     fmt.Sprintf("ev-%d-2", turn),
			Kind:   "ActionEvent",
			Source: "agent",
			Action: &testEventAction{
				Kind:    "FinishAction",
				Message: "Correction terminée : " + msg,
			},
		})
		push(testEvent{
			ID:         fmt.Sprintf("ev-%d-3", turn),
			Kind:       "AgentStateChangedObservation",
			Source:     "agent",
			AgentState: "finished",
		})
	}

	ts := httptest.NewServer(fake.handler())
	defer ts.Close()

	srv, err := StartServer(context.Background(), ServerConfig{
		BaseURL:       ts.URL,
		SessionAPIKey: "secret-session-key",
		ReadyInterval: 10 * time.Millisecond,
		ReadyTimeout:  2 * time.Second,
	})
	if err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	defer func() { _ = srv.Stop() }()

	if fake.readyCalls.Load() < 3 {
		t.Fatalf("expected at least 3 /ready calls, got %d", fake.readyCalls.Load())
	}

	client := srv.Client()
	convID, err := client.CreateConversation(context.Background(), CreateConversationRequest{
		Agent: AgentConfig{
			LLM:   LLMConfig{UsageID: "test", Model: "openai/qwen", BaseURL: "http://127.0.0.1:8000/v1"},
			Tools: []ToolSpec{{Name: "terminal"}},
		},
		Workspace: WorkspaceConfig{WorkingDir: "/workspace/repo"},
	})
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}
	if convID != "conv-42" {
		t.Fatalf("expected conv-42, got %q", convID)
	}

	if err := client.SetSecrets(context.Background(), convID, map[string]string{"CUSTOM": "val"}); err != nil {
		t.Fatalf("SetSecrets: %v", err)
	}
	fake.mu.Lock()
	gotSecret := fake.secretsReceived["CUSTOM"]
	fake.mu.Unlock()
	if gotSecret != "val" {
		t.Fatalf("expected secret 'val', got %q", gotSecret)
	}

	sess := NewSession(client, convID)
	var seen []string
	res, err := sess.RunTurn(context.Background(), "répare app.js", func(ev Event) {
		seen = append(seen, ev.ID)
	})
	if err != nil {
		t.Fatalf("RunTurn: %v", err)
	}
	if res.UsedPollingFallback {
		t.Fatalf("expected WebSocket without polling fallback")
	}
	if res.ExecutionStatus != "finished" {
		t.Fatalf("expected finished, got %q", res.ExecutionStatus)
	}
	if res.FinalText != "Correction terminée : répare app.js" {
		t.Fatalf("unexpected FinalText: %q", res.FinalText)
	}
	if len(seen) != 3 {
		t.Fatalf("expected 3 events, got %v", seen)
	}

	// Second tour sur la même session (ex. rappel UI) : ne doit pas re-déclencher sur les anciens événements.
	res2, err := sess.RunTurn(context.Background(), "rappel", nil)
	if err != nil {
		t.Fatalf("RunTurn 2: %v", err)
	}
	if res2.FinalText != "Correction terminée : rappel" {
		t.Fatalf("unexpected turn 2 FinalText: %q", res2.FinalText)
	}
}

func TestWebSocketDropFallsBackToPollingWithoutDuplicates(t *testing.T) {
	fake := newFakeOpenHandsServer("k")
	fake.dropWSAfter = 1 // coupe le WS après le premier événement
	fake.turnHandler = func(turn int, msg string, push func(testEvent)) {
		time.Sleep(15 * time.Millisecond)
		push(testEvent{
			ID:     "e1",
			Kind:   "ObservationEvent",
			Source: "environment",
			Output: "step 1",
		})
		time.Sleep(40 * time.Millisecond)
		push(testEvent{
			ID:     "e2",
			Kind:   "MessageEvent",
			Source: "agent",
			LLMMessage: &testLLMMessage{
				Role:    "assistant",
				Content: []messageContentPart{{Type: "text", Text: "résultat après repli"}},
			},
		})
		push(testEvent{
			ID:              "e3",
			Kind:            "ConversationStateUpdateEvent",
			Key:             "execution_status",
			Value:           "finished",
			ExecutionStatus: "finished",
		})
	}

	ts := httptest.NewServer(fake.handler())
	defer ts.Close()

	client := NewClient(ts.URL, "k")
	client.PollInterval = 15 * time.Millisecond
	convID, err := client.CreateConversation(context.Background(), CreateConversationRequest{
		Agent:     AgentConfig{LLM: LLMConfig{Model: "m"}},
		Workspace: WorkspaceConfig{WorkingDir: "/tmp"},
	})
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}

	sess := NewSession(client, convID)
	var ids []string
	res, err := sess.RunTurn(context.Background(), "go", func(ev Event) {
		ids = append(ids, ev.ID)
	})
	if err != nil {
		t.Fatalf("RunTurn: %v", err)
	}
	if !res.UsedPollingFallback {
		t.Fatalf("expected polling fallback after WS drop")
	}
	if res.FinalText != "résultat après repli" {
		t.Fatalf("unexpected FinalText: %q", res.FinalText)
	}
	if strings.Join(ids, ",") != "e1,e2,e3" {
		t.Fatalf("expected deduplicated events e1,e2,e3, got %v", ids)
	}
}

func TestConversationTimeoutAndErrorEvents(t *testing.T) {
	t.Run("timeout", func(t *testing.T) {
		fake := newFakeOpenHandsServer("k")
		fake.rejectWS = true
		fake.turnHandler = func(turn int, msg string, push func(testEvent)) {
			// Ne termine jamais
		}
		ts := httptest.NewServer(fake.handler())
		defer ts.Close()

		client := NewClient(ts.URL, "k")
		client.PollInterval = 15 * time.Millisecond
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
		defer cancel()

		sess := NewSession(client, "conv-42")
		_, err := sess.RunTurn(ctx, "hang", nil)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected DeadlineExceeded, got %v", err)
		}
		if !IsInfraError(err) {
			t.Fatalf("timeout must be classified as infra error")
		}
	})

	t.Run("infra_error_event", func(t *testing.T) {
		fake := newFakeOpenHandsServer("k")
		fake.turnHandler = func(turn int, msg string, push func(testEvent)) {
			time.Sleep(10 * time.Millisecond)
			push(testEvent{
				ID:         "err1",
				Kind:       "ConversationErrorEvent",
				Source:     "agent",
				ErrorType:  "RateLimitError",
				StatusCode: 429,
				Detail:     "too many requests",
			})
			push(testEvent{
				ID:         "err2",
				Kind:       "AgentStateChangedObservation",
				Source:     "agent",
				AgentState: "error",
			})
		}
		ts := httptest.NewServer(fake.handler())
		defer ts.Close()

		client := NewClient(ts.URL, "k")
		sess := NewSession(client, "conv-42")
		res, err := sess.RunTurn(context.Background(), "go", nil)
		if err == nil {
			t.Fatalf("expected error")
		}
		if res.ExecutionStatus != "error" {
			t.Fatalf("expected status error, got %q", res.ExecutionStatus)
		}
		if !IsInfraError(err) {
			t.Fatalf("expected infra error, got false for %v", err)
		}
	})

	t.Run("app_error_event", func(t *testing.T) {
		fake := newFakeOpenHandsServer("k")
		fake.turnHandler = func(turn int, msg string, push func(testEvent)) {
			time.Sleep(10 * time.Millisecond)
			push(testEvent{
				ID:        "app1",
				Kind:      "ConversationErrorEvent",
				Source:    "agent",
				ErrorType: "ConversationRunError",
				Detail:    "unrecoverable tool call",
			})
			push(testEvent{
				ID:         "app2",
				Kind:       "AgentStateChangedObservation",
				Source:     "agent",
				AgentState: "error",
			})
		}
		ts := httptest.NewServer(fake.handler())
		defer ts.Close()

		client := NewClient(ts.URL, "k")
		sess := NewSession(client, "conv-42")
		_, err := sess.RunTurn(context.Background(), "go", nil)
		if err == nil {
			t.Fatalf("expected error")
		}
		if IsInfraError(err) {
			t.Fatalf("expected application error (not infra), got true for %v", err)
		}
	})
}

func TestManagedSubprocessLifecycleAndEnvSanitization(t *testing.T) {
	// Le binaire de test agit comme un vrai sous-processus HTTP.
	envDump := filepath.Join(t.TempDir(), "env.json")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("MCA_JOB_TOKEN", "should-not-leak")
	t.Setenv("OMLX_API_KEY", "should-not-leak-either")

	srv, err := StartServer(context.Background(), ServerConfig{
		Command:         []string{executable, "-test.run=^TestManagedServerChild$", "--", envDump},
		ReadyTimeout:    5 * time.Second,
		ReadyInterval:   25 * time.Millisecond,
		StopGracePeriod: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("StartServer subprocess: %v", err)
	}
	pid := srv.PID()
	if pid <= 0 {
		t.Fatalf("expected positive subprocess PID, got %d", pid)
	}

	rawEnv, err := os.ReadFile(envDump)
	if err != nil {
		_ = srv.Stop()
		t.Fatalf("read env dump: %v", err)
	}
	var dumped map[string]string
	if err := json.Unmarshal(rawEnv, &dumped); err != nil {
		_ = srv.Stop()
		t.Fatalf("unmarshal env dump: %v", err)
	}
	if dumped["OH_SESSION_API_KEYS_0"] == "" {
		t.Fatalf("expected generated OH_SESSION_API_KEYS_0")
	}
	if dumped["OH_SESSION_API_KEYS_0"] != srv.Client().SessionAPIKey {
		t.Fatalf("session key mismatch")
	}
	if dumped["MCA_JOB_TOKEN"] != "" || dumped["OMLX_API_KEY"] != "" {
		t.Fatalf("secrets leaked to subprocess env: %+v", dumped)
	}
	if dumped["LITELLM_LOCAL_MODEL_COST_MAP"] != "True" {
		t.Fatalf("expected LITELLM_LOCAL_MODEL_COST_MAP=True, got %q", dumped["LITELLM_LOCAL_MODEL_COST_MAP"])
	}

	subCWD := dumped["CWD"]
	callerCWD, err := os.Getwd()
	if err != nil {
		_ = srv.Stop()
		t.Fatalf("os.Getwd: %v", err)
	}
	if subCWD == "" || subCWD == callerCWD {
		_ = srv.Stop()
		t.Fatalf("expected isolated temp CWD for subprocess, got %q (caller %q)", subCWD, callerCWD)
	}
	if _, err := os.Stat(subCWD); err != nil {
		_ = srv.Stop()
		t.Fatalf("expected isolated temp CWD %q to exist while running: %v", subCWD, err)
	}

	_ = srv.Stop()
	// Vérifie que le processus n'existe plus après Stop().
	if err := syscall.Kill(pid, 0); err == nil {
		t.Fatalf("subprocess PID %d still alive after Stop()", pid)
	}
	// Vérifie que le répertoire temporaire isolé a été nettoyé après Stop().
	if _, err := os.Stat(subCWD); !os.IsNotExist(err) {
		t.Fatalf("expected isolated temp CWD %q to be removed after Stop(), stat err=%v", subCWD, err)
	}
}

func TestIsInfraErrorClassification(t *testing.T) {
	cases := []struct {
		name  string
		err   error
		infra bool
	}{
		{"nil", nil, false},
		{"deadline_exceeded", context.DeadlineExceeded, true},
		{"canceled", context.Canceled, false},
		{"http_401", &APIError{StatusCode: 401}, true},
		{"http_403", &APIError{StatusCode: 403}, true},
		{"http_408", &APIError{StatusCode: 408}, true},
		{"http_429", &APIError{StatusCode: 429}, true},
		{"http_500", &APIError{StatusCode: 500}, true},
		{"http_502", &APIError{StatusCode: 502}, true},
		{"http_503", &APIError{StatusCode: 503}, true},
		{"http_504", &APIError{StatusCode: 504}, true},
		{"http_400", &APIError{StatusCode: 400, ErrorType: "invalid_request_error"}, false},
		{"http_404", &APIError{StatusCode: 404, Message: "not found"}, false},
		{"http_422", &APIError{StatusCode: 422, Message: "validation error"}, false},
		{"openai_rate_limit", ParseAPIError(400, []byte(`{"error":{"type":"rate_limit_exceeded","message":"slow down"}}`), "op"), true},
		{"openai_service_unavailable", ParseAPIError(200, []byte(`{"error":{"code":"service_unavailable","message":"busy"}}`), "op"), true},
		{"openai_auth_error", ParseAPIError(0, []byte(`{"error":{"type":"authentication_error","message":"bad key"}}`), "op"), true},
		{"openhands_connection_error", &APIError{ErrorType: "APIConnectionError", Message: "failed"}, true},
		{"openhands_remote_protocol", &APIError{ErrorType: "RemoteProtocolError", Message: "peer closed"}, true},
		{"app_context_length", ParseAPIError(400, []byte(`{"error":{"type":"invalid_request_error","code":"context_length_exceeded","message":"too long"}}`), "op"), false},
		{"app_conversation_run_error", &APIError{ErrorType: "ConversationRunError", Message: "unrecoverable tool call"}, false},
		{"app_value_error", errors.New("ValueError: malformed response"), false},
		{"dns_error", &net.DNSError{Err: "no such host", Name: "llm.local"}, true},
		{"net_op_error", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, true},
		{"syscall_connreset", fmt.Errorf("read: %w", syscall.ECONNRESET), true},
		{"syscall_etimedout", fmt.Errorf("dial: %w", syscall.ETIMEDOUT), true},
		{"tls_unknown_authority", x509.UnknownAuthorityError{}, true},
		{"tls_record_header", tls.RecordHeaderError{Msg: "first record does not look like a TLS handshake"}, true},
		{"unexpected_eof", fmt.Errorf("stream: %w", io.ErrUnexpectedEOF), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IsInfraError(tc.err)
			if got != tc.infra {
				t.Fatalf("IsInfraError(%v) = %v, want %v", tc.err, got, tc.infra)
			}
		})
	}
}

func TestPickFreePortAndToken(t *testing.T) {
	p, err := pickFreePort("127.0.0.1")
	if err != nil || p <= 0 || p > 65535 {
		t.Fatalf("invalid port %d err=%v", p, err)
	}
	tok, err := randomHexToken(16)
	if err != nil || len(tok) != 32 {
		t.Fatalf("invalid token %q err=%v", tok, err)
	}
	if _, err := strconv.Atoi(strconv.Itoa(p)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestA3MultiTurnPollingWithReusedEventIDsAndMCPConfig(t *testing.T) {
	// C-067 : 3 tours en polling HTTP avec réutilisation des IDs "e1"/"e2" (comme agent_server/__main__.py)
	// + vérification que agent.mcp_config et agent.filter_tools_regex sont bien envoyés dans POST /api/conversations.
	var mu sync.Mutex
	var gotConv CreateConversationRequest
	var events []json.RawMessage
	turn := 0

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations":
			if err := json.NewDecoder(r.Body).Decode(&gotConv); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"conv-c067"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/conversations/conv-c067/events":
			mu.Lock()
			turn++
			cur := turn
			// Même IDs "e1" et "e2" réutilisés à chaque tour (comportement du faux serveur C-067)
			e1, _ := json.Marshal(testEvent{
				ID:     "e1",
				Kind:   "ActionEvent",
				Source: "agent",
				Action: &testEventAction{Message: fmt.Sprintf("réponse tour %d", cur)},
			})
			e2, _ := json.Marshal(testEvent{
				ID:    "e2",
				Kind:  "ConversationStateUpdateEvent",
				Key:   "execution_status",
				Value: "finished",
			})
			events = append(events, e1, e2)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/conversations/conv-c067/events":
			mu.Lock()
			items := append([]json.RawMessage(nil), events...)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(items)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	client := NewClient(ts.URL, "")
	client.PollInterval = 10 * time.Millisecond
	convID, err := client.CreateConversation(context.Background(), CreateConversationRequest{
		Agent: AgentConfig{
			LLM:   LLMConfig{UsageID: "mca-ui", Model: "openai/m"},
			Tools: []ToolSpec{},
			MCPConfig: map[string]MCPServerConfig{
				"playwright": {Command: "playwright-mcp", Args: []string{"--headless"}},
			},
			FilterToolsRegex: "^browser_.*$",
		},
		Workspace: WorkspaceConfig{WorkingDir: "/workspace"},
	})
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}
	if _, ok := gotConv.Agent.MCPConfig["playwright"]; !ok {
		t.Fatalf("expected agent.mcp_config.playwright in CreateConversation payload, got %#v", gotConv.Agent.MCPConfig)
	}
	if gotConv.Agent.FilterToolsRegex != "^browser_.*$" {
		t.Fatalf("expected filter_tools_regex transmitted, got %q", gotConv.Agent.FilterToolsRegex)
	}

	sess := NewSession(client, convID)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for i := 1; i <= 3; i++ {
		res, err := sess.RunTurn(ctx, fmt.Sprintf("consigne %d", i), nil)
		if err != nil {
			t.Fatalf("turn %d failed: %v", i, err)
		}
		want := fmt.Sprintf("réponse tour %d", i)
		if res.FinalText != want {
			t.Errorf("turn %d FinalText = %q, want %q", i, res.FinalText, want)
		}
	}
}

func TestParseObservationEventWithObjectAndUnicode(t *testing.T) {
	// C-067 : agent_server/__main__.py émet ObservationEvent avec observation = objet JSON
	// et chaînes Unicode échappées (\u00e9) par json.dumps(ensure_ascii=True).
	cases := []struct {
		name     string
		raw      string
		wantSub  string
		wantText string
	}{
		{
			name:     "object_text_unicode",
			raw:      `{"id":"env-0","kind":"ObservationEvent","source":"environment","observation":{"tool":"browser_snapshot","text":"Page charg\u00e9e : Bienvenue MCA"}}`,
			wantSub:  "Bienvenue MCA",
			wantText: "Page chargée : Bienvenue MCA",
		},
		{
			name:     "object_accented_text",
			raw:      `{"id":"env-1","kind":"ObservationEvent","source":"environment","observation":{"tool":"browser_click","text":"Envoi r\u00e9ussi"}}`,
			wantSub:  "Envoi réussi",
			wantText: "Envoi réussi",
		},
		{
			name:     "object_content_parts",
			raw:      `{"id":"env-2","kind":"ObservationEvent","source":"environment","observation":{"content":[{"type":"text","text":"Contenu \u00e9cran"}]}}`,
			wantSub:  "Contenu écran",
			wantText: "Contenu écran",
		},
		{
			name:     "object_raw_fallback",
			raw:      `{"id":"env-3","kind":"ObservationEvent","source":"environment","observation":{"snapshot":"Titre : \u00c9tat OK"}}`,
			wantSub:  "Titre : État OK",
			wantText: `{"snapshot":"Titre : État OK"}`,
		},
		{
			name:     "string_observation_agent_state",
			raw:      `{"id":"st-1","kind":"ObservationEvent","source":"agent","observation":"agent_state_changed","state":"finished"}`,
			wantSub:  "agent_state_changed",
			wantText: "agent_state_changed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev, ok := ParseEvent([]byte(tc.raw))
			if !ok {
				t.Fatalf("ParseEvent(%s) returned ok=false", tc.raw)
			}
			if !strings.Contains(string(ev.Raw), tc.wantSub) {
				t.Errorf("ev.Raw = %s, want substring %q", string(ev.Raw), tc.wantSub)
			}
			if ev.ObservationText != tc.wantText {
				t.Errorf("ev.ObservationText = %q, want %q", ev.ObservationText, tc.wantText)
			}
			if tc.name == "string_observation_agent_state" && ev.ExecutionStatus != "finished" {
				t.Errorf("ExecutionStatus = %q, want finished", ev.ExecutionStatus)
			}
		})
	}
}
