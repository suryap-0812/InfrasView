package scanner

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
)

func ec2TagsToMap(tags []ec2types.Tag) (map[string]string, string) {
	m := make(map[string]string, len(tags))
	var name string
	for _, t := range tags {
		k := aws.ToString(t.Key)
		v := aws.ToString(t.Value)
		m[k] = v
		if k == "Name" {
			name = v
		}
	}
	return m, name
}

func scanEC2AndVPC(ctx context.Context, cfg aws.Config, region string) ([]cloudschema.DiscoveredResource, []cloudschema.DiscoveredEdge, []string) {
	client := ec2.NewFromConfig(cfg)
	var resources []cloudschema.DiscoveredResource
	var edges []cloudschema.DiscoveredEdge
	var warnings []string

	// 1. VPCs
	if vpcsOut, err := client.DescribeVpcs(ctx, &ec2.DescribeVpcsInput{}); err != nil {
		warnings = append(warnings, fmt.Sprintf("%s ec2:DescribeVpcs: %v", region, err))
	} else {
		for _, v := range vpcsOut.Vpcs {
			id := aws.ToString(v.VpcId)
			tags, name := ec2TagsToMap(v.Tags)
			if name == "" {
				name = id
			}
			attrs := map[string]any{
				"cidr_block": aws.ToString(v.CidrBlock),
				"is_default": aws.ToBool(v.IsDefault),
				"state":      string(v.State),
			}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       region,
				Service:      "vpc",
				ResourceType: "aws_vpc",
				NativeID:     id,
				Name:         name,
				Status:       string(v.State),
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
		}
	}

	// 2. Subnets
	if subOut, err := client.DescribeSubnets(ctx, &ec2.DescribeSubnetsInput{}); err != nil {
		warnings = append(warnings, fmt.Sprintf("%s ec2:DescribeSubnets: %v", region, err))
	} else {
		for _, s := range subOut.Subnets {
			id := aws.ToString(s.SubnetId)
			vpcID := aws.ToString(s.VpcId)
			tags, name := ec2TagsToMap(s.Tags)
			if name == "" {
				name = id
			}
			attrs := map[string]any{
				"vpc_id":                  vpcID,
				"cidr_block":              aws.ToString(s.CidrBlock),
				"availability_zone":       aws.ToString(s.AvailabilityZone),
				"map_public_ip_on_launch": aws.ToBool(s.MapPublicIpOnLaunch),
				"available_ip_count":      aws.ToInt32(s.AvailableIpAddressCount),
			}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       region,
				Service:      "vpc",
				ResourceType: "aws_subnet",
				NativeID:     id,
				ARN:          aws.ToString(s.SubnetArn),
				Name:         name,
				Status:       string(s.State),
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
			if vpcID != "" {
				edges = append(edges, cloudschema.DiscoveredEdge{
					SourceRegion:       region,
					SourceResourceType: "aws_vpc",
					SourceNativeID:     vpcID,
					TargetRegion:       region,
					TargetResourceType: "aws_subnet",
					TargetNativeID:     id,
					EdgeType:           cloudschema.EdgeContains,
				})
			}
		}
	}

	// 3. Security Groups
	if sgOut, err := client.DescribeSecurityGroups(ctx, &ec2.DescribeSecurityGroupsInput{}); err != nil {
		warnings = append(warnings, fmt.Sprintf("%s ec2:DescribeSecurityGroups: %v", region, err))
	} else {
		for _, sg := range sgOut.SecurityGroups {
			id := aws.ToString(sg.GroupId)
			vpcID := aws.ToString(sg.VpcId)
			tags, name := ec2TagsToMap(sg.Tags)
			if name == "" {
				name = aws.ToString(sg.GroupName)
			}
			attrs := map[string]any{
				"group_name":   aws.ToString(sg.GroupName),
				"description":  aws.ToString(sg.Description),
				"vpc_id":       vpcID,
				"ingress_count": len(sg.IpPermissions),
				"egress_count":  len(sg.IpPermissionsEgress),
			}
			resources = append(resources, cloudschema.DiscoveredResource{
				Region:       region,
				Service:      "vpc",
				ResourceType: "aws_security_group",
				NativeID:     id,
				Name:         name,
				Status:       "active",
				Attributes:   attrs,
				Tags:         tags,
				ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
			})
			if vpcID != "" {
				edges = append(edges, cloudschema.DiscoveredEdge{
					SourceRegion:       region,
					SourceResourceType: "aws_vpc",
					SourceNativeID:     vpcID,
					TargetRegion:       region,
					TargetResourceType: "aws_security_group",
					TargetNativeID:     id,
					EdgeType:           cloudschema.EdgeContains,
				})
			}
		}
	}

	// 4. EC2 Instances
	paginator := ec2.NewDescribeInstancesPaginator(client, &ec2.DescribeInstancesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s ec2:DescribeInstances: %v", region, err))
			break
		}
		for _, res := range page.Reservations {
			for _, inst := range res.Instances {
				id := aws.ToString(inst.InstanceId)
				tags, name := ec2TagsToMap(inst.Tags)
				if name == "" {
					name = id
				}
				state := "unknown"
				if inst.State != nil {
					state = string(inst.State.Name)
				}
				subnetID := aws.ToString(inst.SubnetId)
				vpcID := aws.ToString(inst.VpcId)
				attrs := map[string]any{
					"instance_type":     string(inst.InstanceType),
					"vpc_id":            vpcID,
					"subnet_id":         subnetID,
					"private_ip":        aws.ToString(inst.PrivateIpAddress),
					"public_ip":         aws.ToString(inst.PublicIpAddress),
					"image_id":          aws.ToString(inst.ImageId),
					"availability_zone": func() string { if inst.Placement != nil { return aws.ToString(inst.Placement.AvailabilityZone) }; return "" }(),
				}
				resources = append(resources, cloudschema.DiscoveredResource{
					Region:       region,
					Service:      "ec2",
					ResourceType: "aws_instance",
					NativeID:     id,
					Name:         name,
					Status:       state,
					Attributes:   attrs,
					Tags:         tags,
					ConfigHash:   cloudschema.ComputeConfigHash(attrs, tags),
				})
				if subnetID != "" {
					edges = append(edges, cloudschema.DiscoveredEdge{
						SourceRegion:       region,
						SourceResourceType: "aws_subnet",
						SourceNativeID:     subnetID,
						TargetRegion:       region,
						TargetResourceType: "aws_instance",
						TargetNativeID:     id,
						EdgeType:           cloudschema.EdgeContains,
					})
				}
				for _, sg := range inst.SecurityGroups {
					if sgID := aws.ToString(sg.GroupId); sgID != "" {
						edges = append(edges, cloudschema.DiscoveredEdge{
							SourceRegion:       region,
							SourceResourceType: "aws_instance",
							SourceNativeID:     id,
							TargetRegion:       region,
							TargetResourceType: "aws_security_group",
							TargetNativeID:     sgID,
							EdgeType:           cloudschema.EdgeSecuredBy,
						})
					}
				}
			}
		}
	}

	return resources, edges, warnings
}
