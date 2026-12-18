package compiler

import (
	"fmt"
	"os"
	"sort"
	"strings"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
)

// CompileHCL deterministically compiles an InfraSpec into OpenTofu/Terraform HCL.
func CompileHCL(spec *cloudschema.InfraSpec) (string, error) {
	if err := cloudschema.ValidateInfraSpec(spec); err != nil {
		return "", err
	}

	nodeByID := make(map[string]cloudschema.SpecNode, len(spec.Nodes))
	for _, n := range spec.Nodes {
		nodeByID[n.ID] = n
	}

	// Index edges by source node for dependency wiring
	vpcOf := map[string]string{}
	subnetOf := map[string]string{}
	subnetsOf := map[string][]string{}
	sgsOf := map[string][]string{}
	iamRoleOf := map[string]string{}

	for _, e := range spec.Edges {
		target, ok := nodeByID[e.To]
		if !ok {
			continue
		}
		switch target.Type {
		case "aws_vpc":
			vpcOf[e.From] = target.ID
		case "aws_subnet":
			subnetOf[e.From] = target.ID
			subnetsOf[e.From] = append(subnetsOf[e.From], target.ID)
		case "aws_security_group":
			sgsOf[e.From] = append(sgsOf[e.From], target.ID)
		case "aws_iam_role":
			iamRoleOf[e.From] = target.ID
		}
	}

	var sb strings.Builder
	sb.WriteString("terraform {\n")
	sb.WriteString("  required_version = \">= 1.6.0\"\n")
	sb.WriteString("  required_providers {\n")
	sb.WriteString("    aws = {\n")
	sb.WriteString("      source  = \"hashicorp/aws\"\n")
	sb.WriteString("      version = \"~> 5.0\"\n")
	sb.WriteString("    }\n")
	sb.WriteString("  }\n")
	if backendBucket := resolveBackendBucket(spec); backendBucket != "" {
		sb.WriteString("  backend \"s3\" {\n")
		sb.WriteString(fmt.Sprintf("    bucket = %q\n", backendBucket))
		sb.WriteString(fmt.Sprintf("    key    = %q\n", fmt.Sprintf("%s/terraform.tfstate", spec.Name)))
		sb.WriteString(fmt.Sprintf("    region = %q\n", spec.Region))
		sb.WriteString("  }\n")
	}
	sb.WriteString("}\n\n")

	sb.WriteString(fmt.Sprintf("provider \"aws\" {\n  region = %q\n}\n\n", spec.Region))

	for _, n := range spec.Nodes {
		sb.WriteString(fmt.Sprintf("resource %q %q {\n", n.Type, n.ID))

		switch n.Type {
		case "aws_vpc":
			cidr := strCfg(n.Config, "cidr_block", "10.0.0.0/16")
			dns := boolCfg(n.Config, "enable_dns_hostnames", true)
			sb.WriteString(fmt.Sprintf("  cidr_block           = %q\n", cidr))
			sb.WriteString(fmt.Sprintf("  enable_dns_hostnames = %t\n", dns))
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_subnet":
			if v, ok := vpcOf[n.ID]; ok {
				sb.WriteString(fmt.Sprintf("  vpc_id = aws_vpc.%s.id\n", v))
			} else if v := strCfg(n.Config, "vpc_id", ""); v != "" {
				sb.WriteString(fmt.Sprintf("  vpc_id = %q\n", v))
			}
			sb.WriteString(fmt.Sprintf("  cidr_block              = %q\n", strCfg(n.Config, "cidr_block", "10.0.1.0/24")))
			if az := strCfg(n.Config, "availability_zone", ""); az != "" {
				sb.WriteString(fmt.Sprintf("  availability_zone       = %q\n", az))
			}
			sb.WriteString(fmt.Sprintf("  map_public_ip_on_launch = %t\n", boolCfg(n.Config, "map_public_ip_on_launch", false)))
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_security_group":
			sb.WriteString(fmt.Sprintf("  name        = %q\n", strCfg(n.Config, "name", n.ID)))
			sb.WriteString(fmt.Sprintf("  description = %q\n", strCfg(n.Config, "description", "Managed by InfraView")))
			if v, ok := vpcOf[n.ID]; ok {
				sb.WriteString(fmt.Sprintf("  vpc_id      = aws_vpc.%s.id\n", v))
			} else if v := strCfg(n.Config, "vpc_id", ""); v != "" {
				sb.WriteString(fmt.Sprintf("  vpc_id      = %q\n", v))
			}
			port := intCfg(n.Config, "ingress_port", 443)
			cidr := strCfg(n.Config, "ingress_cidr", "10.0.0.0/16")
			sb.WriteString("  ingress {\n")
			sb.WriteString(fmt.Sprintf("    from_port   = %d\n", port))
			sb.WriteString(fmt.Sprintf("    to_port     = %d\n", port))
			sb.WriteString("    protocol    = \"tcp\"\n")
			sb.WriteString(fmt.Sprintf("    cidr_blocks = [%q]\n", cidr))
			sb.WriteString("  }\n")
			sb.WriteString("  egress {\n")
			sb.WriteString("    from_port   = 0\n    to_port     = 0\n    protocol    = \"-1\"\n    cidr_blocks = [\"0.0.0.0/0\"]\n")
			sb.WriteString("  }\n")
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_instance":
			sb.WriteString(fmt.Sprintf("  ami           = %q\n", strCfg(n.Config, "ami", "ami-0c55b159cbfafe1f0")))
			sb.WriteString(fmt.Sprintf("  instance_type = %q\n", strCfg(n.Config, "instance_type", "t3.micro")))
			if sub, ok := subnetOf[n.ID]; ok {
				sb.WriteString(fmt.Sprintf("  subnet_id     = aws_subnet.%s.id\n", sub))
			}
			if sgs := sgsOf[n.ID]; len(sgs) > 0 {
				sort.Strings(sgs)
				refs := make([]string, len(sgs))
				for i, sg := range sgs {
					refs[i] = fmt.Sprintf("aws_security_group.%s.id", sg)
				}
				sb.WriteString(fmt.Sprintf("  vpc_security_group_ids = [%s]\n", strings.Join(refs, ", ")))
			}
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_s3_bucket":
			sb.WriteString(fmt.Sprintf("  bucket = %q\n", strCfg(n.Config, "bucket", n.ID+"-infraview")))
			if acl := strCfg(n.Config, "acl", ""); acl != "" {
				sb.WriteString(fmt.Sprintf("  # Note: acl=%q evaluated by OPA policy\n", acl))
			}
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_db_instance":
			sb.WriteString(fmt.Sprintf("  identifier           = %q\n", strCfg(n.Config, "identifier", strings.ReplaceAll(n.ID, "_", "-"))))
			sb.WriteString(fmt.Sprintf("  engine               = %q\n", strCfg(n.Config, "engine", "postgres")))
			sb.WriteString(fmt.Sprintf("  engine_version       = %q\n", strCfg(n.Config, "engine_version", "16")))
			sb.WriteString(fmt.Sprintf("  instance_class       = %q\n", strCfg(n.Config, "instance_class", "db.t4g.micro")))
			sb.WriteString(fmt.Sprintf("  allocated_storage    = %d\n", intCfg(n.Config, "allocated_storage", 20)))
			sb.WriteString(fmt.Sprintf("  username             = %q\n", strCfg(n.Config, "username", "postgres")))
			sb.WriteString("  skip_final_snapshot  = true\n")
			sb.WriteString(fmt.Sprintf("  storage_encrypted    = %t\n", boolCfg(n.Config, "storage_encrypted", true)))
			if sgs := sgsOf[n.ID]; len(sgs) > 0 {
				sort.Strings(sgs)
				refs := make([]string, len(sgs))
				for i, sg := range sgs {
					refs[i] = fmt.Sprintf("aws_security_group.%s.id", sg)
				}
				sb.WriteString(fmt.Sprintf("  vpc_security_group_ids = [%s]\n", strings.Join(refs, ", ")))
			}

		case "aws_internet_gateway":
			if v, ok := vpcOf[n.ID]; ok {
				sb.WriteString(fmt.Sprintf("  vpc_id = aws_vpc.%s.id\n", v))
			} else if v := strCfg(n.Config, "vpc_id", ""); v != "" {
				sb.WriteString(fmt.Sprintf("  vpc_id = %q\n", v))
			}
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_lb":
			sb.WriteString(fmt.Sprintf("  name               = %q\n", strCfg(n.Config, "name", strings.ReplaceAll(n.ID, "_", "-"))))
			sb.WriteString(fmt.Sprintf("  internal           = %t\n", boolCfg(n.Config, "internal", false)))
			sb.WriteString(fmt.Sprintf("  load_balancer_type = %q\n", strCfg(n.Config, "load_balancer_type", "application")))
			if sgs := sgsOf[n.ID]; len(sgs) > 0 {
				sb.WriteString(fmt.Sprintf("  security_groups    = [%s]\n", formatResourceRefs("aws_security_group", sgs)))
			}
			if subs := subnetsOf[n.ID]; len(subs) > 0 {
				sb.WriteString(fmt.Sprintf("  subnets            = [%s]\n", formatResourceRefs("aws_subnet", subs)))
			}
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_iam_role":
			sb.WriteString(fmt.Sprintf("  name = %q\n", strCfg(n.Config, "name", strings.ReplaceAll(n.ID, "_", "-"))))
			if policy := strCfg(n.Config, "assume_role_policy", ""); policy != "" {
				sb.WriteString(fmt.Sprintf("  assume_role_policy = %q\n", policy))
			} else {
				principal := strCfg(n.Config, "service_principal", "lambda.amazonaws.com")
				sb.WriteString("  assume_role_policy = jsonencode({\n")
				sb.WriteString("    Version = \"2012-10-17\"\n")
				sb.WriteString("    Statement = [{\n")
				sb.WriteString("      Action    = \"sts:AssumeRole\"\n")
				sb.WriteString("      Effect    = \"Allow\"\n")
				sb.WriteString(fmt.Sprintf("      Principal = { Service = %q }\n", principal))
				sb.WriteString("    }]\n")
				sb.WriteString("  })\n")
			}
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))

		case "aws_lambda_function":
			sb.WriteString(fmt.Sprintf("  function_name = %q\n", strCfg(n.Config, "function_name", strings.ReplaceAll(n.ID, "_", "-"))))
			sb.WriteString(fmt.Sprintf("  runtime       = %q\n", strCfg(n.Config, "runtime", "nodejs20.x")))
			sb.WriteString(fmt.Sprintf("  handler       = %q\n", strCfg(n.Config, "handler", "index.handler")))
			sb.WriteString(fmt.Sprintf("  filename      = %q\n", strCfg(n.Config, "filename", "lambda.zip")))
			if roleID, ok := iamRoleOf[n.ID]; ok {
				sb.WriteString(fmt.Sprintf("  role          = aws_iam_role.%s.arn\n", roleID))
			} else if roleARN := strCfg(n.Config, "role", ""); roleARN != "" {
				sb.WriteString(fmt.Sprintf("  role          = %q\n", roleARN))
			} else {
				acct := spec.AccountID
				if acct == "" {
					acct = "123456789012"
				}
				sb.WriteString(fmt.Sprintf("  role          = %q\n", fmt.Sprintf("arn:aws:iam::%s:role/lambda-exec", acct)))
			}
			subs := subnetsOf[n.ID]
			sgs := sgsOf[n.ID]
			if len(subs) > 0 || len(sgs) > 0 {
				sb.WriteString("  vpc_config {\n")
				if len(subs) > 0 {
					sb.WriteString(fmt.Sprintf("    subnet_ids         = [%s]\n", formatResourceRefs("aws_subnet", subs)))
				}
				if len(sgs) > 0 {
					sb.WriteString(fmt.Sprintf("    security_group_ids = [%s]\n", formatResourceRefs("aws_security_group", sgs)))
				}
				sb.WriteString("  }\n")
			}
			sb.WriteString(fmt.Sprintf("  tags = {\n    Name = %q\n    ManagedBy = \"InfraView\"\n  }\n", labelOrID(n)))
		}

		sb.WriteString("}\n\n")
	}

	return sb.String(), nil
}

// SynthesizePlanInput builds a Terraform-plan-shaped JSON object for OPA evaluation
// when no native OpenTofu plan JSON is available.
func SynthesizePlanInput(spec *cloudschema.InfraSpec) map[string]any {
	changes := make([]map[string]any, 0, len(spec.Nodes))
	for _, n := range spec.Nodes {
		after := make(map[string]any, len(n.Config))
		for k, v := range n.Config {
			after[k] = v
		}
		if n.Type == "aws_security_group" {
			port := intCfg(n.Config, "ingress_port", 443)
			cidr := strCfg(n.Config, "ingress_cidr", "10.0.0.0/16")
			after["ingress"] = []map[string]any{{
				"from_port":   port,
				"to_port":     port,
				"cidr_blocks": []string{cidr},
			}}
		}
		changes = append(changes, map[string]any{
			"address": fmt.Sprintf("%s.%s", n.Type, n.ID),
			"type":    n.Type,
			"change": map[string]any{
				"actions": []string{"create"},
				"after":   after,
			},
		})
	}
	return map[string]any{"resource_changes": changes}
}

func resolveBackendBucket(spec *cloudschema.InfraSpec) string {
	if spec.BackendBucket != "" {
		return spec.BackendBucket
	}
	return os.Getenv("S3_BUCKET_STATE")
}

func formatResourceRefs(resourceType string, ids []string) string {
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)
	refs := make([]string, len(sorted))
	for i, id := range sorted {
		refs[i] = fmt.Sprintf("%s.%s.id", resourceType, id)
	}
	return strings.Join(refs, ", ")
}

func labelOrID(n cloudschema.SpecNode) string {
	if n.Label != "" {
		return n.Label
	}
	return n.ID
}

func strCfg(cfg map[string]any, key, def string) string {
	if v, ok := cfg[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return def
}

func boolCfg(cfg map[string]any, key string, def bool) bool {
	if v, ok := cfg[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func intCfg(cfg map[string]any, key string, def int) int {
	if v, ok := cfg[key]; ok {
		switch n := v.(type) {
		case int:
			return n
		case float64:
			return int(n)
		}
	}
	return def
}
