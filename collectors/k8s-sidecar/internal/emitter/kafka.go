package emitter

import (
	"encoding/json"
	"fmt"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/config"
	"github.com/intent-gate/collectors/k8s-sidecar/internal/model"
	"github.com/rs/zerolog/log"
)

type KafkaEmitter struct {
	producer *kafka.Producer
	topic    string
}

func NewKafkaEmitter(cfg *config.Config) (*KafkaEmitter, error) {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": cfg.KafkaBrokers,
		"acks":              "1",
		"retries":           3,
		"linger.ms":         10,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	go func() {
		for e := range producer.Events() {
			switch ev := e.(type) {
			case *kafka.Message:
				if ev.TopicPartition.Error != nil {
					log.Warn().Err(ev.TopicPartition.Error).Msg("Failed to deliver message")
				}
			}
		}
	}()

	return &KafkaEmitter{
		producer: producer,
		topic:    cfg.KafkaTopic,
	}, nil
}

func (e *KafkaEmitter) Emit(event *model.TelemetryEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	key := event.Source.ID
	if key == "" {
		key = event.EventID
	}

	err = e.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &e.topic, Partition: kafka.PartitionAny},
		Key:            []byte(key),
		Value:          data,
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to produce message: %w", err)
	}

	return nil
}

func (e *KafkaEmitter) Close() {
	e.producer.Flush(5000)
	e.producer.Close()
}
