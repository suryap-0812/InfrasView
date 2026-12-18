package activities

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Activities implements Temporal activities for InfraView discovery and deployment workflows.
type Activities struct {
	ControlPlaneURL string
	HTTPClient      *http.Client
}

// NewActivities constructs an Activities instance targeting the Control Plane API.
func NewActivities(controlPlaneURL string) *Activities {
	return &Activities{
		ControlPlaneURL: strings.TrimRight(controlPlaneURL, "/"),
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type SyncAccountInput struct {
	AccountID string   `json:"account_id"`
	Regions   []string `json:"regions,omitempty"`
}

type SyncAccountOutput struct {
	AccountID      string    `json:"account_id"`
	ResourceCount  int       `json:"resource_count"`
	EdgeCount      int       `json:"edge_count"`
	Warnings       []string  `json:"warnings,omitempty"`
	CompletedAtUTC time.Time `json:"completed_at_utc"`
}

type PlanInput struct {
	StackID      string `json:"stack_id"`
	DeploymentID string `json:"deployment_id"`
	AccountID    string `json:"account_id"`
	Region       string `json:"region"`
}

type PlanOutput struct {
	DeploymentID string `json:"deployment_id"`
	PlanSummary  string `json:"plan_summary"`
	HasChanges   bool   `json:"has_changes"`
	HCL          string `json:"hcl,omitempty"`
}

type OPAInput struct {
	StackID      string `json:"stack_id"`
	DeploymentID string `json:"deployment_id"`
}

type OPAOutput struct {
	Allowed    bool     `json:"allowed"`
	Violations []string `json:"violations,omitempty"`
	Warnings   []string `json:"warnings,omitempty"`
}

type ApplyInput struct {
	StackID      string `json:"stack_id"`
	DeploymentID string `json:"deployment_id"`
	ApprovedBy   string `json:"approved_by"`
}

type ApplyOutput struct {
	DeploymentID string `json:"deployment_id"`
	ApplySummary string `json:"apply_summary"`
	Status       string `json:"status"`
}

type VerifyInput struct {
	StackID      string `json:"stack_id"`
	DeploymentID string `json:"deployment_id"`
	AccountID    string `json:"account_id"`
}

type VerifyOutput struct {
	Verified       bool      `json:"verified"`
	DriftedCount   int       `json:"drifted_count"`
	ResourceCount  int       `json:"resource_count"`
	VerifiedAtUTC  time.Time `json:"verified_at_utc"`
	VerificationID string    `json:"verification_id,omitempty"`
}

func (a *Activities) SyncAccount(ctx context.Context, input SyncAccountInput) (*SyncAccountOutput, error) {
	if input.AccountID == "" {
		return nil, fmt.Errorf("account_id is required")
	}
	var out SyncAccountOutput
	if err := a.postJSON(ctx, fmt.Sprintf("/api/v1/accounts/%s/sync", input.AccountID), input, &out); err != nil {
		return nil, err
	}
	if out.AccountID == "" {
		out.AccountID = input.AccountID
	}
	if out.CompletedAtUTC.IsZero() {
		out.CompletedAtUTC = time.Now().UTC()
	}
	return &out, nil
}

func (a *Activities) PlanStack(ctx context.Context, input PlanInput) (*PlanOutput, error) {
	if input.StackID == "" {
		return nil, fmt.Errorf("stack_id is required")
	}
	var out PlanOutput
	if err := a.postJSON(ctx, fmt.Sprintf("/api/v1/stacks/%s/plan", input.StackID), input, &out); err != nil {
		return nil, err
	}
	if out.DeploymentID == "" {
		out.DeploymentID = input.DeploymentID
	}
	return &out, nil
}

func (a *Activities) EvaluateOPA(ctx context.Context, input OPAInput) (*OPAOutput, error) {
	if input.StackID == "" {
		return nil, fmt.Errorf("stack_id is required")
	}
	var out OPAOutput
	if err := a.postJSON(ctx, fmt.Sprintf("/api/v1/stacks/%s/policy-check", input.StackID), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (a *Activities) ApplyStack(ctx context.Context, input ApplyInput) (*ApplyOutput, error) {
	if input.DeploymentID == "" {
		return nil, fmt.Errorf("deployment_id is required")
	}
	var out ApplyOutput
	if err := a.postJSON(ctx, fmt.Sprintf("/api/v1/deployments/%s/approve", input.DeploymentID), input, &out); err != nil {
		return nil, err
	}
	if out.DeploymentID == "" {
		out.DeploymentID = input.DeploymentID
	}
	if out.Status == "" {
		out.Status = "applied"
	}
	return &out, nil
}

func (a *Activities) VerifyDeployment(ctx context.Context, input VerifyInput) (*VerifyOutput, error) {
	if input.StackID == "" {
		return nil, fmt.Errorf("stack_id is required")
	}
	var out VerifyOutput
	if err := a.postJSON(ctx, fmt.Sprintf("/api/v1/stacks/%s/drift", input.StackID), input, &out); err != nil {
		return nil, err
	}
	if out.VerifiedAtUTC.IsZero() {
		out.VerifiedAtUTC = time.Now().UTC()
	}
	return &out, nil
}

func (a *Activities) postJSON(ctx context.Context, path string, body any, target any) error {
	if a.ControlPlaneURL == "" {
		return fmt.Errorf("control plane URL is not configured")
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.ControlPlaneURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if svcToken := os.Getenv("INFRAVIEW_SERVICE_TOKEN"); svcToken != "" {
		req.Header.Set("X-InfraView-Service-Token", svcToken)
	}

	client := a.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("control plane request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("control plane returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}
	if target != nil && len(bytes.TrimSpace(respBytes)) > 0 {
		if err := json.Unmarshal(respBytes, target); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}
