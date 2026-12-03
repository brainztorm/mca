package diagnostichelper

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// Status représente la sévérité normalisée d'un constat.
type Status string

const (
	StatusOK      Status = "ok"
	StatusInfo    Status = "info"
	StatusPending Status = "pending"
	StatusFail    Status = "fail"
)

// Valid indique si le statut appartient au jeu fermé.
func (s Status) Valid() bool {
	switch s {
	case StatusOK, StatusInfo, StatusPending, StatusFail:
		return true
	}
	return false
}

// Verdict représente le verdict global d'un rapport de diagnostic.
type Verdict string

const (
	VerdictOK         Verdict = "RIEN À SIGNALER"
	VerdictWarn       Verdict = "AVERTISSEMENTS"
	VerdictIncomplete Verdict = "INCOMPLET"
	VerdictFail       Verdict = "PANNE"
)

// SolutionKind distingue une commande exécutable d'un geste opérateur.
type SolutionKind string

const (
	SolutionCommand SolutionKind = "commande"
	SolutionGesture SolutionKind = "geste"
)

// JSONFloat formate les flottants à la manière de Python (ex. 250.0 au lieu de 250).
type JSONFloat float64

// MarshalJSON sérialise le flottant en conservant le point décimal comme Python json.dumps.
func (f JSONFloat) MarshalJSON() ([]byte, error) {
	v := float64(f)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return []byte("null"), nil
	}
	abs := math.Abs(v)
	var s string
	if abs == 0 || (abs >= 1e-4 && abs < 1e16) {
		s = strconv.FormatFloat(v, 'f', -1, 64)
	} else {
		s = strconv.FormatFloat(v, 'e', -1, 64)
	}
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return []byte(s), nil
}

// Solution représente une remédiation proposée pour un constat.
type Solution struct {
	Type  SolutionKind `json:"type"`
	Texte string       `json:"texte"`
}

// Constat représente une observation datée du diagnostic.
type Constat struct {
	Couche    string     `json:"couche"`
	ID        string     `json:"id"`
	Statut    Status     `json:"statut"`
	Texte     string     `json:"texte"`
	Preuve    any        `json:"preuve"`
	Solutions []Solution `json:"solutions"`
	ObserveA  string     `json:"observe_a"`
}

// NonReleve représente un contrôle qui n'a pas pu être établi.
type NonReleve struct {
	Couche string `json:"couche"`
	ID     string `json:"id"`
	Raison string `json:"raison"`
}

// Report est le rapport unique produit par diagnostic_helper.
type Report struct {
	Plateforme string      `json:"plateforme"`
	Machine    string      `json:"machine"`
	Dossier    string      `json:"dossier"`
	Date       string      `json:"date"`
	Parcours   *string     `json:"parcours"`
	Verdict    Verdict     `json:"verdict"`
	Complet    bool        `json:"complet"`
	DureeS     JSONFloat   `json:"duree_s"`
	Causes     []string    `json:"causes"`
	Constats   []Constat   `json:"constats"`
	NonReleves []NonReleve `json:"non_releves"`
}

// MarshalJSONCompact sérialise le rapport en JSON compact UTF-8 sans échappement HTML.
func (r *Report) MarshalJSONCompact() (string, error) {
	b, err := marshalJSONCompactBytes(r)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func marshalJSONCompactBytes(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// marshalJSONSpaced reproduit json.dumps(v, ensure_ascii=False) avec séparateurs (", ", ": ").
func marshalJSONSpaced(v any) string {
	b, err := marshalJSONCompactBytes(v)
	if err != nil {
		return "null"
	}
	return spaceJSON(b)
}

func spaceJSON(compact []byte) string {
	var out strings.Builder
	out.Grow(len(compact) + len(compact)/8)
	inStr := false
	escaped := false
	for _, c := range compact {
		if inStr {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
			out.WriteByte(c)
		case ',':
			out.WriteString(", ")
		case ':':
			out.WriteString(": ")
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}

// Types d'état local, reçu d'installation, gouvernance et LAN.

// PlatformState représente le fichier .local/state/mca-state.json.
type PlatformState struct {
	Etat              *string         `json:"etat,omitempty"`
	Arretee           *bool           `json:"arretee,omitempty"`
	Quand             json.RawMessage `json:"quand,omitempty"`
	Depuis            json.RawMessage `json:"depuis,omitempty"`
	DemarrageInacheve bool            `json:"demarrage_inacheve,omitempty"`
}

// InstallationReceipt représente un reçu platform-installation.json.
type InstallationReceipt struct {
	Platform  string          `json:"platform,omitempty"`
	Directory string          `json:"directory,omitempty"`
	Context   string          `json:"context,omitempty"`
	State     string          `json:"state,omitempty"`
	Raw       json.RawMessage `json:"-"`
}

// MarshalJSON préserve l'objet JSON brut lorsqu'il provient du disque.
func (r InstallationReceipt) MarshalJSON() ([]byte, error) {
	if len(r.Raw) > 0 {
		return r.Raw, nil
	}
	type alias InstallationReceipt
	return marshalJSONCompactBytes(alias(r))
}

// LiveConfigData représente la section data du ConfigMap mca-plateforme-etat.
type LiveConfigData struct {
	HasEtat               bool
	Etat                  string
	HasDepuis             bool
	Depuis                string
	HasReplicas           bool
	Replicas              string
	HasArreteePar         bool
	ArreteePar            string
}

func parseLiveConfigData(m map[string]string) LiveConfigData {
	if m == nil {
		return LiveConfigData{}
	}
	var d LiveConfigData
	d.Etat, d.HasEtat = m["etat"]
	d.Depuis, d.HasDepuis = m["depuis"]
	d.Replicas, d.HasReplicas = m["replicas"]
	d.ArreteePar, d.HasArreteePar = m["arretee_par"]
	return d
}

// ControllerHealth représente la lecture /healthz ou /api/state du contrôleur.
type ControllerHealth struct {
	Paused bool
}

// ImageRow représente une ligne JSON produite par la sonde images.
type ImageRow struct {
	Ref          string          `json:"ref"`
	HasRef       bool            `json:"-"`
	Digest       string          `json:"digest"`
	ConfigDigest string          `json:"config_digest"`
	Manifeste    string          `json:"manifeste"`
	Role         string          `json:"role"`
	SourceCode   json.RawMessage `json:"source_code"`
	ArchiveCode  json.RawMessage `json:"archive_code"`
	DigestCode   json.RawMessage `json:"digest_code"`
}

// Types Kubernetes typés.

// K8sOwnerRef représente une référence propriétaire Kubernetes.
type K8sOwnerRef struct {
	Kind string `json:"kind"`
}

// K8sMeta représente les métadonnées Kubernetes utiles au diagnostic.
type K8sMeta struct {
	Name              string            `json:"name,omitempty"`
	Namespace         string            `json:"namespace,omitempty"`
	Labels            map[string]string `json:"labels,omitempty"`
	OwnerReferences   []K8sOwnerRef     `json:"ownerReferences,omitempty"`
	DeletionTimestamp string            `json:"deletionTimestamp,omitempty"`
}

// K8sCondition représente une condition de nœud ou de pod Kubernetes.
type K8sCondition struct {
	Type               string          `json:"type,omitempty"`
	Status             string          `json:"status,omitempty"`
	Reason             string          `json:"reason,omitempty"`
	Message            string          `json:"message,omitempty"`
	LastTransitionTime json.RawMessage `json:"lastTransitionTime,omitempty"`
	Raw                json.RawMessage `json:"-"`
}

// UnmarshalJSON décode la condition tout en préservant l'objet brut pour les preuves.
func (c *K8sCondition) UnmarshalJSON(data []byte) error {
	type alias K8sCondition
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*c = K8sCondition(a)
	c.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// MarshalJSON restitue l'objet brut lorsqu'il est présent.
func (c K8sCondition) MarshalJSON() ([]byte, error) {
	if len(c.Raw) > 0 {
		return c.Raw, nil
	}
	type alias K8sCondition
	return marshalJSONCompactBytes(alias(c))
}

// K8sContainerStateDetail représente un état waiting ou terminated de conteneur.
type K8sContainerStateDetail struct {
	Reason   string `json:"reason,omitempty"`
	ExitCode int    `json:"exitCode,omitempty"`
}

// K8sContainerState représente l'état courant ou précédent d'un conteneur.
type K8sContainerState struct {
	Running    *struct{}                `json:"running,omitempty"`
	Waiting    *K8sContainerStateDetail `json:"waiting,omitempty"`
	Terminated *K8sContainerStateDetail `json:"terminated,omitempty"`
}

// K8sContainerStatus représente le statut d'un conteneur dans un pod.
type K8sContainerStatus struct {
	Name      string            `json:"name,omitempty"`
	Image     string            `json:"image,omitempty"`
	ImageID   string            `json:"imageID,omitempty"`
	State     K8sContainerState `json:"state,omitempty"`
	LastState K8sContainerState `json:"lastState,omitempty"`
}

// K8sContainerSpec représente la spécification minimale d'un conteneur.
type K8sContainerSpec struct {
	Name  string `json:"name,omitempty"`
	Image string `json:"image,omitempty"`
}

// K8sPodSpec représente la spécification utile d'un pod.
type K8sPodSpec struct {
	Containers []K8sContainerSpec `json:"containers,omitempty"`
}

// K8sPodStatus représente le statut utile d'un pod.
type K8sPodStatus struct {
	Phase                 string               `json:"phase,omitempty"`
	Reason                string               `json:"reason,omitempty"`
	Conditions            []K8sCondition       `json:"conditions,omitempty"`
	InitContainerStatuses []K8sContainerStatus `json:"initContainerStatuses,omitempty"`
	ContainerStatuses     []K8sContainerStatus `json:"containerStatuses,omitempty"`
}

// K8sPod représente un objet Pod Kubernetes.
type K8sPod struct {
	Metadata K8sMeta      `json:"metadata,omitempty"`
	Spec     K8sPodSpec   `json:"spec,omitempty"`
	Status   K8sPodStatus `json:"status,omitempty"`
}

// K8sNodeStatus représente le statut utile d'un nœud Kubernetes.
type K8sNodeStatus struct {
	Conditions []K8sCondition `json:"conditions,omitempty"`
}

// K8sNode représente un objet Node Kubernetes.
type K8sNode struct {
	Metadata K8sMeta       `json:"metadata,omitempty"`
	Status   K8sNodeStatus `json:"status,omitempty"`
}

// K8sLabelSelector représente spec.selector d'un Deployment ou StatefulSet.
type K8sLabelSelector struct {
	MatchLabels map[string]string `json:"matchLabels,omitempty"`
}

// K8sPodTemplateSpec représente spec.template d'un Deployment ou StatefulSet.
type K8sPodTemplateSpec struct {
	Spec K8sPodSpec `json:"spec,omitempty"`
}

// K8sWorkloadSpec représente la spécification d'un Deployment ou StatefulSet.
type K8sWorkloadSpec struct {
	Replicas *int               `json:"replicas,omitempty"`
	Selector K8sLabelSelector   `json:"selector,omitempty"`
	Template K8sPodTemplateSpec `json:"template,omitempty"`
}

// K8sWorkloadStatus représente le statut d'un Deployment ou StatefulSet.
type K8sWorkloadStatus struct {
	ReadyReplicas int `json:"readyReplicas,omitempty"`
}

// K8sWorkload représente un Deployment ou StatefulSet Kubernetes.
type K8sWorkload struct {
	Kind     string            `json:"kind,omitempty"`
	Metadata K8sMeta           `json:"metadata,omitempty"`
	Spec     K8sWorkloadSpec   `json:"spec,omitempty"`
	Status   K8sWorkloadStatus `json:"status,omitempty"`
}

// K8sServiceIngress représente une entrée status.loadBalancer.ingress.
type K8sServiceIngress struct {
	IP  string          `json:"ip,omitempty"`
	Raw json.RawMessage `json:"-"`
}

// UnmarshalJSON décode l'entrée ingress tout en conservant sa forme brute.
func (i *K8sServiceIngress) UnmarshalJSON(data []byte) error {
	type alias K8sServiceIngress
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*i = K8sServiceIngress(a)
	i.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// MarshalJSON restitue la forme brute lorsqu'elle est présente.
func (i K8sServiceIngress) MarshalJSON() ([]byte, error) {
	if len(i.Raw) > 0 {
		return i.Raw, nil
	}
	type alias K8sServiceIngress
	return marshalJSONCompactBytes(alias(i))
}

// K8sService représente un objet Service Kubernetes (passerelle Traefik).
type K8sService struct {
	Status struct {
		LoadBalancer struct {
			Ingress []K8sServiceIngress `json:"ingress"`
		} `json:"loadBalancer"`
	} `json:"status"`
}

// K8sConfigMap représente un objet ConfigMap Kubernetes.
type K8sConfigMap struct {
	Data map[string]string `json:"data"`
}

// ArgoHelmParam représente un paramètre Helm d'une Application Argo CD.
type ArgoHelmParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ArgoStatus représente le statut décodé d'une Application Argo CD.
type ArgoStatus struct {
	Sync struct {
		Status string `json:"status"`
	} `json:"sync"`
	Health struct {
		Status string `json:"status"`
	} `json:"health"`
	OperationState struct {
		Phase string `json:"phase"`
	} `json:"operationState"`
	Conditions []K8sCondition `json:"conditions"`
}

// ArgoApp représente un objet Application Argo CD.
type ArgoApp struct {
	Metadata K8sMeta `json:"metadata"`
	Spec     struct {
		Source struct {
			RepoURL string `json:"repoURL"`
			Helm    struct {
				Parameters []ArgoHelmParam `json:"parameters"`
			} `json:"helm"`
		} `json:"source"`
	} `json:"spec"`
	Status json.RawMessage `json:"status"`
}

// Structures de preuves typées (ordre des champs fidèle à diagnostic_helper.py).

type EmptyProof struct{}

type FreeDiskProof struct {
	GoLibres JSONFloat `json:"go_libres"`
}

type BootProof struct {
	DemarrageMac int64     `json:"demarrage_mac"`
	EtatMemorise JSONFloat `json:"etat_memorise"`
}

type UnfinishedStartProof struct {
	DemarrageInacheve bool `json:"demarrage_inacheve"`
}

type CmdOutputProof struct {
	Code   int    `json:"code"`
	Sortie string `json:"sortie"`
}

type NoPlatformProof struct {
	Recu       string   `json:"recu"`
	Inventaire []string `json:"inventaire"`
}

type ClusterDisappearedProof struct {
	Recu              *InstallationReceipt   `json:"recu"`
	Kiac              []string               `json:"kiac"`
	AutresPlateformes []*InstallationReceipt `json:"autres_plateformes"`
	Dossiers          []string               `json:"dossiers"`
}

type MachinesStoppedProof struct {
	Machines []string `json:"machines"`
	Arretee  bool     `json:"arretee"`
}

type MachinesPartialProof struct {
	Existantes []string `json:"existantes"`
	EnMarche   []string `json:"en_marche"`
}

type MachinesMissingProof struct {
	Cluster string `json:"cluster"`
}

type ContextMissingProof struct {
	Contexte string `json:"contexte"`
}

type ClusterContextDisappearedProof struct {
	Contexte string   `json:"contexte"`
	Kiac     []string `json:"kiac"`
}

type APIUnreachableProof struct {
	Kubectl     string `json:"kubectl"`
	HealthzHTTP int    `json:"healthz_http"`
	Serveur     string `json:"serveur"`
}

type NodeNotReadyProof struct {
	Noeud      string         `json:"noeud"`
	Conditions []K8sCondition `json:"conditions"`
}

type PhantomDiskProof struct {
	Noeud      string    `json:"noeud"`
	GoFantomes JSONFloat `json:"go_fantomes"`
}

type ClockSkewProof struct {
	Source      string    `json:"source"`
	EcartS      JSONFloat `json:"ecart_s"`
	Reference52 string    `json:"reference_52_1"`
}

type ServicesStoppedProof struct {
	Replicas   *string `json:"replicas"`
	ArreteePar *string `json:"arretee_par"`
}

type PodBlockedProof struct {
	Namespace string `json:"namespace"`
	Pod       string `json:"pod"`
}

type PodUnreadyProof struct {
	Namespace string `json:"namespace"`
	Pod       string `json:"pod"`
	Raison    string `json:"raison"`
}

type ServiceUnreadyProof struct {
	Namespace string `json:"namespace"`
	Service   string `json:"service"`
	Requis    int    `json:"requis"`
	Prets     int    `json:"prets"`
	Raison    string `json:"raison"`
}

type GatewayProof struct {
	Ingress []K8sServiceIngress `json:"ingress"`
}

type EndpointProof struct {
	URL     string `json:"url"`
	Adresse string `json:"adresse"`
	HTTP    *int   `json:"http"`
	Raison  string `json:"raison"`
}

type ArgoProof struct {
	Application string          `json:"application"`
	Etat        json.RawMessage `json:"etat"`
	DureeS      *JSONFloat      `json:"duree_s"`
	DelaiS      JSONFloat       `json:"delai_s"`
}

type HostsProof struct {
	Fichier string   `json:"fichier"`
	Adresse string   `json:"adresse"`
	Noms    []string `json:"noms"`
}

type ControllerImageProof struct {
	Noeud     string `json:"noeud"`
	Reference string `json:"reference"`
	Sortie    string `json:"sortie"`
}

type ImageDiffProof struct {
	Reference         string   `json:"reference"`
	DigestCache       string   `json:"digest_cache"`
	DigestConfigCache string   `json:"digest_config_cache"`
	DepotSuivi        *string  `json:"depot_suivi"`
	Ecarts            []string `json:"ecarts"`
}

type ControllerPausedProof struct {
	Paused bool `json:"paused"`
}

type OmlxProof struct {
	AdresseVM string `json:"adresse_vm"`
	HTTPVM    int    `json:"http_vm"`
	HTTPLocal *int   `json:"http_local"`
}

type OmlxModelProof struct {
	HTTP          int    `json:"http"`
	ModeleAttendu string `json:"modele_attendu"`
	ModelePresent bool   `json:"modele_present"`
}

type BrowserMissingProof struct {
	Recherche []string `json:"recherche"`
}

type TokenMissingProof struct {
	Present bool `json:"present"`
}

type TokenInvalidProof struct {
	HTTP             *int   `json:"http"`
	IdentiteAttendue string `json:"identite_attendue"`
	IdentiteConforme bool   `json:"identite_conforme"`
}

type TokenOKProof struct {
	HTTP             int    `json:"http"`
	IdentiteAttendue string `json:"identite_attendue"`
}

type AgentsZeroProof struct {
	Agents int `json:"agents"`
}

type WoodpeckerRepoProof struct {
	Depot string `json:"depot"`
	HTTP  *int   `json:"http"`
	Actif bool   `json:"actif"`
}

type NoRepairWorkerProof struct {
	WorkerReparationActif bool `json:"worker_reparation_actif"`
}

type NetworkProbeProof struct {
	Namespace string `json:"namespace"`
	Pod       string `json:"pod"`
	Conteneur string `json:"conteneur"`
	URL       string `json:"url"`
	Methode   string `json:"methode"`
	HTTP      int    `json:"http"`
	Valide    bool   `json:"valide"`
	Erreur    string `json:"erreur,omitempty"`
}

type PlatformStateProof struct {
	Etat   string          `json:"etat"`
	Depuis json.RawMessage `json:"depuis"`
}

type UnknownErrorProof struct {
	CodeInitial string  `json:"code_initial"`
	Etape       *string `json:"etape"`
	Limite      string  `json:"limite"`
}

type osvQueryPayload struct {
	Package struct {
		Name      string `json:"name"`
		Ecosystem string `json:"ecosystem"`
	} `json:"package"`
	Version string `json:"version"`
}

type networkProbeResult struct {
	HTTP   int    `json:"http"`
	Valide bool   `json:"valide"`
	URL    string `json:"url"`
	Erreur string `json:"erreur"`
}
