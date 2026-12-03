package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func ModelResponds(ctx context.Context, r Runner, base string, seconds int) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds+1)*time.Second)
	defer cancel()
	out, _, _ := r.Run(ctx, "curl", "-s", "-o", "/dev/null", "-m", strconv.Itoa(seconds), "-w", "%{http_code}", base+"/models")
	code := strings.TrimSpace(out)
	return code == "200" || code == "401"
}

func modelListenHost(cfg *Config) string {
	base := cfg.Env["OMLX_BASE_PATH"]
	if base == "" {
		home := cfg.Env["HOME"]
		base = filepath.Join(home, ".omlx")
		raw, err := os.ReadFile(filepath.Join(home, "Library", "Application Support", "oMLX", "base-path"))
		first, _, _ := strings.Cut(string(raw), "\n")
		if path := strings.TrimSpace(first); err == nil && path != "" {
			base = path
		}
	}
	var settings struct{ Server struct{ Host string } }
	raw, err := os.ReadFile(filepath.Join(base, "settings.json"))
	if err == nil && json.Unmarshal(raw, &settings) == nil && settings.Server.Host != "" {
		return settings.Server.Host
	}
	return "127.0.0.1"
}

func RestartLocalModelIfNeeded(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) {
	base := cfg.OMLXBaseURL
	if base == "" || ModelResponds(ctx, r, base, 15) {
		return
	}
	u, err := url.Parse(base)
	if err != nil {
		return
	}
	port := u.Port()
	if port == "" {
		port = "80"
	}
	if !ModelResponds(ctx, r, "http://127.0.0.1:"+port+"/v1", 5) {
		return
	}
	compatible := false
	for _, host := range strings.Split(modelListenHost(cfg), ",") {
		switch strings.TrimSpace(host) {
		case "*", "0.0.0.0", "::", u.Hostname():
			compatible = true
		}
	}
	if !compatible {
		_, _ = fmt.Fprintf(stderr, "  ⚠ oMLX n'écoute pas sur l'adresse des machines virtuelles : relancez mca-platform setup (%s)\n", base)
		return
	}
	cli := firstNonEmpty(cfg.Env["MCA_OMLX_CLI"], "/Applications/oMLX.app/Contents/MacOS/omlx-cli")
	if st, err := os.Stat(cli); err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0111 == 0 {
		_, _ = fmt.Fprintf(stderr, "  ⚠ oMLX n'écoute que sur 127.0.0.1 ; relancez-le à la main pour que les pods le joignent (%s)\n", base)
		return
	}
	_, _ = fmt.Fprintf(stdout, "  oMLX n'écoute que sur 127.0.0.1 : relance pour qu'il écoute aussi sur l'adresse vue des machines virtuelles (%s)\n", base)
	restartCtx, cancel := context.WithTimeout(ctx, time.Minute)
	_, _, err = r.Run(restartCtx, cli, "restart")
	cancel()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "  ⚠ relance d'oMLX en échec (%s restart)\n", cli)
		return
	}
	deadline := time.Now().Add(time.Duration(envInt(cfg.Env, "OMLX_RELANCE_ATTENTE_SECONDES", 60)) * time.Second)
	for time.Now().Before(deadline) {
		if ModelResponds(ctx, r, base, 5) {
			_, _ = fmt.Fprintf(stdout, "  ✔ oMLX relancé : il répond sur %s\n", base)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(min(5*time.Second, time.Until(deadline))):
		}
	}
	_, _ = fmt.Fprintf(stderr, "  ⚠ oMLX relancé mais ne répond toujours pas sur %s\n", base)
}
