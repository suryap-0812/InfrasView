package discovery

import (
	"context"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
	"github.com/infraview/cloud-platform/services/discovery-engine/internal/scanner"
	stsauth "github.com/infraview/cloud-platform/services/discovery-engine/internal/sts"
)

// Identity aliases the verified STS caller identity.
type Identity = stsauth.Identity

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
