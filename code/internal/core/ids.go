package core

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	prRefRe   = regexp.MustCompile(`^refs/pull/(\d+)/(head|merge)$`)
	nonSlugRe = regexp.MustCompile(`[^a-z0-9-]`)
)

// ParsePRNumber extrait le numéro de PR d'une référence Git (`refs/pull/<N>/head|merge`).
func ParsePRNumber(ref string) (int, bool) {
	m := prRefRe.FindStringSubmatch(ref)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return n, true
}

// PreviewID construit l'identifiant stable d'une préproduction (minuscules, alphanumérique + tirets, max 50 caractères).
func PreviewID(project string, pr, pipeline int) string {
	raw := strings.ToLower(fmt.Sprintf("%s-pr%d-r%d", project, pr, pipeline))
	pid := nonSlugRe.ReplaceAllString(raw, "-")
	pid = SliceRunes(pid, 50)
	return strings.Trim(pid, "-")
}

// ShortSHA retourne les 12 premiers caractères d'un SHA Git.
func ShortSHA(sha string) string {
	return SliceRunes(sha, 12)
}

// ImageTag retourne l'étiquette d'image `<short_sha>-<pipeline>`.
func ImageTag(sha string, pipeline int) string {
	return fmt.Sprintf("%s-%d", ShortSHA(sha), pipeline)
}

// TaskKey retourne la clé de tâche `<repo>#<pr>`.
func TaskKey(repo string, pr int) string {
	return fmt.Sprintf("%s#%d", repo, pr)
}

// SonarProjectKey retourne la clé SonarQube (`<projet>-pr<N>` si pr != 0, sinon `<projet>`).
func SonarProjectKey(project *Project, pr int) string {
	name := ""
	if project != nil {
		name = project.Name
	}
	if pr != 0 {
		return fmt.Sprintf("%s-pr%d", name, pr)
	}
	return name
}

// PreviewNamespace retourne le nom du namespace Kubernetes de préproduction (max 63 caractères).
func PreviewNamespace(pid string) string {
	return SliceRunes("preview-"+pid, 63)
}

// RenderPreviewFiles génère les trois fichiers GitOps d'un overlay de préproduction.
func RenderPreviewFiles(project *Project, pid, digest string, meta PreviewMeta) map[string]string {
	ns := PreviewNamespace(pid)
	baseRel := "../../" + project.GitOps.Base

	kustomization := Kustomization{
		APIVersion: "kustomize.config.k8s.io/v1beta1",
		Kind:       "Kustomization",
		Namespace:  ns,
		Resources:  []string{"namespace.yaml", baseRel},
		Images:     []KustomizeImage{{Name: project.Image, Digest: digest}},
		Labels: []KustomizeLabel{{
			Pairs:            map[string]string{"mca.io/preview": pid},
			IncludeSelectors: false,
		}},
	}
	namespace := NamespaceManifest{
		APIVersion: "v1",
		Kind:       "Namespace",
		Metadata: NamespaceMeta{
			Name: ns,
			Labels: OrderedStringMap{
				{Key: "mca.io/role", Value: "preview"},
				{Key: "mca.io/project", Value: project.Name},
			},
		},
	}
	return map[string]string{
		fmt.Sprintf("previews/%s/kustomization.yaml", pid): ToYAML(kustomization) + "\n",
		fmt.Sprintf("previews/%s/namespace.yaml", pid):     ToYAML(namespace) + "\n",
		fmt.Sprintf("previews/%s/mca.json", pid):        MarshalASCIIPrettyJSON(meta, 2) + "\n",
	}
}

// ApplyProductionDigest retourne une copie profonde de `kustomization` avec `images` et `replicas` mis à jour.
// L'objet d'origine n'est jamais muté et les clés étrangères (ex. `commonAnnotations`) sont conservées.
func ApplyProductionDigest(kustomization *Kustomization, image, digest string, replicas int) *Kustomization {
	clone := &Kustomization{}
	if kustomization != nil {
		raw, err := json.Marshal(kustomization)
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(raw, clone); err != nil {
			panic(err)
		}
	}
	clone.hasImages = true
	clone.Images = []KustomizeImage{{Name: image, Digest: digest}}

	clone.hasReplicas = true
	if len(clone.Replicas) > 0 {
		out := make([]KustomizeReplica, len(clone.Replicas))
		for i, r := range clone.Replicas {
			out[i] = KustomizeReplica{Name: r.Name, Count: replicas}
		}
		clone.Replicas = out
	} else {
		clone.Replicas = []KustomizeReplica{}
	}
	return clone
}

// NewToken génère un jeton aléatoire URL-safe (comme `secrets.token_urlsafe(n)`, défaut n=24).
func NewToken(n int) string {
	if n <= 0 {
		n = 24
	}
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

// ConstEq compare deux chaînes en temps constant (comme `secrets.compare_digest`).
func ConstEq(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
