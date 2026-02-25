package collector

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intent-gate/collectors/k8s-sidecar/internal/config"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/emitter"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/model"
	"github.com/rs/zerolog/log"
)

type PodCollector struct {
	cfg     *config.Config
	emitter *emitter.KafkaEmitter
}

func NewPodCollector(cfg *config.Config, em *emitter.KafkaEmitter) *PodCollector {
	return &PodCollector{
		cfg:     cfg,
		emitter: em,
	}
}

func (c *PodCollector) Start(ctx context.Context) {
	c.emitStartupEvent()

	go c.watchSecretMounts(ctx)

	<-ctx.Done()

	c.emitShutdownEvent()
}

func (c *PodCollector) emitStartupEvent() {
	event := model.NewTelemetryEvent(c.cfg.PodName, c.cfg.Namespace, c.cfg.ServiceAccount)
	event.Action = model.EventAction{
		Type:    "build-start",
		Outcome: "pending",
		Metadata: map[string]interface{}{
			"node": c.cfg.NodeName,
		},
	}

	imageDigest := c.getImageDigest()
	if imageDigest != "" {
		event.Context.CodeHash = imageDigest
	}

	if err := c.emitter.Emit(event); err != nil {
		log.Error().Err(err).Msg("Failed to emit startup event")
	} else {
		log.Info().Str("podName", c.cfg.PodName).Msg("Emitted startup event")
	}
}

func (c *PodCollector) emitShutdownEvent() {
	event := model.NewTelemetryEvent(c.cfg.PodName, c.cfg.Namespace, c.cfg.ServiceAccount)
	event.Action = model.EventAction{
		Type:    "build-end",
		Outcome: "success",
	}

	if err := c.emitter.Emit(event); err != nil {
		log.Error().Err(err).Msg("Failed to emit shutdown event")
	} else {
		log.Info().Str("podName", c.cfg.PodName).Msg("Emitted shutdown event")
	}
}

func (c *PodCollector) watchSecretMounts(ctx context.Context) {
	secretPaths := c.findSecretMounts()
	if len(secretPaths) == 0 {
		log.Info().Msg("No secret mounts found to watch")
		return
	}

	log.Info().Strs("paths", secretPaths).Msg("Watching secret mounts")

	accessTimes := make(map[string]time.Time)
	for _, path := range secretPaths {
		accessTimes[path] = time.Now()
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, path := range secretPaths {
				info, err := os.Stat(path)
				if err != nil {
					continue
				}

				lastAccess := accessTimes[path]
				if info.ModTime().After(lastAccess) {
					c.emitSecretAccessEvent(path)
					accessTimes[path] = info.ModTime()
				}
			}
		}
	}
}

func (c *PodCollector) findSecretMounts() []string {
	var secretPaths []string

	mountsFile := "/proc/self/mounts"
	data, err := os.ReadFile(mountsFile)
	if err != nil {
		log.Warn().Err(err).Msg("Could not read mounts file")
		return secretPaths
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		mountPoint := fields[1]
		if strings.Contains(mountPoint, "secret") ||
			strings.Contains(mountPoint, "secrets") ||
			strings.Contains(fields[0], "secret") {
			secretPaths = append(secretPaths, mountPoint)
		}
	}

	commonSecretPaths := []string{
		"/var/run/secrets/kubernetes.io/serviceaccount",
		"/etc/secrets",
		"/secrets",
	}
	for _, path := range commonSecretPaths {
		if _, err := os.Stat(path); err == nil {
			if !contains(secretPaths, path) {
				secretPaths = append(secretPaths, path)
			}
		}
	}

	return secretPaths
}

func (c *PodCollector) emitSecretAccessEvent(secretPath string) {
	event := model.NewTelemetryEvent(c.cfg.PodName, c.cfg.Namespace, c.cfg.ServiceAccount)

	secretName := filepath.Base(secretPath)
	secretType := "k8s-secret"
	if strings.Contains(secretPath, "serviceaccount") {
		secretType = "k8s-service-account-token"
	}

	event.Action = model.EventAction{
		Type:    "secret-access",
		Target:  secretPath,
		Outcome: "success",
		SecretRequest: &model.SecretRequestInfo{
			SecretID:   secretName,
			SecretType: secretType,
		},
	}

	if err := c.emitter.Emit(event); err != nil {
		log.Error().Err(err).Str("path", secretPath).Msg("Failed to emit secret access event")
	} else {
		log.Info().Str("path", secretPath).Msg("Emitted secret access event")
	}
}

func (c *PodCollector) getImageDigest() string {
	digestFile := "/etc/podinfo/image-digest"
	if data, err := os.ReadFile(digestFile); err == nil {
		return strings.TrimSpace(string(data))
	}

	containerIdFile := "/proc/self/cgroup"
	if data, err := os.ReadFile(containerIdFile); err == nil {
		hash := sha256.Sum256(data)
		return fmt.Sprintf("sha256:%x", hash)
	}

	return ""
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
