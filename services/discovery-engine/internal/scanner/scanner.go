package scanner

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
	stsauth "github.com/infraview/cloud-platform/services/discovery-engine/internal/sts"
)

// Engine orchestrates multi-region AWS discovery using temporary STS credentials.
type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

// DiscoverAccount assumes the cross-account read role and scans all requested regions.
func (e *Engine) DiscoverAccount(ctx context.Context, accountID, roleARN, externalID string, regions []string) (*cloudschema.DiscoveryResult, error) {
	if len(regions) == 0 {
		regions = []string{"us-east-1"}
	}

	result := &cloudschema.DiscoveryResult{
		AccountID: accountID,
		Regions:   regions,
		SyncedAt:  time.Now().UTC(),
	}

	var mu sync.Mutex
	var wg sync.WaitGroup

	// Scan global services (S3, IAM) once using the first region.
	wg.Add(1)
	go func() {
		defer wg.Done()
		cfg, err := stsauth.AssumeRoleConfig(ctx, roleARN, externalID, regions[0])
		if err != nil {
			mu.Lock()
			result.Warnings = append(result.Warnings, fmt.Sprintf("global assume role: %v", err))
			mu.Unlock()
			return
		}
		res, edges, warns := scanGlobalServices(ctx, cfg, regions[0])
		mu.Lock()
		result.Resources = append(result.Resources, res...)
		result.Edges = append(result.Edges, edges...)
		result.Warnings = append(result.Warnings, warns...)
		mu.Unlock()
	}()

	// Scan regional services concurrently across enabled regions.
	for _, region := range regions {
		reg := region
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg, err := stsauth.AssumeRoleConfig(ctx, roleARN, externalID, reg)
			if err != nil {
				mu.Lock()
				result.Warnings = append(result.Warnings, fmt.Sprintf("region %s assume role: %v", reg, err))
				mu.Unlock()
				return
			}
			res, edges, warns := scanRegion(ctx, cfg, reg)
			mu.Lock()
			result.Resources = append(result.Resources, res...)
			result.Edges = append(result.Edges, edges...)
			result.Warnings = append(result.Warnings, warns...)
			mu.Unlock()
		}()
	}

	wg.Wait()
	return result, nil
}

func scanRegion(ctx context.Context, cfg aws.Config, region string) ([]cloudschema.DiscoveredResource, []cloudschema.DiscoveredEdge, []string) {
	var resources []cloudschema.DiscoveredResource
	var edges []cloudschema.DiscoveredEdge
	var warnings []string

	ec2Res, ec2Edges, ec2Warns := scanEC2AndVPC(ctx, cfg, region)
	resources = append(resources, ec2Res...)
	edges = append(edges, ec2Edges...)
	warnings = append(warnings, ec2Warns...)

	rdsRes, rdsEdges, rdsWarns := scanRDS(ctx, cfg, region)
	resources = append(resources, rdsRes...)
	edges = append(edges, rdsEdges...)
	warnings = append(warnings, rdsWarns...)

	elbRes, elbEdges, elbWarns := scanELBv2(ctx, cfg, region)
	resources = append(resources, elbRes...)
	edges = append(edges, elbEdges...)
	warnings = append(warnings, elbWarns...)

	lamRes, lamEdges, lamWarns := scanLambda(ctx, cfg, region)
	resources = append(resources, lamRes...)
	edges = append(edges, lamEdges...)
	warnings = append(warnings, lamWarns...)

	return resources, edges, warnings
}
