package controller

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

// KubeClient encapsule les clients Kubernetes (client-go) utilisés par le contrôleur.
type KubeClient struct {
	Client  kubernetes.Interface
	Dynamic dynamic.Interface
}

var argoAppGVR = schema.GroupVersionResource{
	Group:    "argoproj.io",
	Version:  "v1alpha1",
	Resource: "applications",
}

// NewInClusterKube charge la configuration in-cluster (ou retourne nil si hors cluster).
func NewInClusterKube() *KubeClient {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		logf("Kubernetes indisponible : %v", err)
		return nil
	}
	cfg.ContentType = "application/json"
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		logf("Kubernetes indisponible : %v", err)
		return nil
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		logf("Kubernetes indisponible : %v", err)
		return nil
	}
	return &KubeClient{Client: cs, Dynamic: dyn}
}

func k8sStatus(err error) int {
	var se *apierrors.StatusError
	if errors.As(err, &se) {
		return int(se.ErrStatus.Code)
	}
	return 0
}

func (k *KubeClient) ListJobs(ns, labelSelector string) ([]batchv1.Job, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, err := k.Client.BatchV1().Jobs(ns).List(ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *KubeClient) GetJob(ns, name string) (*batchv1.Job, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return k.Client.BatchV1().Jobs(ns).Get(ctx, name, metav1.GetOptions{})
}

type explicitPodSpec struct {
	corev1.PodSpec
	HostNetwork bool `json:"hostNetwork"`
	HostPID     bool `json:"hostPID"`
}

type explicitPodTemplateSpec struct {
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              explicitPodSpec `json:"spec,omitempty"`
}

type explicitJobSpec struct {
	batchv1.JobSpec
	Template explicitPodTemplateSpec `json:"template"`
}

type explicitJob struct {
	metav1.TypeMeta
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              explicitJobSpec `json:"spec,omitempty"`
}

func marshalJobWithExplicitIsolation(job *batchv1.Job) ([]byte, error) {
	w := explicitJob{
		TypeMeta:   job.TypeMeta,
		ObjectMeta: job.ObjectMeta,
		Spec: explicitJobSpec{
			JobSpec: job.Spec,
			Template: explicitPodTemplateSpec{
				ObjectMeta: job.Spec.Template.ObjectMeta,
				Spec: explicitPodSpec{
					PodSpec:     job.Spec.Template.Spec,
					HostNetwork: job.Spec.Template.Spec.HostNetwork,
					HostPID:     job.Spec.Template.Spec.HostPID,
				},
			},
		},
	}
	if w.APIVersion == "" {
		w.APIVersion = "batch/v1"
	}
	if w.Kind == "" {
		w.Kind = "Job"
	}
	return json.Marshal(w)
}

func (k *KubeClient) CreateJob(ns string, job *batchv1.Job) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rc := k.Client.BatchV1().RESTClient()
	if rc == nil {
		_, err := k.Client.BatchV1().Jobs(ns).Create(ctx, job, metav1.CreateOptions{})
		return err
	}
	payload, err := marshalJobWithExplicitIsolation(job)
	if err != nil {
		return err
	}
	return rc.Post().
		Namespace(ns).
		Resource("jobs").
		SetHeader("Content-Type", "application/json").
		Body(payload).
		Do(ctx).
		Error()
}

type renovateContainer struct {
	Name            string                       `json:"name"`
	Image           string                       `json:"image,omitempty"`
	Command         []string                     `json:"command,omitempty"`
	Args            []string                     `json:"args,omitempty"`
	WorkingDir      string                       `json:"workingDir,omitempty"`
	EnvFrom         []corev1.EnvFromSource       `json:"envFrom,omitempty"`
	Env             []corev1.EnvVar              `json:"env,omitempty"`
	Resources       *corev1.ResourceRequirements `json:"resources,omitempty"`
	VolumeMounts    []corev1.VolumeMount         `json:"volumeMounts,omitempty"`
	ImagePullPolicy corev1.PullPolicy            `json:"imagePullPolicy,omitempty"`
	SecurityContext *corev1.SecurityContext      `json:"securityContext,omitempty"`
}

type renovatePodSpec struct {
	Volumes                      []corev1.Volume               `json:"volumes,omitempty"`
	InitContainers               []renovateContainer           `json:"initContainers,omitempty"`
	Containers                   []renovateContainer           `json:"containers"`
	RestartPolicy                corev1.RestartPolicy          `json:"restartPolicy,omitempty"`
	ServiceAccountName           string                        `json:"serviceAccountName,omitempty"`
	AutomountServiceAccountToken *bool                         `json:"automountServiceAccountToken,omitempty"`
	SecurityContext              *corev1.PodSecurityContext    `json:"securityContext,omitempty"`
	ImagePullSecrets             []corev1.LocalObjectReference `json:"imagePullSecrets,omitempty"`
	NodeSelector                 map[string]string             `json:"nodeSelector,omitempty"`
	Tolerations                  []corev1.Toleration           `json:"tolerations,omitempty"`
	Affinity                     *corev1.Affinity              `json:"affinity,omitempty"`
}

type renovatePodMeta struct {
	Labels      map[string]string `json:"labels,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

type renovatePodTemplateSpec struct {
	Metadata renovatePodMeta `json:"metadata,omitzero"`
	Spec     renovatePodSpec `json:"spec"`
}

type renovateJobSpec struct {
	BackoffLimit            *int32                  `json:"backoffLimit,omitempty"`
	ActiveDeadlineSeconds   *int64                  `json:"activeDeadlineSeconds,omitempty"`
	TTLSecondsAfterFinished *int32                  `json:"ttlSecondsAfterFinished,omitempty"`
	Template                renovatePodTemplateSpec `json:"template"`
}

type renovateJobMeta struct {
	Name            string                  `json:"name,omitempty"`
	Namespace       string                  `json:"namespace,omitempty"`
	Labels          map[string]string       `json:"labels,omitempty"`
	OwnerReferences []metav1.OwnerReference `json:"ownerReferences,omitempty"`
}

type renovateJobManifest struct {
	APIVersion string          `json:"apiVersion"`
	Kind       string          `json:"kind"`
	Metadata   renovateJobMeta `json:"metadata"`
	Spec       renovateJobSpec `json:"spec"`
}

func toRenovateContainers(src []corev1.Container) []renovateContainer {
	if len(src) == 0 {
		return nil
	}
	out := make([]renovateContainer, len(src))
	for i, c := range src {
		var res *corev1.ResourceRequirements
		if len(c.Resources.Limits) > 0 || len(c.Resources.Requests) > 0 || len(c.Resources.Claims) > 0 {
			r := c.Resources
			res = &r
		}
		out[i] = renovateContainer{
			Name:            c.Name,
			Image:           c.Image,
			Command:         c.Command,
			Args:            c.Args,
			WorkingDir:      c.WorkingDir,
			EnvFrom:         c.EnvFrom,
			Env:             c.Env,
			Resources:       res,
			VolumeMounts:    c.VolumeMounts,
			ImagePullPolicy: c.ImagePullPolicy,
			SecurityContext: c.SecurityContext,
		}
	}
	return out
}

func marshalRenovateJob(job *batchv1.Job) ([]byte, error) {
	// Conserve le modèle exact du CronJob Renovate sans injecter `resources: {}`, `hostNetwork: false` ni `hostPID: false` (C-055).
	ps := job.Spec.Template.Spec
	m := renovateJobManifest{
		APIVersion: "batch/v1",
		Kind:       "Job",
		Metadata: renovateJobMeta{
			Name:            job.Name,
			Namespace:       job.Namespace,
			Labels:          job.Labels,
			OwnerReferences: job.OwnerReferences,
		},
		Spec: renovateJobSpec{
			BackoffLimit:            job.Spec.BackoffLimit,
			ActiveDeadlineSeconds:   job.Spec.ActiveDeadlineSeconds,
			TTLSecondsAfterFinished: job.Spec.TTLSecondsAfterFinished,
			Template: renovatePodTemplateSpec{
				Metadata: renovatePodMeta{
					Labels:      job.Spec.Template.Labels,
					Annotations: job.Spec.Template.Annotations,
				},
				Spec: renovatePodSpec{
					Volumes:                      ps.Volumes,
					InitContainers:               toRenovateContainers(ps.InitContainers),
					Containers:                   toRenovateContainers(ps.Containers),
					RestartPolicy:                ps.RestartPolicy,
					ServiceAccountName:           ps.ServiceAccountName,
					AutomountServiceAccountToken: ps.AutomountServiceAccountToken,
					SecurityContext:              ps.SecurityContext,
					ImagePullSecrets:             ps.ImagePullSecrets,
					NodeSelector:                 ps.NodeSelector,
					Tolerations:                  ps.Tolerations,
					Affinity:                     ps.Affinity,
				},
			},
		},
	}
	return json.Marshal(m)
}

func (k *KubeClient) CreateRenovateJob(ns string, job *batchv1.Job) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rc := k.Client.BatchV1().RESTClient()
	if rc == nil {
		_, err := k.Client.BatchV1().Jobs(ns).Create(ctx, job, metav1.CreateOptions{})
		return err
	}
	payload, err := marshalRenovateJob(job)
	if err != nil {
		return err
	}
	return rc.Post().
		Namespace(ns).
		Resource("jobs").
		SetHeader("Content-Type", "application/json").
		Body(payload).
		Do(ctx).
		Error()
}

func (k *KubeClient) GetCronJob(ns, name string) (*batchv1.CronJob, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return k.Client.BatchV1().CronJobs(ns).Get(ctx, name, metav1.GetOptions{})
}

func (k *KubeClient) ListPods(ns, labelSelector string) ([]corev1.Pod, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, err := k.Client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: labelSelector})
	if err != nil {
		return nil, err
	}
	return list.Items, nil
}

func (k *KubeClient) GetPodLog(ns, name string, tailLines, limitBytes *int64) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	opts := &corev1.PodLogOptions{TailLines: tailLines, LimitBytes: limitBytes}
	stream, err := k.Client.CoreV1().Pods(ns).GetLogs(name, opts).Stream(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = stream.Close() }()
	b, err := io.ReadAll(stream)
	return string(b), err
}

func (k *KubeClient) GetArgoApp(ns, name string) (*ArgoApp, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	obj, err := k.Dynamic.Resource(argoAppGVR).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	raw, err := obj.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var app ArgoApp
	if err := json.Unmarshal(raw, &app); err != nil {
		return nil, err
	}
	return &app, nil
}

func (k *KubeClient) PatchArgoRefresh(ns, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	patch := []byte(`{"metadata":{"annotations":{"argocd.argoproj.io/refresh":"hard"}}}`)
	_, _ = k.Dynamic.Resource(argoAppGVR).Namespace(ns).Patch(ctx, name, types.MergePatchType, patch, metav1.PatchOptions{})
}
