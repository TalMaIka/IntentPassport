package webhook

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/intent-gate/collectors/k8s-sidecar/internal/config"
	"github.com/rs/zerolog/log"
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type MutatingWebhook struct {
	cfg *config.Config
}

func NewMutatingWebhook(cfg *config.Config) *MutatingWebhook {
	return &MutatingWebhook{cfg: cfg}
}

func (w *MutatingWebhook) Handle(rw http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read request body")
		http.Error(rw, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var admissionReview admissionv1.AdmissionReview
	if err := json.Unmarshal(body, &admissionReview); err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal admission review")
		http.Error(rw, "Failed to unmarshal admission review", http.StatusBadRequest)
		return
	}

	response := w.mutate(admissionReview.Request)

	admissionReview.Response = response
	admissionReview.Response.UID = admissionReview.Request.UID

	respBytes, err := json.Marshal(admissionReview)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal response")
		http.Error(rw, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.Write(respBytes)
}

func (w *MutatingWebhook) mutate(req *admissionv1.AdmissionRequest) *admissionv1.AdmissionResponse {
	if req.Kind.Kind != "Pod" {
		return &admissionv1.AdmissionResponse{Allowed: true}
	}

	var pod corev1.Pod
	if err := json.Unmarshal(req.Object.Raw, &pod); err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal pod")
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: "Failed to unmarshal pod: " + err.Error(),
			},
		}
	}

	if !w.shouldInject(&pod) {
		log.Debug().
			Str("name", pod.Name).
			Str("namespace", req.Namespace).
			Msg("Skipping pod - no injection label")
		return &admissionv1.AdmissionResponse{Allowed: true}
	}

	log.Info().
		Str("name", pod.Name).
		Str("namespace", req.Namespace).
		Msg("Injecting Intent Gate sidecar")

	patch := w.createPatch(&pod, req.Namespace)
	patchBytes, err := json.Marshal(patch)
	if err != nil {
		return &admissionv1.AdmissionResponse{
			Allowed: false,
			Result: &metav1.Status{
				Message: "Failed to create patch: " + err.Error(),
			},
		}
	}

	patchType := admissionv1.PatchTypeJSONPatch
	return &admissionv1.AdmissionResponse{
		Allowed:   true,
		Patch:     patchBytes,
		PatchType: &patchType,
	}
}

func (w *MutatingWebhook) shouldInject(pod *corev1.Pod) bool {
	if pod.Labels == nil {
		return false
	}

	value, exists := pod.Labels[w.cfg.InjectLabel]
	return exists && value == "true"
}

func (w *MutatingWebhook) createPatch(pod *corev1.Pod, namespace string) []map[string]interface{} {
	var patches []map[string]interface{}

	sidecar := corev1.Container{
		Name:            "intent-gate-sidecar",
		Image:           w.cfg.SidecarImage,
		ImagePullPolicy: corev1.PullIfNotPresent,
		Env: []corev1.EnvVar{
			{
				Name: "POD_NAME",
				ValueFrom: &corev1.EnvVarSource{
					FieldRef: &corev1.ObjectFieldSelector{
						FieldPath: "metadata.name",
					},
				},
			},
			{
				Name:  "NAMESPACE",
				Value: namespace,
			},
			{
				Name: "SERVICE_ACCOUNT",
				ValueFrom: &corev1.EnvVarSource{
					FieldRef: &corev1.ObjectFieldSelector{
						FieldPath: "spec.serviceAccountName",
					},
				},
			},
			{
				Name: "NODE_NAME",
				ValueFrom: &corev1.EnvVarSource{
					FieldRef: &corev1.ObjectFieldSelector{
						FieldPath: "spec.nodeName",
					},
				},
			},
			{
				Name:  "KAFKA_BROKERS",
				Value: w.cfg.KafkaBrokers,
			},
			{
				Name:  "KAFKA_TOPIC",
				Value: w.cfg.KafkaTopic,
			},
			{
				Name:  "MODE",
				Value: "sidecar",
			},
		},
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    mustParseQuantity("10m"),
				corev1.ResourceMemory: mustParseQuantity("32Mi"),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    mustParseQuantity("100m"),
				corev1.ResourceMemory: mustParseQuantity("64Mi"),
			},
		},
	}

	if len(pod.Spec.Containers) == 0 {
		patches = append(patches, map[string]interface{}{
			"op":    "add",
			"path":  "/spec/containers",
			"value": []corev1.Container{sidecar},
		})
	} else {
		patches = append(patches, map[string]interface{}{
			"op":    "add",
			"path":  "/spec/containers/-",
			"value": sidecar,
		})
	}

	if pod.Annotations == nil {
		patches = append(patches, map[string]interface{}{
			"op":    "add",
			"path":  "/metadata/annotations",
			"value": map[string]string{},
		})
	}

	patches = append(patches, map[string]interface{}{
		"op":    "add",
		"path":  "/metadata/annotations/intent-gate.io~1injected",
		"value": "true",
	})

	return patches
}

func mustParseQuantity(s string) interface{} {
	return s
}
