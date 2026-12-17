# ADR 0003: InfraSpec Compilation to OpenTofu HCL with OPA Policy Gates

## Status
Accepted

## Context
The Visual Builder and AI Planner need a safe intermediate representation that prevents arbitrary HCL injection while enforcing security guardrails before cloud mutations occur.

## Decision
Model visual stacks as `InfraSpec` (`packages/cloud-schema` and `packages/graph-schema/schema.json`), deterministically compile `InfraSpec` into HCL in `services/infrastructure-engine`, and evaluate synthesized plan inputs against Rego policies (`policies/opa/baseline.rego`) via OPA before any `tofu apply` is permitted.

## Consequences
- Only allowlisted resource types (`aws_vpc`, `aws_subnet`, `aws_security_group`, `aws_instance`, `aws_s3_bucket`, `aws_db_instance`) can be compiled from the builder.
- Policy violations halt `DeploymentWorkflow` with `policy_denied` before reaching human approval or `apply`.
