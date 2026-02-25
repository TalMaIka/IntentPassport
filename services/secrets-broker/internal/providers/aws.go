package providers

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	cfg "github.com/intent-gate/services/secrets-broker/internal/config"
	"github.com/intent-gate/services/secrets-broker/internal/metrics"
	"github.com/rs/zerolog/log"
)

type AWSSecretsProvider struct {
	client    *secretsmanager.Client
	stsClient *sts.Client
	region    string
}

type SecretValue struct {
	SecretID     string
	SecretString string
	SecretBinary []byte
	VersionID    string
	ARN          string
}

func NewAWSSecretsProvider(ctx context.Context, appCfg *cfg.Config) (*AWSSecretsProvider, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(appCfg.AWSRegion))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &AWSSecretsProvider{
		client:    secretsmanager.NewFromConfig(awsCfg),
		stsClient: sts.NewFromConfig(awsCfg),
		region:    appCfg.AWSRegion,
	}, nil
}

func (p *AWSSecretsProvider) GetSecret(ctx context.Context, secretID string) (*SecretValue, error) {
	metrics.SecretsRequests.WithLabelValues("aws", "get").Inc()

	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	}

	result, err := p.client.GetSecretValue(ctx, input)
	if err != nil {
		metrics.SecretsErrors.WithLabelValues("aws", "get").Inc()
		return nil, fmt.Errorf("failed to get secret %s: %w", secretID, err)
	}

	log.Debug().
		Str("secretId", secretID).
		Str("versionId", *result.VersionId).
		Msg("Secret retrieved from AWS Secrets Manager")

	return &SecretValue{
		SecretID:     secretID,
		SecretString: aws.ToString(result.SecretString),
		SecretBinary: result.SecretBinary,
		VersionID:    aws.ToString(result.VersionId),
		ARN:          aws.ToString(result.ARN),
	}, nil
}

func (p *AWSSecretsProvider) PutSecret(ctx context.Context, secretID string, secretValue string) error {
	metrics.SecretsRequests.WithLabelValues("aws", "put").Inc()

	input := &secretsmanager.PutSecretValueInput{
		SecretId:     aws.String(secretID),
		SecretString: aws.String(secretValue),
	}

	_, err := p.client.PutSecretValue(ctx, input)
	if err != nil {
		metrics.SecretsErrors.WithLabelValues("aws", "put").Inc()
		return fmt.Errorf("failed to put secret %s: %w", secretID, err)
	}

	log.Info().
		Str("secretId", secretID).
		Msg("Secret updated in AWS Secrets Manager")

	return nil
}

func (p *AWSSecretsProvider) GetCallerIdentity(ctx context.Context) (string, error) {
	result, err := p.stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", fmt.Errorf("failed to get caller identity: %w", err)
	}
	return aws.ToString(result.Arn), nil
}
