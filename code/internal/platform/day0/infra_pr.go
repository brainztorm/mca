package day0

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

var errInfraAlreadyCurrent = errors.New("image déjà publiée")

var infraCommitSHA = regexp.MustCompile(`^[a-f0-9]{40}$`)

func infraRepoPath(cfg *Config) string {
	return "/repos/" + url.PathEscape(cfg.AdminUser) + "/infra-gitops"
}

// PublishInfraPR applies one commit on a branch cut from main, then opens and validates a PR.
func PublishInfraPR(ctx context.Context, cfg *Config, r Runner, title string, edit func(string) error) (int, error) {
	return publishInfraPR(ctx, cfg, r, title, func(repo string, git func(...string) (string, error)) error {
		if err := edit(repo); err != nil {
			return err
		}
		if _, err := git("add", "--all"); err != nil {
			return err
		}
		_, err := git("commit", "-m", title)
		return err
	})
}

// RevertInfraPR reverts a commit from an earlier fast-forward publication via a new checked PR.
func RevertInfraPR(ctx context.Context, cfg *Config, r Runner, revision string) (int, error) {
	if !infraCommitSHA.MatchString(revision) {
		return 0, fmt.Errorf("révision de réversion invalide")
	}
	return publishInfraPR(ctx, cfg, r, "Revert infra-gitops "+revision[:12], func(_ string, git func(...string) (string, error)) error {
		_, err := git("revert", "--no-edit", revision)
		return err
	})
}

func publishInfraPR(ctx context.Context, cfg *Config, r Runner, title string, commit func(string, func(...string) (string, error)) error) (int, error) {
	dir, err := os.MkdirTemp("", "mca-infra-pr-")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	repo := filepath.Join(dir, "repo")
	addr := ResolveTraefikLBIP(ctx, cfg, r)
	if !isValidEndpoint(addr) {
		return 0, fmt.Errorf("adresse de la passerelle Forgejo illisible")
	}
	auth := base64.StdEncoding.EncodeToString([]byte(cfg.AdminUser + ":" + cfg.AdminPass))
	gitOpts := []string{"-c", "credential.helper=", "-c", "credential.interactive=false",
		"-c", "http.extraHeader=Host: " + cfg.ForgejoHost, "-c", "http.extraHeader=Authorization: Basic " + auth,
		"-c", "user.name=" + cfg.AdminUser, "-c", "user.email=" + firstNonEmpty(cfg.AdminEmail, cfg.AdminUser+"@localhost"),
		"-c", "commit.gpgsign=false"}
	git := func(args ...string) (string, error) {
		params := append(append([]string(nil), gitOpts...), args...)
		out, _, err := r.Run(ctx, "git", params...)
		if err != nil {
			return "", fmt.Errorf("infra-gitops : git %s en échec", args[0])
		}
		return strings.TrimSpace(out), nil
	}
	remote := (&url.URL{Scheme: "http", Host: addr, Path: "/" + cfg.AdminUser + "/infra-gitops.git"}).String()
	if _, err := git("clone", "--branch", "main", "--single-branch", "--", remote, repo); err != nil {
		return 0, err
	}
	gitInRepo := func(args ...string) (string, error) {
		return git(append([]string{"-C", repo}, args...)...)
	}
	branch := filepath.Base(dir)
	if _, err := gitInRepo("switch", "-c", branch); err != nil {
		return 0, err
	}
	if err := commit(repo, gitInRepo); err != nil {
		return 0, err
	}
	head, err := gitInRepo("rev-parse", "HEAD")
	if err != nil || !infraCommitSHA.MatchString(head) {
		return 0, fmt.Errorf("infra-gitops : SHA de publication illisible")
	}
	if _, err := gitInRepo("push", "origin", "HEAD:refs/heads/"+branch); err != nil {
		return 0, err
	}
	payload, _ := json.Marshal(map[string]string{"base": "main", "head": branch, "title": title})
	status, body := forgejoAPI(ctx, cfg, r, "POST", infraRepoPath(cfg)+"/pulls", string(payload))
	if status != 201 {
		return 0, fmt.Errorf("ouverture de la PR infra-gitops refusée (HTTP %d, branche %s)", status, branch)
	}
	var pr struct {
		Number int `json:"number"`
		Head   struct{ SHA string }
	}
	if json.Unmarshal([]byte(body), &pr) != nil || pr.Number <= 0 || pr.Head.SHA != head {
		return pr.Number, fmt.Errorf("réponse Forgejo invalide après ouverture de la PR infra-gitops")
	}
	return pr.Number, mergeCheckedInfraPR(ctx, cfg, r, pr.Number, head)
}

func mergeCheckedInfraPR(ctx context.Context, cfg *Config, r Runner, pr int, head string) error {
	required := firstNonEmpty(cfg.InfraCheckContext, "ci/woodpecker/pr/infra-check")
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	err := waitForCondition(ctx, cfg, required, 10*time.Minute, 2*time.Second, func() (bool, string) {
		path := infraRepoPath(cfg) + "/commits/" + head + "/statuses?sort=recentupdate&limit=50"
		status, body := forgejoAPI(ctx, cfg, r, "GET", path, "")
		var checks []struct {
			Context string `json:"context"`
			Status  string `json:"status"`
		}
		if status != 200 || json.Unmarshal([]byte(body), &checks) != nil {
			return false, fmt.Sprintf("statuts indisponibles (HTTP %d)", status)
		}
		for _, check := range checks {
			if check.Context == required {
				return check.Status == "success", check.Status
			}
		}
		return false, "contrôle absent"
	})
	if err != nil {
		return fmt.Errorf("PR infra-gitops %d : %w", pr, err)
	}
	payload, _ := json.Marshal(map[string]any{
		"Do": "fast-forward-only", "head_commit_id": head, "delete_branch_after_merge": true,
	})
	status, _ := forgejoAPI(ctx, cfg, r, "POST", fmt.Sprintf("%s/pulls/%d/merge", infraRepoPath(cfg), pr), string(payload))
	if status != 200 && status != 204 {
		return fmt.Errorf("fusion de la PR infra-gitops %d refusée (HTTP %d)", pr, status)
	}
	return nil
}

func updatePublishedImage(raw []byte, key, ref string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("valeurs publiées invalides")
	}
	root := doc.Content[0]
	var images *yaml.Node
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == "images" {
			images = root.Content[i+1]
			break
		}
	}
	if images == nil || images.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("bloc images absent des valeurs publiées")
	}
	for i := 0; i < len(images.Content); i += 2 {
		if images.Content[i].Value == key {
			if images.Content[i+1].Value == ref {
				return raw, nil
			}
			value := images.Content[i+1]
			value.Kind, value.Tag, value.Value = yaml.ScalarNode, "!!str", ref
			return encodePublishedValues(&doc)
		}
	}
	images.Content = append(images.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: ref})
	return encodePublishedValues(&doc)
}

func encodePublishedValues(doc *yaml.Node) ([]byte, error) {
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return out.Bytes(), enc.Close()
}
