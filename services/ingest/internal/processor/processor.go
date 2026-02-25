package processor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/intent-gate/services/ingest/internal/config"
	"github.com/intent-gate/services/ingest/internal/models"
	"github.com/rs/zerolog/log"
)

type EventProcessor struct {
	redis       *redis.Client
	ditStoreAddr string
	psimAddr     string
}

func NewEventProcessor(cfg *config.Config) (*EventProcessor, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &EventProcessor{
		redis:        rdb,
		ditStoreAddr: cfg.DITStoreGRPCAddr,
		psimAddr:     cfg.PSimGRPCAddr,
	}, nil
}

func (p *EventProcessor) Process(ctx context.Context, event *models.TelemetryEvent) error {
	did := event.GetDID()

	if err := p.updateDIT(ctx, did, event); err != nil {
		log.Error().Err(err).Str("did", did).Msg("Failed to update DIT")
	}

	if event.IsSecretRequest() {
		return p.handleSecretRequest(ctx, event)
	}

	return nil
}

func (p *EventProcessor) updateDIT(ctx context.Context, did string, event *models.TelemetryEvent) error {
	ditKey := fmt.Sprintf("dit:%s", did)

	action := map[string]interface{}{
		"timestamp": event.Timestamp.Format(time.RFC3339),
		"type":      event.Action.Type,
		"target":    event.Action.Target,
		"outcome":   event.Action.Outcome,
	}
	actionJSON, _ := json.Marshal(action)

	pipe := p.redis.TxPipeline()

	pipe.HSet(ctx, ditKey, map[string]interface{}{
		"did":     did,
		"type":    event.Source.Type,
		"updated": time.Now().Format(time.RFC3339),
	})

	if event.Context != nil {
		if event.Context.CodeHash != "" {
			pipe.HSet(ctx, ditKey, "codeHash", event.Context.CodeHash)
		}
		if event.Context.PipelineName != "" {
			pipe.HSet(ctx, ditKey, "pipelineName", event.Context.PipelineName)
		}
		if event.Context.TriggerUser != "" {
			pipe.HSet(ctx, ditKey, "triggerUser", event.Context.TriggerUser)
		}
		if event.Context.RepoURL != "" {
			pipe.HSet(ctx, ditKey, "repoUrl", event.Context.RepoURL)
		}
	}

	actionsKey := fmt.Sprintf("dit:%s:actions", did)
	pipe.LPush(ctx, actionsKey, actionJSON)
	pipe.LTrim(ctx, actionsKey, 0, 99)

	if event.Action.Target != "" {
		targetsKey := fmt.Sprintf("dit:%s:targets", did)
		pipe.SAdd(ctx, targetsKey, event.Action.Target)
	}

	pipe.Expire(ctx, ditKey, 24*time.Hour)
	pipe.Expire(ctx, fmt.Sprintf("dit:%s:actions", did), 24*time.Hour)
	pipe.Expire(ctx, fmt.Sprintf("dit:%s:targets", did), 24*time.Hour)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to update DIT in Redis: %w", err)
	}

	if err := p.publishDITUpdate(ctx, did, event); err != nil {
		log.Warn().Err(err).Str("did", did).Msg("Failed to publish DIT update")
	}

	return nil
}

func (p *EventProcessor) publishDITUpdate(ctx context.Context, did string, event *models.TelemetryEvent) error {
	update := map[string]interface{}{
		"did":       did,
		"eventId":   event.EventID,
		"timestamp": event.Timestamp,
		"action":    event.Action.Type,
	}
	data, _ := json.Marshal(update)
	return p.redis.Publish(ctx, "dit:updates", data).Err()
}

func (p *EventProcessor) handleSecretRequest(ctx context.Context, event *models.TelemetryEvent) error {
	log.Info().
		Str("eventId", event.EventID).
		Str("did", event.GetDID()).
		Str("target", event.Action.Target).
		Msg("Processing secret request - forwarding to PSim")

	request := map[string]interface{}{
		"eventId":    event.EventID,
		"did":        event.GetDID(),
		"timestamp":  event.Timestamp,
		"action":     event.Action,
		"context":    event.Context,
	}
	data, _ := json.Marshal(request)

	if err := p.redis.Publish(ctx, "psim:requests", data).Err(); err != nil {
		return fmt.Errorf("failed to publish to PSim: %w", err)
	}

	return nil
}

func (p *EventProcessor) Close() {
	if p.redis != nil {
		p.redis.Close()
	}
}
