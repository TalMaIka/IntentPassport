package models

import "time"

type TelemetryEvent struct {
	EventID   string            `json:"eventId"`
	Timestamp time.Time         `json:"timestamp"`
	Source    EventSource       `json:"source"`
	Context   *EventContext     `json:"context,omitempty"`
	Action    EventAction       `json:"action"`
	Tracing   *TracingInfo      `json:"tracing,omitempty"`
}

type EventSource struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	DID       string          `json:"did,omitempty"`
	Collector *CollectorInfo  `json:"collector,omitempty"`
}

type CollectorInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type EventContext struct {
	PipelineName string         `json:"pipelineName,omitempty"`
	BuildNumber  int            `json:"buildNumber,omitempty"`
	TriggerUser  string         `json:"triggerUser,omitempty"`
	TriggerType  string         `json:"triggerType,omitempty"`
	RepoURL      string         `json:"repoUrl,omitempty"`
	CommitHash   string         `json:"commitHash,omitempty"`
	CodeHash     string         `json:"codeHash,omitempty"`
	Branch       string         `json:"branch,omitempty"`
	Environment  string         `json:"environment,omitempty"`
	Kubernetes   *K8sContext    `json:"kubernetes,omitempty"`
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
	Duration      int                    `json:"duration,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	SecretRequest *SecretRequestInfo     `json:"secretRequest,omitempty"`
	Error         *ErrorInfo             `json:"error,omitempty"`
}

type SecretRequestInfo struct {
	SecretID             string   `json:"secretId"`
	SecretType           string   `json:"secretType"`
	RequestedPermissions []string `json:"requestedPermissions,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Stack   string `json:"stack,omitempty"`
}

type TracingInfo struct {
	TraceID      string `json:"traceId,omitempty"`
	SpanID       string `json:"spanId,omitempty"`
	ParentSpanID string `json:"parentSpanId,omitempty"`
}

func (e *TelemetryEvent) IsSecretRequest() bool {
	return e.Action.Type == "secret-request" || e.Action.Type == "attestation-request"
}

func (e *TelemetryEvent) GetDID() string {
	if e.Source.DID != "" {
		return e.Source.DID
	}
	return "did:intent:" + e.Source.Type + ":" + e.Source.ID
}
