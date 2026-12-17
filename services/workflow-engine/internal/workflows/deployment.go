package workflows

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/infraview/cloud-platform/services/workflow-engine/internal/activities"
)

const (
	// ApprovalSignalName is sent by the Control Plane when an operator approves or rejects a plan.
	ApprovalSignalName = "deployment-approval"

	defaultApprovalTimeout = 24 * time.Hour
)

// ApprovalSignal is the payload delivered via Temporal signal to gate Apply.
type ApprovalSignal struct {
	Approved   bool   `json:"approved"`
	ReviewedBy string `json:"reviewed_by"`
	Comment    string `json:"comment,omitempty"`
}

// DeploymentInput configures the durable Plan -> OPA -> Approval -> Apply -> Verify pipeline.
type DeploymentInput struct {
	StackID         string        `json:"stack_id"`
	DeploymentID    string        `json:"deployment_id"`
	AccountID       string        `json:"account_id"`
	Region          string        `json:"region"`
	ApprovalTimeout time.Duration `json:"approval_timeout,omitempty"`
}

// DeploymentResult captures the final state of DeploymentWorkflow.
type DeploymentResult struct {
	StackID      string   `json:"stack_id"`
	DeploymentID string   `json:"deployment_id"`
	Status       string   `json:"status"`
	PlanSummary  string   `json:"plan_summary,omitempty"`
	ApplySummary string   `json:"apply_summary,omitempty"`
	OPAAllowed   bool     `json:"opa_allowed"`
	Violations   []string `json:"violations,omitempty"`
	ApprovedBy   string   `json:"approved_by,omitempty"`
	Verified     bool     `json:"verified"`
	DriftedCount int      `json:"drifted_count"`
}

// DeploymentWorkflow orchestrates: Plan -> OPA -> WaitForApprovalSignal -> Apply -> Verify.
func DeploymentWorkflow(ctx workflow.Context, input DeploymentInput) (*DeploymentResult, error) {
	if input.StackID == "" || input.DeploymentID == "" {
		return nil, fmt.Errorf("stack_id and deployment_id are required")
	}

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    1 * time.Minute,
			MaximumAttempts:    3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	result := &DeploymentResult{
		StackID:      input.StackID,
		DeploymentID: input.DeploymentID,
		Status:       "planning",
	}

	var act *activities.Activities

	// 1. Plan
	var planOut activities.PlanOutput
	if err := workflow.ExecuteActivity(ctx, act.PlanStack, activities.PlanInput{
		StackID:      input.StackID,
		DeploymentID: input.DeploymentID,
		AccountID:    input.AccountID,
		Region:       input.Region,
	}).Get(ctx, &planOut); err != nil {
		result.Status = "plan_failed"
		return result, fmt.Errorf("plan stack: %w", err)
	}
	result.PlanSummary = planOut.PlanSummary

	// 2. OPA Policy Gate
	var opaOut activities.OPAOutput
	if err := workflow.ExecuteActivity(ctx, act.EvaluateOPA, activities.OPAInput{
		StackID:      input.StackID,
		DeploymentID: input.DeploymentID,
	}).Get(ctx, &opaOut); err != nil {
		result.Status = "opa_error"
		return result, fmt.Errorf("evaluate opa: %w", err)
	}
	result.OPAAllowed = opaOut.Allowed
	result.Violations = opaOut.Violations
	if !opaOut.Allowed {
		result.Status = "policy_denied"
		return result, nil
	}

	// 3. WaitForApprovalSignal
	result.Status = "awaiting_approval"
	timeout := input.ApprovalTimeout
	if timeout <= 0 {
		timeout = defaultApprovalTimeout
	}

	var signal ApprovalSignal
	var timedOut bool
	sigChan := workflow.GetSignalChannel(ctx, ApprovalSignalName)

	selector := workflow.NewSelector(ctx)
	selector.AddReceive(sigChan, func(c workflow.ReceiveChannel, _ bool) {
		c.Receive(ctx, &signal)
	})
	selector.AddFuture(workflow.NewTimer(ctx, timeout), func(_ workflow.Future) {
		timedOut = true
	})
	selector.Select(ctx)

	if timedOut {
		result.Status = "approval_timed_out"
		return result, nil
	}
	if !signal.Approved {
		result.Status = "rejected"
		result.ApprovedBy = signal.ReviewedBy
		return result, nil
	}
	result.ApprovedBy = signal.ReviewedBy

	// 4. Apply
	var applyOut activities.ApplyOutput
	if err := workflow.ExecuteActivity(ctx, act.ApplyStack, activities.ApplyInput{
		StackID:      input.StackID,
		DeploymentID: input.DeploymentID,
		ApprovedBy:   signal.ReviewedBy,
	}).Get(ctx, &applyOut); err != nil {
		result.Status = "apply_failed"
		return result, fmt.Errorf("apply stack: %w", err)
	}
	result.ApplySummary = applyOut.ApplySummary

	// 5. Verify
	var verifyOut activities.VerifyOutput
	if err := workflow.ExecuteActivity(ctx, act.VerifyDeployment, activities.VerifyInput{
		StackID:      input.StackID,
		DeploymentID: input.DeploymentID,
		AccountID:    input.AccountID,
	}).Get(ctx, &verifyOut); err != nil {
		result.Status = "verify_failed"
		return result, fmt.Errorf("verify deployment: %w", err)
	}
	result.Verified = verifyOut.Verified
	result.DriftedCount = verifyOut.DriftedCount
	if verifyOut.Verified {
		result.Status = "succeeded"
	} else {
		result.Status = "drifted"
	}

	return result, nil
}
