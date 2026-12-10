package stsauth

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Identity represents the verified caller identity after STS AssumeRole.
type Identity struct {
	AccountID string `json:"account_id"`
	ARN       string `json:"arn"`
	UserID    string `json:"user_id"`
}

// AssumeRoleConfig returns an aws.Config using temporary STS credentials for roleARN + externalID.
// No permanent IAM credentials are stored or cached on disk.
func AssumeRoleConfig(ctx context.Context, roleARN, externalID, region string) (aws.Config, error) {
	if roleARN == "" {
		return aws.Config{}, fmt.Errorf("roleARN is required")
	}
	if externalID == "" {
		return aws.Config{}, fmt.Errorf("externalID is required")
	}
	if region == "" {
		region = "us-east-1"
	}

	baseCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return aws.Config{}, fmt.Errorf("load base aws config: %w", err)
	}

	stsClient := sts.NewFromConfig(baseCfg)
	provider := stscreds.NewAssumeRoleProvider(stsClient, roleARN, func(o *stscreds.AssumeRoleOptions) {
		o.ExternalID = aws.String(externalID)
		o.RoleSessionName = fmt.Sprintf("infraview-discovery-%d", time.Now().Unix())
		o.Duration = 1 * time.Hour
	})

	assumedCfg := baseCfg.Copy()
	assumedCfg.Credentials = aws.NewCredentialsCache(provider)
	return assumedCfg, nil
}

// ValidateRole assumes the target role and calls sts:GetCallerIdentity to verify connectivity.
func ValidateRole(ctx context.Context, roleARN, externalID, region string) (*Identity, error) {
	cfg, err := AssumeRoleConfig(ctx, roleARN, externalID, region)
	if err != nil {
		return nil, err
	}

	out, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, fmt.Errorf("sts GetCallerIdentity failed: %w", err)
	}

	return &Identity{
		AccountID: aws.ToString(out.Account),
		ARN:       aws.ToString(out.Arn),
		UserID:    aws.ToString(out.UserId),
	}, nil
}

// AssumeRoleEnv calls sts:AssumeRole and returns temporary AWS_* environment variables
// for subprocesses such as OpenTofu.
func AssumeRoleEnv(ctx context.Context, roleARN, externalID, region string) ([]string, error) {
	if roleARN == "" {
		return nil, fmt.Errorf("roleARN is required")
	}
	if externalID == "" {
		return nil, fmt.Errorf("externalID is required")
	}
	if region == "" {
		region = "us-east-1"
	}

	baseCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("load base aws config: %w", err)
	}

	stsClient := sts.NewFromConfig(baseCfg)
	out, err := stsClient.AssumeRole(ctx, &sts.AssumeRoleInput{
		RoleArn:         aws.String(roleARN),
		RoleSessionName: aws.String(fmt.Sprintf("infraview-tofu-%d", time.Now().Unix())),
		ExternalId:      aws.String(externalID),
		DurationSeconds: aws.Int32(3600),
	})
	if err != nil {
		return nil, fmt.Errorf("sts AssumeRole failed: %w", err)
	}

	return []string{
		"AWS_ACCESS_KEY_ID=" + aws.ToString(out.Credentials.AccessKeyId),
		"AWS_SECRET_ACCESS_KEY=" + aws.ToString(out.Credentials.SecretAccessKey),
		"AWS_SESSION_TOKEN=" + aws.ToString(out.Credentials.SessionToken),
		"AWS_REGION=" + region,
		"AWS_DEFAULT_REGION=" + region,
	}, nil
}
