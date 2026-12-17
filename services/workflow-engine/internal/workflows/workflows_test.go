package workflows

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"

	"github.com/infraview/cloud-platform/services/workflow-engine/internal/activities"
)

func TestDiscoverySyncWorkflow_Success(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	act := &activities.Activities{}
	env.RegisterActivity(act)

	now := time.Date(2026, 12, 17, 16, 0, 0, 0, time.UTC)
	env.OnActivity(act.SyncAccount, mock.Anything, activities.SyncAccountInput{
		AccountID: "acc-123",
		Regions:   []string{"us-east-1"},
	}).Return(&activities.SyncAccountOutput{
		AccountID:      "acc-123",
		ResourceCount:  42,
		EdgeCount:      19,
		CompletedAtUTC: now,
	}, nil)

	env.ExecuteWorkflow(DiscoverySyncWorkflow, DiscoverySyncInput{
		AccountID: "acc-123",
		Regions:   []string{"us-east-1"},
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var res DiscoverySyncResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "acc-123", res.AccountID)
	require.Equal(t, 42, res.ResourceCount)
	require.Equal(t, 19, res.EdgeCount)
}

func TestDeploymentWorkflow_ApprovedSuccess(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	act := &activities.Activities{}
	env.RegisterActivity(act)

	env.OnActivity(act.PlanStack, mock.Anything, mock.Anything).Return(&activities.PlanOutput{
		DeploymentID: "dep-1",
		PlanSummary:  "Plan: 2 to add, 0 to change, 0 to destroy.",
		HasChanges:   true,
	}, nil)
	env.OnActivity(act.EvaluateOPA, mock.Anything, mock.Anything).Return(&activities.OPAOutput{
		Allowed: true,
	}, nil)
	env.OnActivity(act.ApplyStack, mock.Anything, activities.ApplyInput{
		StackID:      "stk-1",
		DeploymentID: "dep-1",
		ApprovedBy:   "alice@infraview.io",
	}).Return(&activities.ApplyOutput{
		DeploymentID: "dep-1",
		ApplySummary: "Apply complete! Resources: 2 added.",
		Status:       "applied",
	}, nil)
	env.OnActivity(act.VerifyDeployment, mock.Anything, mock.Anything).Return(&activities.VerifyOutput{
		Verified:      true,
		DriftedCount:  0,
		ResourceCount: 2,
		VerifiedAtUTC: time.Now().UTC(),
	}, nil)

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(ApprovalSignalName, ApprovalSignal{
			Approved:   true,
			ReviewedBy: "alice@infraview.io",
			Comment:    "LGTM",
		})
	}, 1*time.Minute)

	env.ExecuteWorkflow(DeploymentWorkflow, DeploymentInput{
		StackID:      "stk-1",
		DeploymentID: "dep-1",
		AccountID:    "acc-1",
		Region:       "us-east-1",
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var res DeploymentResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "succeeded", res.Status)
	require.True(t, res.OPAAllowed)
	require.True(t, res.Verified)
	require.Equal(t, "alice@infraview.io", res.ApprovedBy)
}

func TestDeploymentWorkflow_OPADenied(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	act := &activities.Activities{}
	env.RegisterActivity(act)

	env.OnActivity(act.PlanStack, mock.Anything, mock.Anything).Return(&activities.PlanOutput{
		DeploymentID: "dep-2",
		PlanSummary:  "Plan: 1 to add.",
		HasChanges:   true,
	}, nil)
	env.OnActivity(act.EvaluateOPA, mock.Anything, mock.Anything).Return(&activities.OPAOutput{
		Allowed:    false,
		Violations: []string{"S3 bucket must not have public-read ACL"},
	}, nil)

	env.ExecuteWorkflow(DeploymentWorkflow, DeploymentInput{
		StackID:      "stk-2",
		DeploymentID: "dep-2",
		AccountID:    "acc-1",
		Region:       "us-east-1",
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var res DeploymentResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "policy_denied", res.Status)
	require.False(t, res.OPAAllowed)
	require.Len(t, res.Violations, 1)
	env.AssertNotCalled(t, "ApplyStack", mock.Anything, mock.Anything)
}

func TestDeploymentWorkflow_Rejected(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	act := &activities.Activities{}
	env.RegisterActivity(act)

	env.OnActivity(act.PlanStack, mock.Anything, mock.Anything).Return(&activities.PlanOutput{
		DeploymentID: "dep-3",
		PlanSummary:  "Plan: 1 to destroy.",
		HasChanges:   true,
	}, nil)
	env.OnActivity(act.EvaluateOPA, mock.Anything, mock.Anything).Return(&activities.OPAOutput{
		Allowed: true,
	}, nil)

	env.RegisterDelayedCallback(func() {
		env.SignalWorkflow(ApprovalSignalName, ApprovalSignal{
			Approved:   false,
			ReviewedBy: "bob@infraview.io",
			Comment:    "Unexpected destroy",
		})
	}, 1*time.Minute)

	env.ExecuteWorkflow(DeploymentWorkflow, DeploymentInput{
		StackID:      "stk-3",
		DeploymentID: "dep-3",
		AccountID:    "acc-1",
		Region:       "us-east-1",
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var res DeploymentResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "rejected", res.Status)
	require.Equal(t, "bob@infraview.io", res.ApprovedBy)
	env.AssertNotCalled(t, "ApplyStack", mock.Anything, mock.Anything)
}

func TestDeploymentWorkflow_ApprovalTimeout(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()

	act := &activities.Activities{}
	env.RegisterActivity(act)

	env.OnActivity(act.PlanStack, mock.Anything, mock.Anything).Return(&activities.PlanOutput{
		DeploymentID: "dep-4",
		PlanSummary:  "Plan: 1 to add.",
		HasChanges:   true,
	}, nil)
	env.OnActivity(act.EvaluateOPA, mock.Anything, mock.Anything).Return(&activities.OPAOutput{
		Allowed: true,
	}, nil)

	env.ExecuteWorkflow(DeploymentWorkflow, DeploymentInput{
		StackID:         "stk-4",
		DeploymentID:    "dep-4",
		AccountID:       "acc-1",
		Region:          "us-east-1",
		ApprovalTimeout: 5 * time.Minute,
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	var res DeploymentResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "approval_timed_out", res.Status)
	env.AssertNotCalled(t, "ApplyStack", mock.Anything, mock.Anything)
	var _ context.Context
}
