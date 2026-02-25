package models

import "time"

type DigitalIdentityTwin struct {
	DID      string   `json:"did"`
	Type     string   `json:"type"`
	Identity Identity `json:"identity"`
	Behavior Behavior `json:"behavior"`
	Metadata Metadata `json:"metadata"`
}

type Identity struct {
	CodeHash       string   `json:"codeHash"`
	SBOM           []SBOMEntry `json:"sbom,omitempty"`
	PipelineName   string   `json:"pipelineName,omitempty"`
	TriggerUser    string   `json:"triggerUser,omitempty"`
	RepoURL        string   `json:"repoUrl,omitempty"`
	CommitHash     string   `json:"commitHash,omitempty"`
	Branch         string   `json:"branch,omitempty"`
	ImageDigest    string   `json:"imageDigest,omitempty"`
	Namespace      string   `json:"namespace,omitempty"`
	ServiceAccount string   `json:"serviceAccount,omitempty"`
}

type SBOMEntry struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	PURL    string `json:"purl,omitempty"`
}

type Behavior struct {
	RecentActions    []Action        `json:"recentActions,omitempty"`
	ResourceTargets  []ResourceTarget `json:"resourceTargets,omitempty"`
	LastAttestation  *time.Time      `json:"lastAttestation,omitempty"`
	AttestationCount int             `json:"attestationCount,omitempty"`
	AnomalyScore     float64         `json:"anomalyScore,omitempty"`
	RiskLevel        string          `json:"riskLevel,omitempty"`
}

type Action struct {
	Timestamp time.Time              `json:"timestamp"`
	Type      string                 `json:"type"`
	Target    string                 `json:"target,omitempty"`
	Outcome   string                 `json:"outcome,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

type ResourceTarget struct {
	ResourceID   string    `json:"resourceId"`
	ResourceType string    `json:"resourceType,omitempty"`
	Sensitivity  string    `json:"sensitivity"`
	AccessCount  int       `json:"accessCount,omitempty"`
	LastAccess   *time.Time `json:"lastAccess,omitempty"`
	Permissions  []string  `json:"permissions,omitempty"`
}

type Metadata struct {
	Created time.Time         `json:"created"`
	Updated time.Time         `json:"updated"`
	Version int               `json:"version,omitempty"`
	Owners  []string          `json:"owners,omitempty"`
	Tags    map[string]string `json:"tags,omitempty"`
	TTL     int               `json:"ttl,omitempty"`
}

type DITFilter struct {
	Type   string
	Limit  int
	Offset int
}

type StoredAttestation struct {
	ID               string                 `json:"id"`
	DID              string                 `json:"did"`
	Attestation      map[string]interface{} `json:"attestation"`
	IssuedAt         time.Time              `json:"issuedAt"`
	ExpiresAt        time.Time              `json:"expiresAt"`
	Revoked          bool                   `json:"revoked"`
	RevokedAt        *time.Time             `json:"revokedAt,omitempty"`
	RevocationReason string                 `json:"revocationReason,omitempty"`
}
