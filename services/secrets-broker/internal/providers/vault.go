package providers

import (
	"context"
	"fmt"

	"github.com/hashicorp/vault-client-go"
	"github.com/hashicorp/vault-client-go/schema"
	cfg "github.com/intent-gate/services/secrets-broker/internal/config"
	"github.com/intent-gate/services/secrets-broker/internal/metrics"
	"github.com/rs/zerolog/log"
)

type VaultProvider struct {
	client *vault.Client
}

func NewVaultProvider(appCfg *cfg.Config) (*VaultProvider, error) {
	client, err := vault.New(
		vault.WithAddress(appCfg.VaultAddr),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create Vault client: %w", err)
	}

	if appCfg.VaultToken != "" {
		if err := client.SetToken(appCfg.VaultToken); err != nil {
			return nil, fmt.Errorf("failed to set Vault token: %w", err)
		}
	}

	return &VaultProvider{
		client: client,
	}, nil
}

func (p *VaultProvider) GetSecret(ctx context.Context, path string) (*SecretValue, error) {
	metrics.SecretsRequests.WithLabelValues("vault", "get").Inc()

	resp, err := p.client.Secrets.KvV2Read(ctx, path, vault.WithMountPath("secret"))
	if err != nil {
		metrics.SecretsErrors.WithLabelValues("vault", "get").Inc()
		return nil, fmt.Errorf("failed to read secret from Vault: %w", err)
	}

	data := resp.Data.Data
	secretString := ""
	if value, ok := data["value"].(string); ok {
		secretString = value
	}

	log.Debug().
		Str("path", path).
		Msg("Secret retrieved from Vault")

	return &SecretValue{
		SecretID:     path,
		SecretString: secretString,
	}, nil
}

func (p *VaultProvider) PutSecret(ctx context.Context, path string, secretValue string) error {
	metrics.SecretsRequests.WithLabelValues("vault", "put").Inc()

	_, err := p.client.Secrets.KvV2Write(ctx, path, schema.KvV2WriteRequest{
		Data: map[string]interface{}{
			"value": secretValue,
		},
	}, vault.WithMountPath("secret"))

	if err != nil {
		metrics.SecretsErrors.WithLabelValues("vault", "put").Inc()
		return fmt.Errorf("failed to write secret to Vault: %w", err)
	}

	log.Info().
		Str("path", path).
		Msg("Secret updated in Vault")

	return nil
}
