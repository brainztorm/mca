package day0

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/term"
)

var (
	errWoodpeckerPending = errors.New("en attente du jeton Woodpecker")
	woodpeckerJWT        = regexp.MustCompile(`^eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
)

func readFinalizationCredentials(ctx context.Context, cfg *Config, r Runner) (string, string, error) {
	secrets := [3]string{"mca-forgejo-token", "mca-registry-token", "mca-api-token"}
	var tokens [3]string
	for i, name := range secrets {
		tokens[i] = readKubeSecretKey(ctx, cfg, r, "mca-system", name, "token")
		if tokens[i] == "" {
			return "", "", fmt.Errorf("secret mca-system/%s requis pour la finalisation", name)
		}
	}
	return tokens[2], tokens[1], nil
}

func credentialSHA256(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func checkMountedWoodpeckerCredentials(ctx context.Context, cfg *Config, r Runner, token, key string) error {
	const compare = `token=$(printf %s "$WOODPECKER_TOKEN" | sha256sum) || exit 1
key=$(sha256sum < "${WOODPECKER_SIGNATURE_KEY_FILE:-/etc/mca-secrets/woodpecker-public-key.pem}") || exit 1
[ "${token%% *}" = "$1" ] && [ "${key%% *}" = "$2" ]`
	_, _, err := execControllerSh(ctx, cfg, r, compare, credentialSHA256(token), credentialSHA256(key))
	if err != nil {
		return errors.New("les identifiants Woodpecker chargés dans le contrôleur ne correspondent pas aux identifiants attendus")
	}
	return nil
}

func woodpeckerTokenOwner(ctx context.Context, cfg *Config, r Runner, token string) (int, string) {
	code, raw := woodpeckerAPI(ctx, cfg, r, token, "GET", "/user", "")
	var owner struct{ Login string }
	if code != 200 || json.Unmarshal([]byte(raw), &owner) != nil || cfg.GitOpsManaged && owner.Login != cfg.AdminUser {
		return code, ""
	}
	return code, owner.Login
}

func finalizationWoodpeckerToken(ctx context.Context, cfg *Config, r Runner, stdin io.Reader, stdout, stderr io.Writer) (string, string, error) {
	token, err := readWoodpeckerToken(cfg)
	if err != nil && !os.IsNotExist(err) {
		return "", "", fmt.Errorf("%w : fichier illisible", errWoodpeckerPending)
	}
	token = strings.Join(strings.Fields(token), "")
	if token != "" {
		code, login := woodpeckerTokenOwner(ctx, cfg, r, token)
		if login != "" {
			return token, login, nil
		}
		if cfg.GitOpsManaged || code != 401 && code != 403 {
			return "", "", fmt.Errorf("%w : identité non validée (HTTP %03d), fichier conservé", errWoodpeckerPending, code)
		}
		if err := os.Remove(cfg.WoodpeckerTokenFile); err != nil && !os.IsNotExist(err) {
			return "", "", fmt.Errorf("%w : retrait du jeton refusé impossible", errWoodpeckerPending)
		}
		_, _ = fmt.Fprintln(stderr, "  ⚠ jeton d'une autre installation, refusé par Woodpecker : effacé ; nouveau jeton demandé.")
	}
	if cfg.GitOpsManaged {
		return "", "", errWoodpeckerPending
	}
	input, ok := stdin.(*os.File)
	if !ok || input == nil || !term.IsTerminal(int(input.Fd())) {
		return "", "", errWoodpeckerPending
	}
	if cfg.Env["MCA_GUIDE_JETON"] == "1" {
		guideWoodpeckerToken(ctx, cfg, r, input, stdout, stderr)
	}
	_, _ = fmt.Fprint(stdout, "  Jeton Woodpecker (saisie masquée, Entrée utilise le presse-papier) : ")
	raw, err := term.ReadPassword(int(input.Fd()))
	_, _ = fmt.Fprintln(stdout)
	if err != nil {
		return "", "", errWoodpeckerPending
	}
	token = strings.Join(strings.Fields(string(raw)), "")
	clear(raw)
	if token == "" {
		clipboard, _, _ := r.Run(ctx, "pbpaste")
		token = strings.Join(strings.Fields(clipboard), "")
	}
	if !woodpeckerJWT.MatchString(token) {
		return "", "", fmt.Errorf("%w : la saisie ou le presse-papier ne contient pas un jeton Woodpecker, rien n'a été envoyé", errWoodpeckerPending)
	}
	code, login := woodpeckerTokenOwner(ctx, cfg, r, token)
	if login == "" {
		return "", "", fmt.Errorf("%w : jeton refusé (HTTP %03d)", errWoodpeckerPending, code)
	}
	if err := saveWoodpeckerToken(cfg.WoodpeckerTokenFile, token); err != nil {
		return "", "", fmt.Errorf("%w : enregistrement impossible : %w", errWoodpeckerPending, err)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ jeton enregistré dans %s (chmod 600)\n", cfg.WoodpeckerTokenFile)
	return token, login, nil
}

func guideWoodpeckerToken(ctx context.Context, cfg *Config, r Runner, input *os.File, stdout, stderr io.Writer) {
	_, _ = fmt.Fprintln(stdout, "  Jeton Woodpecker : trois gestes dans le navigateur (les pages s'ouvrent pour vous).")
	pages := []struct{ url, action string }{
		{"http://" + cfg.ForgejoHost + "/user/login", "Connectez-vous à Forgejo avec " + cfg.AdminUser},
		{"http://" + cfg.WoodpeckerHost, "Cliquez sur Login puis Autoriser dans Forgejo"},
		{"http://" + cfg.WoodpeckerHost + "/user/cli-and-api", "Copiez le jeton personnel (Personal Access Token)"},
	}
	reader := bufio.NewReader(input)
	for i, page := range pages {
		_, _ = fmt.Fprintf(stdout, "  %d. %s.\n", i+1, page.action)
		_, _, err := r.Run(ctx, "open", page.url)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ Ouverture impossible : %s\n", page.url)
		}
		if i < len(pages)-1 {
			_, _ = fmt.Fprint(stdout, "     Entrée quand vous êtes connecté… ")
			if _, err := reader.ReadString('\n'); err != nil {
				return
			}
		}
	}
}

func saveWoodpeckerToken(path, token string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".woodpecker-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, writeErr := io.WriteString(file, token+"\n")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
