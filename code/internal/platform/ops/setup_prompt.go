package ops

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"golang.org/x/term"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const missingSetupKey = "oMLX n'a pas de clé API"

func (s operation) setupKeyStatus(endpoint, token string) string {
	// The bearer value is passed on stdin and cannot inject a second curl setting.
	if token == "" || strings.ContainsAny(token, "\r\n\"\\") {
		return ""
	}
	input := strings.NewReader("header = \"Authorization: Bearer " + token + "\"\n")
	r := s.captureCommand(10*time.Second, nil, input, "curl", "-s", "-m", "8", "-o", "/dev/null", "-w", "%{http_code}", "-K", "-", endpoint)
	if r.Err != nil {
		return ""
	}
	return strings.TrimSpace(r.Stdout)
}

func (s operation) setupUnknownKeyStatus(endpoint string) string {
	var probe [16]byte
	if _, err := rand.Read(probe[:]); err != nil {
		return ""
	}
	return s.setupKeyStatus(endpoint, "mca-test-"+hex.EncodeToString(probe[:]))
}
func (s operation) setupRejectsUnknownKey(endpoint string) bool {
	code := s.setupUnknownKeyStatus(endpoint)
	return code == "401" || code == "403"
}

func storeOperatorKey(path, token string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mca-key-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = io.WriteString(tmp, token)
	cerr := tmp.Close()
	if err != nil {
		return err
	}
	if cerr != nil {
		return cerr
	}
	if st, err := os.Lstat(path); err == nil {
		if !st.Mode().IsRegular() {
			return fmt.Errorf("fichier de clé irrégulier")
		}
		if st.Size() > 0 {
			if err := os.Link(path, path+".avant-mca."+time.Now().Format("20060102-150405.000000000")); err != nil {
				return err
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (s operation) promptSetupKey(cfg *FolderConfig, stdin io.Reader, out io.Writer) bool {
	file, ok := stdin.(*os.File)
	if !ok || file == nil || !term.IsTerminal(int(file.Fd())) {
		return false
	}
	port := "8000"
	u, err := url.Parse(s.envValue(cfg.PlatformDir, "OMLX_BASE_URL", ""))
	if err == nil && u.Port() != "" {
		port = u.Port()
	}
	host := "http://127.0.0.1:" + port
	path := cfg.KeyFile
	if path == "" {
		path = s.envValue(cfg.PlatformDir, "OMLX_API_KEY_FILE", filepath.Join(s.getenv("HOME"), ".omlx", "api_key"))
	}
	_, _ = fmt.Fprintf(out, "Créez une clé pour MCA dans %s/admin et collez-la ici. Entrée utilise le presse-papier.\n", host)
	for attempt := 1; attempt <= 3; attempt++ {
		_, _ = fmt.Fprint(out, "   Clé oMLX (saisie masquée) : ")
		raw, err := term.ReadPassword(int(file.Fd()))
		_, _ = fmt.Fprintln(out)
		if err != nil {
			return false
		}
		token := strings.TrimSpace(string(raw))
		clear(raw)
		if token == "" {
			token = s.setupCommandOutput("pbpaste")
		}
		token = strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, token)
		endpoint := host + "/v1/models"
		if s.setupKeyStatus(endpoint, token) != "200" {
			_, _ = fmt.Fprintf(out, "  Clé absente ou refusée (essai %d sur 3).\n", attempt)
			continue
		}
		if !s.setupRejectsUnknownKey(endpoint) {
			_, _ = fmt.Fprintf(out, "  oMLX doit refuser une clé inconnue (essai %d sur 3).\n", attempt)
			continue
		}
		if err := storeOperatorKey(path, token); err != nil {
			_, _ = fmt.Fprintf(out, "  Enregistrement de la clé impossible : %v\n", err)
			return false
		}
		_ = s.captureCommand(3*time.Second, nil, strings.NewReader(""), "pbcopy")
		_, _ = fmt.Fprintln(out, "  ✔ clé d'oMLX vérifiée et enregistrée")
		return true
	}
	return false
}
