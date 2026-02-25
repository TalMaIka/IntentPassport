package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/intent-gate/services/dit-store/internal/config"
	"github.com/intent-gate/services/dit-store/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type DITStore struct {
	redis   *redis.Client
	db      *pgxpool.Pool
	ttl     time.Duration
}

func NewDITStore(ctx context.Context, cfg *config.Config) (*DITStore, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}
	poolConfig.MaxConns = int32(cfg.MaxDBConnections)

	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := initSchema(ctx, db); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &DITStore{
		redis: rdb,
		db:    db,
		ttl:   time.Duration(cfg.DITTTLSeconds) * time.Second,
	}, nil
}

func initSchema(ctx context.Context, db *pgxpool.Pool) error {
	schema := `
		CREATE TABLE IF NOT EXISTS digital_identity_twins (
			did TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			identity JSONB NOT NULL,
			behavior JSONB NOT NULL DEFAULT '{}',
			metadata JSONB NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			version INT NOT NULL DEFAULT 1
		);

		CREATE INDEX IF NOT EXISTS idx_dit_type ON digital_identity_twins(type);
		CREATE INDEX IF NOT EXISTS idx_dit_updated ON digital_identity_twins(updated_at);

		CREATE TABLE IF NOT EXISTS dit_events (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			did TEXT NOT NULL REFERENCES digital_identity_twins(did) ON DELETE CASCADE,
			event_type TEXT NOT NULL,
			event_data JSONB NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE INDEX IF NOT EXISTS idx_dit_events_did ON dit_events(did);
		CREATE INDEX IF NOT EXISTS idx_dit_events_created ON dit_events(created_at);

		CREATE TABLE IF NOT EXISTS attestations (
			id TEXT PRIMARY KEY,
			did TEXT NOT NULL,
			attestation JSONB NOT NULL,
			issued_at TIMESTAMPTZ NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			revoked BOOLEAN NOT NULL DEFAULT FALSE,
			revoked_at TIMESTAMPTZ,
			revocation_reason TEXT
		);

		CREATE INDEX IF NOT EXISTS idx_attestations_did ON attestations(did);
		CREATE INDEX IF NOT EXISTS idx_attestations_expires ON attestations(expires_at);
	`

	_, err := db.Exec(ctx, schema)
	return err
}

func (s *DITStore) Get(ctx context.Context, did string) (*models.DigitalIdentityTwin, error) {
	cacheKey := fmt.Sprintf("dit:%s", did)
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var dit models.DigitalIdentityTwin
		if err := json.Unmarshal([]byte(cached), &dit); err == nil {
			return &dit, nil
		}
	}

	var dit models.DigitalIdentityTwin
	var identityJSON, behaviorJSON, metadataJSON []byte

	err = s.db.QueryRow(ctx, `
		SELECT did, type, identity, behavior, metadata, created_at, updated_at, version
		FROM digital_identity_twins WHERE did = $1
	`, did).Scan(
		&dit.DID, &dit.Type, &identityJSON, &behaviorJSON, &metadataJSON,
		&dit.Metadata.Created, &dit.Metadata.Updated, &dit.Metadata.Version,
	)

	if err != nil {
		return nil, fmt.Errorf("DIT not found: %s", did)
	}

	json.Unmarshal(identityJSON, &dit.Identity)
	json.Unmarshal(behaviorJSON, &dit.Behavior)
	json.Unmarshal(metadataJSON, &dit.Metadata)

	data, _ := json.Marshal(&dit)
	s.redis.Set(ctx, cacheKey, data, s.ttl)

	return &dit, nil
}

func (s *DITStore) Create(ctx context.Context, dit *models.DigitalIdentityTwin) error {
	now := time.Now()
	dit.Metadata.Created = now
	dit.Metadata.Updated = now
	dit.Metadata.Version = 1

	identityJSON, _ := json.Marshal(dit.Identity)
	behaviorJSON, _ := json.Marshal(dit.Behavior)
	metadataJSON, _ := json.Marshal(dit.Metadata)

	_, err := s.db.Exec(ctx, `
		INSERT INTO digital_identity_twins (did, type, identity, behavior, metadata)
		VALUES ($1, $2, $3, $4, $5)
	`, dit.DID, dit.Type, identityJSON, behaviorJSON, metadataJSON)

	if err != nil {
		return fmt.Errorf("failed to create DIT: %w", err)
	}

	cacheKey := fmt.Sprintf("dit:%s", dit.DID)
	data, _ := json.Marshal(dit)
	s.redis.Set(ctx, cacheKey, data, s.ttl)

	s.recordEvent(ctx, dit.DID, "created", map[string]interface{}{"dit": dit})

	return nil
}

func (s *DITStore) Update(ctx context.Context, dit *models.DigitalIdentityTwin) error {
	dit.Metadata.Updated = time.Now()
	dit.Metadata.Version++

	identityJSON, _ := json.Marshal(dit.Identity)
	behaviorJSON, _ := json.Marshal(dit.Behavior)
	metadataJSON, _ := json.Marshal(dit.Metadata)

	result, err := s.db.Exec(ctx, `
		UPDATE digital_identity_twins 
		SET type = $2, identity = $3, behavior = $4, metadata = $5, 
		    updated_at = NOW(), version = version + 1
		WHERE did = $1 AND version = $6
	`, dit.DID, dit.Type, identityJSON, behaviorJSON, metadataJSON, dit.Metadata.Version-1)

	if err != nil {
		return fmt.Errorf("failed to update DIT: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("optimistic locking conflict for DIT: %s", dit.DID)
	}

	cacheKey := fmt.Sprintf("dit:%s", dit.DID)
	data, _ := json.Marshal(dit)
	s.redis.Set(ctx, cacheKey, data, s.ttl)

	s.recordEvent(ctx, dit.DID, "updated", map[string]interface{}{"version": dit.Metadata.Version})

	return nil
}

func (s *DITStore) Delete(ctx context.Context, did string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM digital_identity_twins WHERE did = $1`, did)
	if err != nil {
		return fmt.Errorf("failed to delete DIT: %w", err)
	}

	s.redis.Del(ctx, fmt.Sprintf("dit:%s", did))

	return nil
}

func (s *DITStore) AddAction(ctx context.Context, did string, action *models.Action) error {
	dit, err := s.Get(ctx, did)
	if err != nil {
		return err
	}

	dit.Behavior.RecentActions = append([]models.Action{*action}, dit.Behavior.RecentActions...)
	if len(dit.Behavior.RecentActions) > 100 {
		dit.Behavior.RecentActions = dit.Behavior.RecentActions[:100]
	}

	return s.Update(ctx, dit)
}

func (s *DITStore) List(ctx context.Context, filter *models.DITFilter) ([]*models.DigitalIdentityTwin, error) {
	query := `SELECT did, type, identity, behavior, metadata FROM digital_identity_twins WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filter.Type != "" {
		query += fmt.Sprintf(" AND type = $%d", argIdx)
		args = append(args, filter.Type)
		argIdx++
	}

	query += " ORDER BY updated_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list DITs: %w", err)
	}
	defer rows.Close()

	var dits []*models.DigitalIdentityTwin
	for rows.Next() {
		var dit models.DigitalIdentityTwin
		var identityJSON, behaviorJSON, metadataJSON []byte

		if err := rows.Scan(&dit.DID, &dit.Type, &identityJSON, &behaviorJSON, &metadataJSON); err != nil {
			continue
		}

		json.Unmarshal(identityJSON, &dit.Identity)
		json.Unmarshal(behaviorJSON, &dit.Behavior)
		json.Unmarshal(metadataJSON, &dit.Metadata)

		dits = append(dits, &dit)
	}

	return dits, nil
}

func (s *DITStore) recordEvent(ctx context.Context, did, eventType string, data map[string]interface{}) {
	eventData, _ := json.Marshal(data)
	_, err := s.db.Exec(ctx, `
		INSERT INTO dit_events (id, did, event_type, event_data)
		VALUES ($1, $2, $3, $4)
	`, uuid.New().String(), did, eventType, eventData)

	if err != nil {
		log.Warn().Err(err).Str("did", did).Str("eventType", eventType).Msg("Failed to record event")
	}
}

func (s *DITStore) StoreAttestation(ctx context.Context, att *models.StoredAttestation) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO attestations (id, did, attestation, issued_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, att.ID, att.DID, att.Attestation, att.IssuedAt, att.ExpiresAt)

	if err != nil {
		return fmt.Errorf("failed to store attestation: %w", err)
	}

	cacheKey := fmt.Sprintf("attestation:%s", att.ID)
	data, _ := json.Marshal(att)
	ttl := time.Until(att.ExpiresAt)
	if ttl > 0 {
		s.redis.Set(ctx, cacheKey, data, ttl)
	}

	return nil
}

func (s *DITStore) GetAttestation(ctx context.Context, id string) (*models.StoredAttestation, error) {
	cacheKey := fmt.Sprintf("attestation:%s", id)
	cached, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var att models.StoredAttestation
		if err := json.Unmarshal([]byte(cached), &att); err == nil {
			return &att, nil
		}
	}

	var att models.StoredAttestation
	err = s.db.QueryRow(ctx, `
		SELECT id, did, attestation, issued_at, expires_at, revoked, revoked_at, revocation_reason
		FROM attestations WHERE id = $1
	`, id).Scan(
		&att.ID, &att.DID, &att.Attestation, &att.IssuedAt, &att.ExpiresAt,
		&att.Revoked, &att.RevokedAt, &att.RevocationReason,
	)

	if err != nil {
		return nil, fmt.Errorf("attestation not found: %s", id)
	}

	return &att, nil
}

func (s *DITStore) RevokeAttestation(ctx context.Context, id, reason string) error {
	now := time.Now()
	_, err := s.db.Exec(ctx, `
		UPDATE attestations SET revoked = TRUE, revoked_at = $2, revocation_reason = $3
		WHERE id = $1
	`, id, now, reason)

	if err != nil {
		return fmt.Errorf("failed to revoke attestation: %w", err)
	}

	s.redis.Del(ctx, fmt.Sprintf("attestation:%s", id))

	return nil
}

func (s *DITStore) Close() {
	if s.redis != nil {
		s.redis.Close()
	}
	if s.db != nil {
		s.db.Close()
	}
}
