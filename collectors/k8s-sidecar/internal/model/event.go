package model

import (
	"time"

	"github.com/google/uuid"
)

type TelemetryEvent struct {
	EventID   string        `json:"eventId"`
	Timestamp string        `json:"timestamp"`
	Source    EventSource   `json:"source"`
	Context   *EventContext `json:"context,omitempty"`
	Action    EventAction   `json:"action"`
	Tracing   *TracingInfo  `json:"tracing,omitempty"`
}

type EventSource struct {
	Type      string         `json:"type"`
	ID        string         `json:"id"`
	DID       string         `json:"did"`
	Collector *CollectorInfo `json:"collector,omitempty"`
}

type CollectorInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type EventContext struct {
	PipelineName string      `json:"pipelineName,omitempty"`
	BuildNumber  int         `json:"buildNumber,omitempty"`
	TriggerUser  string      `json:"triggerUser,omitempty"`
	TriggerType  string      `json:"triggerType,omitempty"`
	RepoURL      string      `json:"repoUrl,omitempty"`
	CommitHash   string      `json:"commitHash,omitempty"`
	CodeHash     string      `json:"codeHash,omitempty"`
	Branch       string      `json:"branch,omitempty"`
	Environment  string      `json:"environment,omitempty"`
	Kubernetes   *K8sContext `json:"kubernetes,omitempty"`
}

type K8sContext struct {
	Namespace      string `json:"namespace,omitempty"`
	PodName        string `json:"podName,omitempty"`
	ContainerName  string `json:"containerName,omitempty"`
	ServiceAccount string `json:"serviceAccount,omitempty"`
	NodeID         string `json:"nodeId,omitempty"`
}

type EventAction struct {
	Type          string                 `json:"type"`
	Target        string                 `json:"target,omitempty"`
	Outcome       string                 `json:"outcome,omitempty"`
	Duration      int64                  `json:"duration,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	SecretRequest *SecretRequestInfo     `json:"secretRequest,omitempty"`
}

type SecretRequestInfo struct {
	SecretID             string   `json:"secretId"`
	SecretType           string   `json:"secretType"`
	RequestedPermissions []string `json:"requestedPermissions,omitempty"`
}

type TracingInfo struct {
	TraceID      string `json:"traceId,omitempty"`
	SpanID       string `json:"spanId,omitempty"`
	ParentSpanID string `json:"parentSpanId,omitempty"`
}

func NewTelemetryEvent(podName, namespace, serviceAccount string) *TelemetryEvent {
	id := namespace + "-" + podName
	return &TelemetryEvent{
		EventID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Source: EventSource{
			Type: "k8s-pod",
			ID:   id,
			DID:  "did:intent:pod:" + id,
			Collector: &CollectorInfo{
				Name:    "intent-gate-k8s-sidecar",
				Version: "1.0.0",
			},
		},
		Context: &EventContext{
			Kubernetes: &K8sContext{
				Namespace:      namespace,
				PodName:        podName,
				ServiceAccount: serviceAccount,
			},
		},
	}
}
