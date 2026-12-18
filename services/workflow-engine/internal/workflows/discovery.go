package workflows

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/infraview/cloud-platform/services/workflow-engine/internal/activities"
)

const TaskQueue = "infraview-workflows"

// DiscoverySyncInput configures a durable multi-region AWS discovery sync workflow.
type DiscoverySyncInput struct {
	AccountID string   `json:"account_id"`
	Regions   []string `json:"regions,omitempty"`
}

// DiscoverySyncResult summarizes the outcome of DiscoverySyncWorkflow.
type DiscoverySyncResult struct {
	AccountID      string   `json:"account_id"`
	ResourceCount  int      `json:"resource_count"`
	EdgeCount      int      `json:"edge_count"`
	Warnings       []string `json:"warnings,omitempty"`
	CompletedAtUTC string   `json:"completed_at_utc"`
}

// DiscoverySyncWorkflow executes an account discovery sync with bounded retries.
func DiscoverySyncWorkflow(ctx workflow.Context, input DiscoverySyncInput) (*DiscoverySyncResult, error) {
	if input.AccountID == "" {
		return nil, fmt.Errorf("account_id is required")
	}

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var act *activities.Activities
	var syncOut activities.SyncAccountOutput
	err := workflow.ExecuteActivity(ctx, act.SyncAccount, activities.SyncAccountInput{
		AccountID: input.AccountID,
		Regions:   input.Regions,
	}).Get(ctx, &syncOut)
	if err != nil {
		return nil, fmt.Errorf("sync account %s: %w", input.AccountID, err)
	}

	return &DiscoverySyncResult{
		AccountID:      syncOut.AccountID,
		ResourceCount:  syncOut.ResourceCount,
		EdgeCount:      syncOut.EdgeCount,
		Warnings:       syncOut.Warnings,
		CompletedAtUTC: syncOut.CompletedAtUTC.UTC().Format(time.RFC3339),
	}, nil
}
