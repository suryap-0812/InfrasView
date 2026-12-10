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
