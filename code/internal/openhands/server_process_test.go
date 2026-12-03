package openhands

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"net"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestManagedServerChild(t *testing.T) {
	separator := slices.Index(os.Args, "--")
	if separator == -1 {
		return
	}
	args := os.Args[separator+1:]
	if len(args) == 0 {
		t.Fatal("missing environment receipt path")
	}
	flags := flag.NewFlagSet("OpenHands fixture", flag.ContinueOnError)
	host := flags.String("host", "127.0.0.1", "listen address")
	port := flags.String("port", "0", "listen port")
	if err := flags.Parse(args[1:]); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dumped := map[string]string{"CWD": wd}
	for _, name := range []string{"OH_SESSION_API_KEYS_0", "MCA_JOB_TOKEN", "OMLX_API_KEY", "LITELLM_LOCAL_MODEL_COST_MAP"} {
		dumped[name] = os.Getenv(name)
	}
	raw, err := json.Marshal(dumped)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(args[0], raw, 0o600); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(*host, *port))
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{
		ReadHeaderTimeout: time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Session-API-Key") != dumped["OH_SESSION_API_KEYS_0"] {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if r.URL.Path != "/ready" {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(`{"status":"ready"}`))
		}),
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		t.Fatal(err)
	}
}
