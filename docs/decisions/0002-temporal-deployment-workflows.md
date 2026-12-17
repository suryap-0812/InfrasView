# ADR 0002: Durable Deployment Orchestration with Temporal

## Status
Accepted

## Context
Infrastructure deployments involve long-running OpenTofu plans, OPA policy checks, human approval gates that may wait hours, and post-apply drift verification. In-memory goroutines in `control-plane` cannot survive process restarts during an approval wait.

## Decision
Use Temporal (`services/workflow-engine`) to execute `DiscoverySyncWorkflow` and `DeploymentWorkflow` (`Plan -> OPA -> WaitForApprovalSignal -> Apply -> Verify`). Human approval or rejection is delivered via Temporal signal (`deployment-approval`) with a bounded timeout.

## Consequences
- Approval waits are durable across worker and control-plane restarts.
- Failed activities (`PlanStack`, `EvaluateOPA`, `ApplyStack`, `VerifyDeployment`) use bounded exponential-backoff retries.
- Workflows are unit-tested deterministically via `go.temporal.io/sdk/testsuite`.
