package cloudschema

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// OwnershipState distinguishes discovered, platform-managed, external, and drifted resources.
type OwnershipState string

const (
	OwnershipDiscovered OwnershipState = "discovered"
	OwnershipManaged    OwnershipState = "managed"
	OwnershipExternal   OwnershipState = "external"
	OwnershipDrifted    OwnershipState = "drifted"
)

// EdgeType defines canonical relationship types in the infrastructure graph.
type EdgeType string

const (
	EdgeContains   EdgeType = "CONTAINS"
	EdgeAttachedTo EdgeType = "ATTACHED_TO"
	EdgeSecuredBy  EdgeType = "SECURED_BY"
	EdgeRoutesTo   EdgeType = "ROUTES_TO"
	EdgeAssumesRole EdgeType = "ASSUMES_ROLE"
	EdgeExposes    EdgeType = "EXPOSES"
	EdgeConnectsTo EdgeType = "CONNECTS_TO"
)

// DiscoveredResource is the normalized internal representation of an AWS resource.
type DiscoveredResource struct {
	Region       string            `json:"region"`
	Service      string            `json:"service"`
	ResourceType string            `json:"resource_type"`
	NativeID     string            `json:"native_id"`
	ARN          string            `json:"arn,omitempty"`
	Name         string            `json:"name"`
	Status       string            `json:"status"`
	Attributes   map[string]any    `json:"attributes"`
	Tags         map[string]string `json:"tags"`
	ConfigHash   string            `json:"config_hash"`
}

// DiscoveredEdge represents a directed relationship between two AWS resources
// identified by (ResourceType, NativeID, Region).
type DiscoveredEdge struct {
	SourceRegion       string         `json:"source_region"`
	SourceResourceType string         `json:"source_resource_type"`
	SourceNativeID     string         `json:"source_native_id"`
	TargetRegion       string         `json:"target_region"`
	TargetResourceType string         `json:"target_resource_type"`
	TargetNativeID     string         `json:"target_native_id"`
	EdgeType           EdgeType       `json:"edge_type"`
	Metadata           map[string]any `json:"metadata,omitempty"`
}

// DiscoveryResult holds all normalized resources and edges for a region/account scan.
type DiscoveryResult struct {
	AccountID  string               `json:"account_id"`
	Regions    []string             `json:"regions"`
	Resources  []DiscoveredResource `json:"resources"`
	Edges      []DiscoveredEdge     `json:"edges"`
	Warnings   []string             `json:"warnings,omitempty"`
	SyncedAt   time.Time            `json:"synced_at"`
}

// ComputeConfigHash produces a deterministic SHA-256 hash of attributes and tags.
// encoding/json sorts map keys deterministically in Go.
func ComputeConfigHash(attrs map[string]any, tags map[string]string) string {
	payload := struct {
		Attributes map[string]any    `json:"attributes"`
		Tags       map[string]string `json:"tags"`
	}{
		Attributes: attrs,
		Tags:       tags,
	}
	b, _ := json.Marshal(payload)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
