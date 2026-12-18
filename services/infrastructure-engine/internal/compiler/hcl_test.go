package compiler

import (
	"strings"
	"testing"

	cloudschema "github.com/infraview/cloud-platform/packages/cloud-schema"
)

func TestCompileHCLWiresEdges(t *testing.T) {
	spec := &cloudschema.InfraSpec{
		SpecVersion: "1.0",
		Name:        "web-stack",
		AccountID:   "123456789012",
		Region:      "us-east-1",
		Nodes: []cloudschema.SpecNode{
			{ID: "vpc_main", Type: "aws_vpc", Label: "Main VPC", Config: map[string]any{"cidr_block": "10.0.0.0/16"}},
			{ID: "sub_pub", Type: "aws_subnet", Label: "Public Subnet", Config: map[string]any{"cidr_block": "10.0.1.0/24"}},
			{ID: "sg_web", Type: "aws_security_group", Label: "Web SG", Config: map[string]any{"ingress_port": 443, "ingress_cidr": "0.0.0.0/0"}},
			{ID: "ec2_app", Type: "aws_instance", Label: "App Server", Config: map[string]any{"instance_type": "t3.small"}},
		},
		Edges: []cloudschema.SpecEdge{
			{From: "sub_pub", To: "vpc_main", Type: "DEPLOYED_IN"},
			{From: "sg_web", To: "vpc_main", Type: "DEPLOYED_IN"},
			{From: "ec2_app", To: "sub_pub", Type: "DEPLOYED_IN"},
			{From: "ec2_app", To: "sg_web", Type: "SECURED_BY"},
		},
	}

	hcl, err := CompileHCL(spec)
	if err != nil {
		t.Fatalf("CompileHCL failed: %v", err)
	}

	checks := []string{
		`resource "aws_vpc" "vpc_main"`,
		`vpc_id = aws_vpc.vpc_main.id`,
		`subnet_id     = aws_subnet.sub_pub.id`,
		`vpc_security_group_ids = [aws_security_group.sg_web.id]`,
	}
	for _, want := range checks {
		if !strings.Contains(hcl, want) {
			t.Fatalf("expected HCL to contain %q\nGot:\n%s", want, hcl)
		}
	}
}

func TestCompileHCLNewResourceTypes(t *testing.T) {
	spec := &cloudschema.InfraSpec{
		SpecVersion: "1.0",
		Name:        "serverless-edge",
		AccountID:   "123456789012",
		Region:      "us-west-2",
		Nodes: []cloudschema.SpecNode{
			{ID: "vpc_main", Type: "aws_vpc", Label: "Main VPC", Config: map[string]any{"cidr_block": "10.0.0.0/16"}},
			{ID: "igw_main", Type: "aws_internet_gateway", Label: "Main IGW", Config: map[string]any{}},
			{ID: "sub_a", Type: "aws_subnet", Label: "Subnet A", Config: map[string]any{"cidr_block": "10.0.1.0/24"}},
			{ID: "sub_b", Type: "aws_subnet", Label: "Subnet B", Config: map[string]any{"cidr_block": "10.0.2.0/24"}},
			{ID: "sg_alb", Type: "aws_security_group", Label: "ALB SG", Config: map[string]any{"ingress_port": 443, "ingress_cidr": "0.0.0.0/0"}},
			{ID: "alb_edge", Type: "aws_lb", Label: "Edge ALB", Config: map[string]any{"load_balancer_type": "application", "internal": false}},
			{ID: "role_fn", Type: "aws_iam_role", Label: "Lambda Role", Config: map[string]any{"service_principal": "lambda.amazonaws.com"}},
			{ID: "fn_api", Type: "aws_lambda_function", Label: "API Lambda", Config: map[string]any{"runtime": "python3.12", "handler": "app.handler", "filename": "api.zip"}},
		},
		Edges: []cloudschema.SpecEdge{
			{From: "igw_main", To: "vpc_main", Type: "ATTACHED_TO"},
			{From: "sub_a", To: "vpc_main", Type: "DEPLOYED_IN"},
			{From: "sub_b", To: "vpc_main", Type: "DEPLOYED_IN"},
			{From: "alb_edge", To: "sub_a", Type: "DEPLOYED_IN"},
			{From: "alb_edge", To: "sub_b", Type: "DEPLOYED_IN"},
			{From: "alb_edge", To: "sg_alb", Type: "SECURED_BY"},
			{From: "fn_api", To: "role_fn", Type: "ASSUMES"},
			{From: "fn_api", To: "sub_a", Type: "DEPLOYED_IN"},
			{From: "fn_api", To: "sg_alb", Type: "SECURED_BY"},
		},
	}

	hcl, err := CompileHCL(spec)
	if err != nil {
		t.Fatalf("CompileHCL failed: %v", err)
	}

	checks := []string{
		`resource "aws_internet_gateway" "igw_main"`,
		`vpc_id = aws_vpc.vpc_main.id`,
		`resource "aws_lb" "alb_edge"`,
		`load_balancer_type = "application"`,
		`security_groups    = [aws_security_group.sg_alb.id]`,
		`subnets            = [aws_subnet.sub_a.id, aws_subnet.sub_b.id]`,
		`resource "aws_iam_role" "role_fn"`,
		`Principal = { Service = "lambda.amazonaws.com" }`,
		`resource "aws_lambda_function" "fn_api"`,
		`runtime       = "python3.12"`,
		`handler       = "app.handler"`,
		`role          = aws_iam_role.role_fn.arn`,
		`subnet_ids         = [aws_subnet.sub_a.id]`,
		`security_group_ids = [aws_security_group.sg_alb.id]`,
	}
	for _, want := range checks {
		if !strings.Contains(hcl, want) {
			t.Fatalf("expected HCL to contain %q\nGot:\n%s", want, hcl)
		}
	}
}

func TestCompileHCLS3Backend(t *testing.T) {
	baseSpec := func(bucket string) *cloudschema.InfraSpec {
		return &cloudschema.InfraSpec{
			SpecVersion:   "1.0",
			Name:          "stateful-stack",
			AccountID:     "123456789012",
			Region:        "us-east-1",
			BackendBucket: bucket,
			Nodes: []cloudschema.SpecNode{
				{ID: "vpc_main", Type: "aws_vpc", Label: "Main VPC", Config: map[string]any{}},
			},
		}
	}

	// Default: no backend block when neither BackendBucket nor S3_BUCKET_STATE is set.
	t.Setenv("S3_BUCKET_STATE", "")
	hclNoBackend, err := CompileHCL(baseSpec(""))
	if err != nil {
		t.Fatalf("CompileHCL without backend failed: %v", err)
	}
	if strings.Contains(hclNoBackend, `backend "s3"`) {
		t.Fatalf("expected no S3 backend block by default, got:\n%s", hclNoBackend)
	}

	// Env var S3_BUCKET_STATE.
	t.Setenv("S3_BUCKET_STATE", "env-tf-state-bucket")
	hclEnv, err := CompileHCL(baseSpec(""))
	if err != nil {
		t.Fatalf("CompileHCL with S3_BUCKET_STATE failed: %v", err)
	}
	for _, want := range []string{`backend "s3"`, `bucket = "env-tf-state-bucket"`, `key    = "stateful-stack/terraform.tfstate"`, `region = "us-east-1"`} {
		if !strings.Contains(hclEnv, want) {
			t.Fatalf("expected HCL to contain %q\nGot:\n%s", want, hclEnv)
		}
	}

	// Explicit spec.BackendBucket takes precedence over env var.
	hclSpec, err := CompileHCL(baseSpec("spec-tf-state-bucket"))
	if err != nil {
		t.Fatalf("CompileHCL with spec.BackendBucket failed: %v", err)
	}
	if !strings.Contains(hclSpec, `bucket = "spec-tf-state-bucket"`) {
		t.Fatalf("expected spec.BackendBucket to override env var, got:\n%s", hclSpec)
	}
}
