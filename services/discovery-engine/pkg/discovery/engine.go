package discovery

import (
	"context"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
	"github.com/infraview/cloud-platform/services/discovery-engine/internal/scanner"
	stsauth "github.com/infraview/cloud-platform/services/discovery-engine/internal/sts"
)

// Identity aliases the verified STS caller identity.
type Identity = stsauth.Identity

type MetricPoint = scanner.MetricPoint
type MetricSeries = scanner.MetricSeries
type ResourceMetrics = scanner.ResourceMetrics
type ServiceCost = scanner.ServiceCost
type DailyCost = scanner.DailyCost
type CostSummary = scanner.CostSummary
type CloudTrailEvent = scanner.CloudTrailEvent

// Service exposes AWS account validation and multi-region resource discovery.
type Service struct {
	engine *scanner.Engine
}

func NewService() *Service {
	return &Service{engine: scanner.NewEngine()}
}

func (s *Service) ValidateRole(ctx context.Context, roleARN, externalID, region string) (*Identity, error) {
	return stsauth.ValidateRole(ctx, roleARN, externalID, region)
}

func (s *Service) DiscoverAccount(ctx context.Context, accountID, roleARN, externalID string, regions []string) (*cloudschema.DiscoveryResult, error) {
	return s.engine.DiscoverAccount(ctx, accountID, roleARN, externalID, regions)
}

func (s *Service) AssumeRoleEnv(ctx context.Context, roleARN, externalID, region string) ([]string, error) {
	return stsauth.AssumeRoleEnv(ctx, roleARN, externalID, region)
}

func (s *Service) GetResourceMetrics(ctx context.Context, roleARN, externalID, region, resourceType, nativeID string) (*ResourceMetrics, error) {
	return s.engine.GetResourceMetrics(ctx, roleARN, externalID, region, resourceType, nativeID)
}

func (s *Service) GetAccountCost(ctx context.Context, roleARN, externalID string, days int) (*CostSummary, error) {
	return s.engine.GetAccountCost(ctx, roleARN, externalID, days)
}

func (s *Service) LookupResourceHistory(ctx context.Context, roleARN, externalID, region, nativeID string, limit int) ([]CloudTrailEvent, error) {
	return s.engine.LookupResourceHistory(ctx, roleARN, externalID, region, nativeID, limit)
}
