package cloudschema

import (
	"fmt"
	"regexp"
)

var validNodeID = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`)

// SupportedBuilderTypes lists AWS resource types supported by the Visual Builder & HCL compiler.
var SupportedBuilderTypes = map[string]bool{
	"aws_vpc":              true,
	"aws_subnet":           true,
	"aws_security_group":   true,
	"aws_instance":         true,
	"aws_s3_bucket":        true,
	"aws_db_instance":      true,
	"aws_internet_gateway": true,
	"aws_lb":               true,
	"aws_lambda_function":  true,
	"aws_iam_role":         true,
}

// InfraSpec is the intermediate representation between the Visual Builder / AI Planner and OpenTofu.
type InfraSpec struct {
	SpecVersion   string     `json:"spec_version"`
	StackID       string     `json:"stack_id,omitempty"`
	Name          string     `json:"name"`
	AccountID     string     `json:"account_id"`
	Region        string     `json:"region"`
	BackendBucket string     `json:"backend_bucket,omitempty"`
	Nodes         []SpecNode `json:"nodes"`
	Edges         []SpecEdge `json:"edges"`
}

type SpecNode struct {
	ID     string         `json:"id"`
	Type   string         `json:"type"`
	Label  string         `json:"label"`
	Config map[string]any `json:"config"`
	UI     *NodePosition  `json:"ui,omitempty"`
}

type NodePosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type SpecEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"`
}

// ValidateInfraSpec validates structural integrity and supported resource types.
func ValidateInfraSpec(spec *InfraSpec) error {
	if spec == nil {
		return fmt.Errorf("spec is required")
	}
	if spec.Name == "" {
		return fmt.Errorf("spec.name is required")
	}
	if spec.Region == "" {
		return fmt.Errorf("spec.region is required")
	}
	if len(spec.Nodes) == 0 {
		return fmt.Errorf("spec must contain at least one node")
	}

	seen := make(map[string]bool, len(spec.Nodes))
	for _, n := range spec.Nodes {
		if !validNodeID.MatchString(n.ID) {
			return fmt.Errorf("invalid node id %q: must start with a letter and contain only letters, digits, or _", n.ID)
		}
		if seen[n.ID] {
			return fmt.Errorf("duplicate node id %q", n.ID)
		}
		seen[n.ID] = true
		if !SupportedBuilderTypes[n.Type] {
			return fmt.Errorf("unsupported resource type %q", n.Type)
		}
	}

	for _, e := range spec.Edges {
		if !seen[e.From] || !seen[e.To] {
			return fmt.Errorf("edge %s -> %s references unknown node", e.From, e.To)
		}
	}
	return nil
}
