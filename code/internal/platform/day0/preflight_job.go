package day0

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func preflightJob(ctx context.Context, cfg *Config, r Runner) ([]byte, error) {
	raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "cronjob", "renovate", "-o", "json")...)
	if err != nil {
		return nil, fmt.Errorf("lecture du CronJob renovate : %w", err)
	}
	var cron batchv1.CronJob
	if err := json.Unmarshal([]byte(raw), &cron); err != nil {
		return nil, fmt.Errorf("CronJob renovate illisible : %w", err)
	}
	spec := cron.Spec.JobTemplate.Spec
	labels := map[string]string{"app.kubernetes.io/name": "renovate-preflight"}
	spec.Template.Labels = labels
	pod := &spec.Template.Spec
	if len(pod.Containers) == 0 {
		return nil, errors.New("CronJob renovate sans conteneur")
	}
	for i, vol := range pod.Volumes {
		if vol.Name == "config" {
			pod.Volumes[i] = corev1.Volume{Name: "config", VolumeSource: corev1.VolumeSource{ConfigMap: &corev1.ConfigMapVolumeSource{LocalObjectReference: corev1.LocalObjectReference{Name: "renovate-config-candidate"}}}}
		}
	}
	pod.Containers[0].Env = append(pod.Containers[0].Env, corev1.EnvVar{Name: "RENOVATE_DRY_RUN", Value: "full"})
	// Le statut appartient au contrôleur Kubernetes. Seuls les champs souhaités sont appliqués.
	return json.Marshal(struct {
		metav1.TypeMeta
		ObjectMeta metav1.ObjectMeta `json:"metadata"`
		Spec       batchv1.JobSpec   `json:"spec"`
	}{
		TypeMeta:   metav1.TypeMeta{APIVersion: "batch/v1", Kind: "Job"},
		ObjectMeta: metav1.ObjectMeta{Name: "renovate-preflight", Namespace: "mca-system", Labels: labels}, Spec: spec,
	})
}
