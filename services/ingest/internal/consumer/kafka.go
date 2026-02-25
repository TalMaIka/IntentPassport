package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/intent-gate/services/ingest/internal/config"
	"github.com/intent-gate/services/ingest/internal/metrics"
	"github.com/intent-gate/services/ingest/internal/models"
	"github.com/intent-gate/services/ingest/internal/processor"
	"github.com/rs/zerolog/log"
)

type KafkaConsumer struct {
	consumer  *kafka.Consumer
	topic     string
	processor *processor.EventProcessor
}

func NewKafkaConsumer(cfg *config.Config) (*KafkaConsumer, error) {
	kafkaConfig := &kafka.ConfigMap{
		"bootstrap.servers":  cfg.KafkaBrokers[0],
		"group.id":           cfg.KafkaGroupID,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": cfg.KafkaAutoCommit,
	}

	for i := 1; i < len(cfg.KafkaBrokers); i++ {
		(*kafkaConfig)["bootstrap.servers"] = fmt.Sprintf("%s,%s", (*kafkaConfig)["bootstrap.servers"], cfg.KafkaBrokers[i])
	}

	c, err := kafka.NewConsumer(kafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka consumer: %w", err)
	}

	proc, err := processor.NewEventProcessor(cfg)
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("failed to create event processor: %w", err)
	}

	return &KafkaConsumer{
		consumer:  c,
		topic:     cfg.KafkaTopic,
		processor: proc,
	}, nil
}

func (kc *KafkaConsumer) Start(ctx context.Context) error {
	if err := kc.consumer.Subscribe(kc.topic, nil); err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", kc.topic, err)
	}

	log.Info().Str("topic", kc.topic).Msg("Started consuming from Kafka topic")

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Context cancelled, stopping Kafka consumer")
			return nil
		default:
			msg, err := kc.consumer.ReadMessage(100 * time.Millisecond)
			if err != nil {
				if kafkaErr, ok := err.(kafka.Error); ok && kafkaErr.Code() == kafka.ErrTimedOut {
					continue
				}
				log.Error().Err(err).Msg("Error reading message from Kafka")
				metrics.IngestErrors.WithLabelValues("kafka_read").Inc()
				continue
			}

			kc.processMessage(ctx, msg)
		}
	}
}

func (kc *KafkaConsumer) processMessage(ctx context.Context, msg *kafka.Message) {
	startTime := time.Now()
	metrics.IngestEventsReceived.Inc()

	var event models.TelemetryEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal telemetry event")
		metrics.IngestErrors.WithLabelValues("unmarshal").Inc()
		return
	}

	if err := kc.processor.Process(ctx, &event); err != nil {
		log.Error().
			Err(err).
			Str("eventId", event.EventID).
			Str("sourceType", event.Source.Type).
			Msg("Failed to process event")
		metrics.IngestErrors.WithLabelValues("process").Inc()
		return
	}

	duration := time.Since(startTime).Seconds()
	metrics.IngestProcessingDuration.Observe(duration)
	metrics.IngestEventsProcessed.Inc()

	log.Debug().
		Str("eventId", event.EventID).
		Str("sourceType", event.Source.Type).
		Str("actionType", event.Action.Type).
		Float64("durationMs", duration*1000).
		Msg("Event processed successfully")

	if _, err := kc.consumer.CommitMessage(msg); err != nil {
		log.Error().Err(err).Msg("Failed to commit message offset")
	}
}

func (kc *KafkaConsumer) Close() {
	if kc.processor != nil {
		kc.processor.Close()
	}
	if kc.consumer != nil {
		kc.consumer.Close()
	}
}
