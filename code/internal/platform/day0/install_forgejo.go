package day0

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type kubeSecretMeta struct {
	Name      string            `yaml:"name"`
	Namespace string            `yaml:"namespace"`
	Labels    map[string]string `yaml:"labels,omitempty"`
}

type kubeSecretManifest struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   kubeSecretMeta    `yaml:"metadata"`
	Type       string            `yaml:"type"`
	Data       map[string]string `yaml:"data"`
}

type forgejoTokenReq struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

type forgejoTokenResp struct {
	SHA1 string `json:"sha1"`
}

type forgejoOAuth2Req struct {
	Name               string   `json:"name"`
	RedirectURIs       []string `json:"redirect_uris"`
	ConfidentialClient bool     `json:"confidential_client"`
}

type forgejoOAuth2Resp struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// applyKubeSecretData crée ou met à jour un Secret Kubernetes via stdin (`kubectl apply -f -`)
// avec des valeurs encodées en base64, afin de ne jamais exposer de secret dans les arguments CLI (`ps`).
func applyKubeSecretData(ctx context.Context, cfg *Config, r Runner, ns, name string, labels, data map[string]string) error {
	encoded := make(map[string]string, len(data))
	for k, v := range data {
		encoded[k] = base64.StdEncoding.EncodeToString([]byte(v))
	}
	doc := kubeSecretManifest{
		APIVersion: "v1",
		Kind:       "Secret",
		Metadata: kubeSecretMeta{
			Name:      name,
			Namespace: ns,
			Labels:    labels,
		},
		Type: "Opaque",
		Data: encoded,
	}
	raw, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("sérialisation secret %s/%s : %w", ns, name, err)
	}
	if _, _, err := r.RunStdin(ctx, bytes.NewReader(raw), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("application secret %s/%s : %w", ns, name, err)
	}
	return nil
}

func randomHex(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("génération aléatoire impossible : %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func pollStepConfig(cfg *Config, defaultInterval time.Duration) (time.Duration, bool) {
	raw := ""
	if cfg != nil && cfg.Env != nil {
		raw = strings.TrimSpace(cfg.Env["PLATEFORME_PAS_SECONDES"])
	}
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("PLATEFORME_PAS_SECONDES"))
	}
	if raw != "" {
		if sec, err := strconv.Atoi(raw); err == nil {
			if sec <= 0 {
				return time.Millisecond, true
			}
			return time.Duration(sec) * time.Second, false
		}
	}
	return defaultInterval, false
}

func waitForCondition(ctx context.Context, cfg *Config, desc string, timeout, defaultInterval time.Duration, check func() (bool, string)) error {
	interval, fastMode := pollStepConfig(cfg, defaultInterval)
	deadline := time.Now().Add(timeout)
	const fastMaxAttempts = 10
	lastDetail := ""
	for attempt := 1; ; attempt++ {
		if ok, detail := check(); ok {
			return nil
		} else if detail != "" {
			lastDetail = detail
		}
		if fastMode && attempt >= fastMaxAttempts {
			if lastDetail != "" {
				return fmt.Errorf("délai dépassé en attendant %s (%s)", desc, lastDetail)
			}
			return fmt.Errorf("délai dépassé en attendant %s", desc)
		}
		if !fastMode && time.Now().After(deadline) {
			if lastDetail != "" {
				return fmt.Errorf("délai dépassé en attendant %s (%s)", desc, lastDetail)
			}
			return fmt.Errorf("délai dépassé en attendant %s", desc)
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// RenderForgejoHTTPRoute produit le manifeste HTTPRoute de Forgejo.
func RenderForgejoHTTPRoute(cfg *Config) string {
	return fmt.Sprintf(`apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: forgejo
  namespace: forgejo
spec:
  parentRefs:
    - name: %s
      namespace: %s
  hostnames:
    - %q
  rules:
    - backendRefs:
        - name: forgejo-http
          port: 3000
`, cfg.GatewayName, cfg.GatewayNS, cfg.ForgejoHost)
}

func forgejoPodName(ctx context.Context, cfg *Config, r Runner) (string, error) {
	for _, selector := range []string{"app.kubernetes.io/name=forgejo", "app.kubernetes.io/instance=forgejo"} {
		out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs(
			"-n", "forgejo", "get", "pod", "-l", selector, "-o", "jsonpath={.items[0].metadata.name}",
		)...)
		if err == nil && strings.TrimSpace(out) != "" {
			return strings.TrimSpace(out), nil
		}
	}
	return "", fmt.Errorf("pod Forgejo introuvable dans le namespace forgejo")
}

func forgejoExec(ctx context.Context, cfg *Config, r Runner, cmd ...string) (string, string, error) {
	pod, err := forgejoPodName(ctx, cfg, r)
	if err != nil {
		return "", "", err
	}
	args := make([]string, 0, len(cmd)+6)
	args = append(args, "-n", "forgejo", "exec", pod, "-c", "forgejo", "--")
	args = append(args, cmd...)
	return r.Run(ctx, "kubectl", cfg.KubectlArgs(args...)...)
}

func ensureForgejoUser(ctx context.Context, cfg *Config, r Runner, username, password, email string, admin bool) error {
	createArgs := []string{"forgejo", "admin", "user", "create"}
	if admin {
		createArgs = append(createArgs, "--admin")
	}
	createArgs = append(createArgs,
		"--username", username,
		"--password", password,
		"--email", email,
		"--must-change-password=false",
	)
	if _, _, err := forgejoExec(ctx, cfg, r, createArgs...); err == nil {
		return nil
	}
	changeArgs := []string{
		"forgejo", "admin", "user", "change-password",
		"--username", username,
		"--password", password,
		"--must-change-password=false",
	}
	if _, _, err := forgejoExec(ctx, cfg, r, changeArgs...); err != nil {
		return fmt.Errorf("création ou mise à jour du compte Forgejo %s impossible : %w", username, err)
	}
	return nil
}

func waitForForgejoHealthz(ctx context.Context, cfg *Config, r Runner) error {
	targetURL := fmt.Sprintf("http://%s/api/healthz", cfg.ForgejoHost)
	return waitForCondition(ctx, cfg, "API Forgejo", 600*time.Second, 5*time.Second, func() (bool, string) {
		out, serr, err := curlWithResolve(ctx, cfg, r, "-sS", "-m", "15", "-w", "\n%{http_code}", targetURL)
		if err != nil {
			return false, strings.TrimSpace(serr)
		}
		code, _ := splitHTTPResponse(out)
		if code == 200 {
			return true, ""
		}
		return false, fmt.Sprintf("HTTP %d", code)
	})
}

// deployForgejo déploie Forgejo via Helm, applique sa HTTPRoute, attend /api/healthz et vérifie le compte admin.
func deployForgejo(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stdout io.Writer) error {
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "\n=== Forgejo ===")
	}
	if _, serr, err := r.Run(ctx, "helm",
		"--kube-context", cfg.KubeContext,
		"upgrade", "--install", "forgejo", "oci://code.forgejo.org/forgejo-helm/forgejo",
		"--version", cfg.ForgejoChartVersion,
		"--namespace", "forgejo", "--create-namespace",
		"--values", cfg.ValuesFile,
		"--set", "ingress.enabled=false",
		"--set", "test.enabled=false",
		"--set-string", "image.fullOverride="+cfg.ForgejoImage,
		"--set", "image.rootless=true",
		"--set", "image.pullPolicy=IfNotPresent",
		"--wait", "--timeout", "10m",
	); err != nil {
		return fmt.Errorf("installation Forgejo en échec : %w (%s)", err, strings.TrimSpace(serr))
	}
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(RenderForgejoHTTPRoute(cfg)), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("HTTPRoute Forgejo : %w (%s)", err, strings.TrimSpace(serr))
	}
	if err := waitForForgejoHealthz(ctx, cfg, r); err != nil {
		return err
	}
	if err := ensureForgejoUser(ctx, cfg, r, cfg.AdminUser, cfg.AdminPass, cfg.AdminEmail, true); err != nil {
		return err
	}
	if summary != nil {
		summary.AddInstalled(fmt.Sprintf("Forgejo (chart %s)", cfg.ForgejoChartVersion))
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  ✔ Forgejo prêt, compte %s vérifié.\n", cfg.AdminUser)
	}
	return nil
}

// ensureForgejoToken garantit qu'un jeton API Forgejo valide est présent dans le Secret Kubernetes ns/secretName.
// Idempotent : conserve le jeton existant s'il répond HTTP 200 ou 403 sur GET /api/v1/user
// (et HTTP 200 sur GET /api/v1/user/orgs lorsque la portée read:organization est demandée).
func ensureForgejoToken(ctx context.Context, cfg *Config, r Runner, user, pass, scopes, ns, secretName, key, tokenName string) error {
	var scopeList []string
	for _, s := range strings.Split(scopes, ",") {
		if t := strings.TrimSpace(s); t != "" {
			scopeList = append(scopeList, t)
		}
	}
	cur := readKubeSecretKey(ctx, cfg, r, ns, secretName, key)
	if cur != "" {
		out, _, err := curlWithResolve(ctx, cfg, r,
			"-sS", "-m", "15", "-w", "\n%{http_code}",
			"-H", "Authorization: token "+cur,
			fmt.Sprintf("http://%s/api/v1/user", cfg.ForgejoHost),
		)
		if err == nil {
			code, _ := splitHTTPResponse(out)
			if code == 200 || code == 403 {
				if !slices.Contains(scopeList, "read:organization") {
					return nil
				}
				orgOut, _, orgErr := curlWithResolve(ctx, cfg, r,
					"-sS", "-m", "15", "-w", "\n%{http_code}",
					"-H", "Authorization: token "+cur,
					fmt.Sprintf("http://%s/api/v1/user/orgs", cfg.ForgejoHost),
				)
				if orgErr == nil {
					orgCode, _ := splitHTTPResponse(orgOut)
					if orgCode == 200 {
						return nil
					}
				}
			}
		}
	}

	// Best effort : supprimer l'éventuel jeton homonyme avant recréation.
	delURL := fmt.Sprintf("http://%s/api/v1/users/%s/tokens/%s",
		cfg.ForgejoHost, url.PathEscape(user), url.PathEscape(tokenName))
	_, _, _ = curlWithResolve(ctx, cfg, r,
		"-sS", "-m", "15", "-X", "DELETE",
		"-u", user+":"+pass,
		delURL,
	)
	payload, err := json.Marshal(forgejoTokenReq{
		Name:   tokenName,
		Scopes: scopeList,
	})
	if err != nil {
		return fmt.Errorf("sérialisation requête jeton %q : %w", tokenName, err)
	}
	createURL := fmt.Sprintf("http://%s/api/v1/users/%s/tokens", cfg.ForgejoHost, url.PathEscape(user))
	out, _, err := curlWithResolve(ctx, cfg, r,
		"-sS", "-m", "30", "-w", "\n%{http_code}",
		"-X", "POST",
		"-u", user+":"+pass,
		"-H", "Content-Type: application/json",
		"-d", string(payload),
		createURL,
	)
	if err != nil {
		return fmt.Errorf("création du jeton Forgejo %q pour %s impossible : %w", tokenName, user, err)
	}
	code, body := splitHTTPResponse(out)
	if code != 200 && code != 201 {
		return fmt.Errorf("création du jeton Forgejo %q pour %s impossible (HTTP %d)", tokenName, user, code)
	}
	var resp forgejoTokenResp
	if err := json.Unmarshal([]byte(body), &resp); err != nil || strings.TrimSpace(resp.SHA1) == "" {
		return fmt.Errorf("création du jeton Forgejo %q pour %s impossible : jeton absent dans la réponse", tokenName, user)
	}
	return applyKubeSecretData(ctx, cfg, r, ns, secretName, nil, map[string]string{key: resp.SHA1})
}

func readEffectiveLLMAPIKey(cfg *Config) (string, error) {
	keyFile := strings.TrimSpace(cfg.EffectiveLLMAPIKeyFile())
	if keyFile == "" {
		return "", fmt.Errorf("fichier de clé API LLM/oMLX non configuré")
	}
	raw, err := os.ReadFile(keyFile)
	if err != nil {
		return "", fmt.Errorf("lecture du fichier de clé API LLM/oMLX (%s) impossible : %w", keyFile, err)
	}
	// Sans \r ni \n (MCA-313) : un saut de ligne dans la clé invalide l'en-tête Authorization dans les pods.
	cleaned := strings.ReplaceAll(strings.ReplaceAll(string(raw), "\r", ""), "\n", "")
	if cleaned == "" {
		return "", fmt.Errorf("fichier de clé API LLM/oMLX (%s) vide", keyFile)
	}
	return cleaned, nil
}

// setupAccounts crée les comptes à moindre privilège, les jetons API Forgejo, mca-api-token et omlx-credentials.
func setupAccounts(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stdout io.Writer) error {
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "\n=== Comptes et jetons (moindre privilège) ===")
	}
	pwCtrlHex, err := randomHex(16)
	if err != nil {
		return err
	}
	pwRenHex, err := randomHex(16)
	if err != nil {
		return err
	}
	pwCtrl := pwCtrlHex + "A1!"
	pwRen := pwRenHex + "A1!"

	if err := ensureForgejoUser(ctx, cfg, r, cfg.ControllerUser, pwCtrl, "mca-controller@example.local", false); err != nil {
		return err
	}
	if err := ensureForgejoUser(ctx, cfg, r, cfg.RenovateUser, pwRen, "renovate-bot@example.local", false); err != nil {
		return err
	}
	if err := ensureForgejoToken(ctx, cfg, r,
		cfg.ControllerUser, pwCtrl,
		"write:repository,write:issue,write:package,read:user",
		"mca-system", "mca-forgejo-token", "token", "mca_controller",
	); err != nil {
		return err
	}
	if err := ensureForgejoToken(ctx, cfg, r,
		cfg.RenovateUser, pwRen,
		"write:repository,write:issue,read:user,read:organization",
		"mca-system", "renovate-forgejo-token", "token", "renovate",
	); err != nil {
		return err
	}
	if err := ensureForgejoToken(ctx, cfg, r,
		cfg.AdminUser, cfg.AdminPass,
		"write:package,read:package",
		"mca-system", "mca-registry-token", "token", "mca_registry",
	); err != nil {
		return err
	}

	if readKubeSecretKey(ctx, cfg, r, "mca-system", "mca-api-token", "token") == "" {
		apiTok, err := randomHex(32)
		if err != nil {
			return err
		}
		if err := applyKubeSecretData(ctx, cfg, r, "mca-system", "mca-api-token", nil, map[string]string{
			"token": apiTok,
		}); err != nil {
			return err
		}
	}

	llmKey, err := readEffectiveLLMAPIKey(cfg)
	if err != nil {
		return err
	}
	for _, ns := range []string{"mca-system", "mca-workers"} {
		if err := applyKubeSecretData(ctx, cfg, r, ns, "omlx-credentials", nil, map[string]string{
			"api-key": llmKey,
		}); err != nil {
			return err
		}
	}

	if summary != nil {
		summary.AddConfigured(fmt.Sprintf("comptes %s et %s (jetons à portée limitée), secret oMLX dans mca-system et mca-workers", cfg.ControllerUser, cfg.RenovateUser))
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ Comptes et secrets prêts (aucun secret dans les logs ni dans Git).")
	}
	return nil
}

// setupWoodpeckerCredentials crée l'application OAuth2 Forgejo et synchronise le secret agent Woodpecker.
func setupWoodpeckerCredentials(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stdout io.Writer) error {
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "\n=== OAuth2 Woodpecker et secrets d'agents ===")
	}
	existingClient := readKubeSecretKey(ctx, cfg, r, "woodpecker", "woodpecker-credentials", "WOODPECKER_FORGEJO_CLIENT")
	agentSecret := ""
	if existingClient == "" {
		payload, err := json.Marshal(forgejoOAuth2Req{
			Name:               "Woodpecker CI",
			RedirectURIs:       []string{fmt.Sprintf("http://%s/authorize", cfg.WoodpeckerHost)},
			ConfidentialClient: true,
		})
		if err != nil {
			return fmt.Errorf("sérialisation requête OAuth2 Woodpecker : %w", err)
		}
		out, _, err := curlWithResolve(ctx, cfg, r,
			"-sS", "-m", "30", "-w", "\n%{http_code}",
			"-X", "POST",
			"-u", cfg.AdminUser+":"+cfg.AdminPass,
			"-H", "Content-Type: application/json",
			"-d", string(payload),
			fmt.Sprintf("http://%s/api/v1/user/applications/oauth2", cfg.ForgejoHost),
		)
		if err != nil {
			return fmt.Errorf("création de l'application OAuth2 Forgejo impossible : %w", err)
		}
		code, body := splitHTTPResponse(out)
		if code != 200 && code != 201 {
			return fmt.Errorf("création de l'application OAuth2 Forgejo impossible (HTTP %d)", code)
		}
		var app forgejoOAuth2Resp
		if err := json.Unmarshal([]byte(body), &app); err != nil || strings.TrimSpace(app.ClientID) == "" || strings.TrimSpace(app.ClientSecret) == "" {
			return fmt.Errorf("création de l'application OAuth2 Forgejo impossible : identifiants absents")
		}
		agentSecret, err = randomHex(32)
		if err != nil {
			return err
		}
		if err := applyKubeSecretData(ctx, cfg, r, "woodpecker", "woodpecker-credentials", nil, map[string]string{
			"WOODPECKER_AGENT_SECRET":   agentSecret,
			"WOODPECKER_FORGEJO_CLIENT": app.ClientID,
			"WOODPECKER_FORGEJO_SECRET": app.ClientSecret,
		}); err != nil {
			return err
		}
		if stdout != nil {
			_, _ = fmt.Fprintln(stdout, "  + application OAuth2 créée et secret woodpecker-credentials écrit")
		}
	} else {
		agentSecret = readKubeSecretKey(ctx, cfg, r, "woodpecker", "woodpecker-credentials", "WOODPECKER_AGENT_SECRET")
		if stdout != nil {
			_, _ = fmt.Fprintln(stdout, "  ✔ Application OAuth2 et secret agent déjà en place (aucune rotation).")
		}
	}
	if agentSecret == "" {
		return fmt.Errorf("secret woodpecker/woodpecker-credentials : WOODPECKER_AGENT_SECRET absent")
	}
	if err := applyKubeSecretData(ctx, cfg, r, "mca-ci", "woodpecker-agent-credentials", nil, map[string]string{
		"WOODPECKER_AGENT_SECRET": agentSecret,
	}); err != nil {
		return err
	}
	if summary != nil {
		summary.AddConfigured("OAuth2 Woodpecker et secrets d'agents (historique + agent MCA dédié)")
	}
	return nil
}

func ensureArgoCDAppsRepoSecret(ctx context.Context, cfg *Config, r Runner) error {
	return ensureArgoCDRepoSecret(ctx, cfg, r, "apps-gitops")
}

// ensureArgoCDRepoSecret donne à Argo CD les identifiants du contrôleur pour lire le dépôt.
func ensureArgoCDRepoSecret(ctx context.Context, cfg *Config, r Runner, repoName string) error {
	fjTok := readKubeSecretKey(ctx, cfg, r, "mca-system", "mca-forgejo-token", "token")
	if fjTok == "" {
		return fmt.Errorf("secret mca-system/mca-forgejo-token absent ou vide")
	}
	return applyKubeSecretData(ctx, cfg, r, "argocd", "repo-"+repoName,
		map[string]string{"argocd.argoproj.io/secret-type": "repository"},
		map[string]string{
			"type":     "git",
			"url":      fmt.Sprintf("http://%s/%s/%s.git", cfg.ForgejoHost, cfg.AdminUser, repoName),
			"username": cfg.ControllerUser,
			"password": fjTok,
		},
	)
}

// ensureSonarAdminSecret crée/met à jour le secret `sonarqube/sonar-admin-credentials`.
func ensureSonarAdminSecret(ctx context.Context, cfg *Config, r Runner) error {
	pass := firstNonEmpty(cfg.SonarAdminPass, "admin")
	return applyKubeSecretData(ctx, cfg, r, "sonarqube", "sonar-admin-credentials", nil, map[string]string{
		"password": pass,
	})
}
