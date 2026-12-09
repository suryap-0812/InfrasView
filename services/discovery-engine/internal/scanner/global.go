package scanner

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
)

func scanGlobalServices(ctx context.Context, cfg aws.Config, primaryRegion string) ([]cloudschema.DiscoveredResource, []cloudschema.DiscoveredEdge, []string) {
	var resources []cloudschema.DiscoveredResource
	var edges []cloudschema.DiscoveredEdge
	var warnings []string

	// 1. S3 Buckets (global namespace, each bucket has a location)
	s3Client := s3.NewFromConfig(cfg)
	if out, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{}); err != nil {
		warnings = append(warnings, fmt.Sprintf("s3:ListBuckets: %v", err))
	} else {
		for _, b := range out.Buckets {
			name := aws.ToString(b.Name)
			bucketRegion := primaryRegion
			if loc, err := s3Client.GetBucketLocation(ctx, &s3.GetBucketLocationInput{Bucket: b.Name}); err == nil && loc.LocationConstraint != "" {
				bucketRegion = string(loc.LocationConstraint)
			}
			attrs := map[string]any{
				"bucket": name,
				"region": bucketRegion,
			}
			tags := map[string]string{}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       bucketRegion,
				Service:      "s3",
				ResourceType: "aws_s3_bucket",
				NativeID:     name,
				ARN:          "arn:aws:s3:::" + name,
				Name:         name,
				Status:       "active",
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
		}
	}

	// 2. IAM Roles (stored with region = "global", NativeID = ARN for unambiguous edge matching)
	iamClient := iam.NewFromConfig(cfg)
	paginator := iam.NewListRolesPaginator(iamClient, &iam.ListRolesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("iam:ListRoles: %v", err))
			break
		}
		for _, r := range page.Roles {
			arn := aws.ToString(r.Arn)
			roleName := aws.ToString(r.RoleName)
			attrs := map[string]any{
				"role_name":            roleName,
				"path":                 aws.ToString(r.Path),
				"max_session_duration": aws.ToInt32(r.MaxSessionDuration),
			}
			tags := map[string]string{}
			for _, t := range r.Tags {
				tags[aws.ToString(t.Key)] = aws.ToString(t.Value)
			}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       "global",
				Service:      "iam",
				ResourceType: "aws_iam_role",
				NativeID:     arn,
				ARN:          arn,
				Name:         roleName,
				Status:       "active",
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
		}
	}

	return resources, edges, warnings
}
