package scanner

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
)

func scanRDS(ctx context.Context, cfg aws.Config, region string) ([]cloudschema.DiscoveredResource, []cloudschema.DiscoveredEdge, []string) {
	client := rds.NewFromConfig(cfg)
	var resources []cloudschema.DiscoveredResource
	var edges []cloudschema.DiscoveredEdge
	var warnings []string

	paginator := rds.NewDescribeDBInstancesPaginator(client, &rds.DescribeDBInstancesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s rds:DescribeDBInstances: %v", region, err))
			break
		}
		for _, db := range page.DBInstances {
			id := aws.ToString(db.DBInstanceIdentifier)
			tags := make(map[string]string, len(db.TagList))
			for _, t := range db.TagList {
				tags[aws.ToString(t.Key)] = aws.ToString(t.Value)
			}
			attrs := map[string]any{
				"engine":             aws.ToString(db.Engine),
				"engine_version":     aws.ToString(db.EngineVersion),
				"instance_class":     aws.ToString(db.DBInstanceClass),
				"allocated_storage":  aws.ToInt32(db.AllocatedStorage),
				"multi_az":           aws.ToBool(db.MultiAZ),
				"publicly_accessible": aws.ToBool(db.PubliclyAccessible),
				"storage_encrypted":  aws.ToBool(db.StorageEncrypted),
			}
			if db.Endpoint != nil {
				attrs["endpoint"] = aws.ToString(db.Endpoint.Address)
				attrs["port"] = aws.ToInt32(db.Endpoint.Port)
			}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       region,
				Service:      "rds",
				ResourceType: "aws_db_instance",
				NativeID:     id,
				ARN:          aws.ToString(db.DBInstanceArn),
				Name:         id,
				Status:       aws.ToString(db.DBInstanceStatus),
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})

			for _, sg := range db.VpcSecurityGroups {
				if sgID := aws.ToString(sg.VpcSecurityGroupId); sgID != "" {
					edges = append(edges, cloudschema.DiscoveredEdge{
						SourceRegion:       region,
						SourceResourceType: "aws_db_instance",
						SourceNativeID:     id,
						TargetRegion:       region,
						TargetResourceType: "aws_security_group",
						TargetNativeID:     sgID,
						EdgeType:           cloudschema.EdgeSecuredBy,
					})
				}
			}
			if db.DBSubnetGroup != nil {
				for _, sub := range db.DBSubnetGroup.Subnets {
					if subID := aws.ToString(sub.SubnetIdentifier); subID != "" {
						edges = append(edges, cloudschema.DiscoveredEdge{
							SourceRegion:       region,
							SourceResourceType: "aws_subnet",
							SourceNativeID:     subID,
							TargetRegion:       region,
							TargetResourceType: "aws_db_instance",
							TargetNativeID:     id,
							EdgeType:           cloudschema.EdgeContains,
						})
					}
				}
			}
		}
	}

	return resources, edges, warnings
}

func scanELBv2(ctx context.Context, cfg aws.Config, region string) ([]cloudschema.DiscoveredResource, []cloudschema.DiscoveredEdge, []string) {
	client := elasticloadbalancingv2.NewFromConfig(cfg)
	var resources []cloudschema.DiscoveredResource
	var edges []cloudschema.DiscoveredEdge
	var warnings []string

	paginator := elasticloadbalancingv2.NewDescribeLoadBalancersPaginator(client, &elasticloadbalancingv2.DescribeLoadBalancersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s elbv2:DescribeLoadBalancers: %v", region, err))
			break
		}
		for _, lb := range page.LoadBalancers {
			arn := aws.ToString(lb.LoadBalancerArn)
			name := aws.ToString(lb.LoadBalancerName)
			status := "unknown"
			if lb.State != nil {
				status = string(lb.State.Code)
			}
			attrs := map[string]any{
				"dns_name": aws.ToString(lb.DNSName),
				"scheme":   string(lb.Scheme),
				"type":     string(lb.Type),
				"vpc_id":   aws.ToString(lb.VpcId),
			}
			tags := map[string]string{}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       region,
				Service:      "elb",
				ResourceType: "aws_lb",
				NativeID:     arn,
				ARN:          arn,
				Name:         name,
				Status:       status,
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
			for _, sgID := range lb.SecurityGroups {
				edges = append(edges, cloudschema.DiscoveredEdge{
					SourceRegion:       region,
					SourceResourceType: "aws_lb",
					SourceNativeID:     arn,
					TargetRegion:       region,
					TargetResourceType: "aws_security_group",
					TargetNativeID:     sgID,
					EdgeType:           cloudschema.EdgeSecuredBy,
				})
			}
			for _, az := range lb.AvailabilityZones {
				if subID := aws.ToString(az.SubnetId); subID != "" {
					edges = append(edges, cloudschema.DiscoveredEdge{
						SourceRegion:       region,
						SourceResourceType: "aws_subnet",
						SourceNativeID:     subID,
						TargetRegion:       region,
						TargetResourceType: "aws_lb",
						TargetNativeID:     arn,
						EdgeType:           cloudschema.EdgeContains,
					})
				}
			}
		}
	}

	return resources, edges, warnings
}

func scanLambda(ctx context.Context, cfg aws.Config, region string) ([]cloudschema.DiscoveredResource, []cloudschema.DiscoveredEdge, []string) {
	client := lambda.NewFromConfig(cfg)
	var resources []cloudschema.DiscoveredResource
	var edges []cloudschema.DiscoveredEdge
	var warnings []string

	paginator := lambda.NewListFunctionsPaginator(client, &lambda.ListFunctionsInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s lambda:ListFunctions: %v", region, err))
			break
		}
		for _, fn := range page.Functions {
			name := aws.ToString(fn.FunctionName)
			arn := aws.ToString(fn.FunctionArn)
			attrs := map[string]any{
				"runtime":     string(fn.Runtime),
				"memory_size": aws.ToInt32(fn.MemorySize),
				"timeout":     aws.ToInt32(fn.Timeout),
				"handler":     aws.ToString(fn.Handler),
				"role":        aws.ToString(fn.Role),
			}
			tags := map[string]string{}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       region,
				Service:      "lambda",
				ResourceType: "aws_lambda_function",
				NativeID:     name,
				ARN:          arn,
				Name:         name,
				Status:       string(fn.State),
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
			if roleARN := aws.ToString(fn.Role); roleARN != "" {
				edges = append(edges, cloudschema.DiscoveredEdge{
					SourceRegion:       region,
					SourceResourceType: "aws_lambda_function",
					SourceNativeID:     name,
					TargetRegion:       "global",
					TargetResourceType: "aws_iam_role",
					TargetNativeID:     roleARN,
					EdgeType:           cloudschema.EdgeAssumesRole,
				})
			}
			if fn.VpcConfig != nil {
				for _, sgID := range fn.VpcConfig.SecurityGroupIds {
					edges = append(edges, cloudschema.DiscoveredEdge{
						SourceRegion:       region,
						SourceResourceType: "aws_lambda_function",
						SourceNativeID:     name,
						TargetRegion:       region,
						TargetResourceType: "aws_security_group",
						TargetNativeID:     sgID,
						EdgeType:           cloudschema.EdgeSecuredBy,
					})
				}
				for _, subID := range fn.VpcConfig.SubnetIds {
					edges = append(edges, cloudschema.DiscoveredEdge{
						SourceRegion:       region,
						SourceResourceType: "aws_subnet",
						SourceNativeID:     subID,
						TargetRegion:       region,
						TargetResourceType: "aws_lambda_function",
						TargetNativeID:     name,
						EdgeType:           cloudschema.EdgeContains,
					})
				}
			}
		}
	}

	return resources, edges, warnings
}
