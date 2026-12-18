# ADR-0006: InfraSpec Intermediate Representation & PostgreSQL Graph Storage

- **Status**: Accepted
- **Date**: 2026-12-18

## Context
Both the Visual Builder and the AI Cloud Engineer need to produce infrastructure designs that compile deterministically into OpenTofu HCL, while the Explorer needs to store and query resource relationships without operational sprawl.

## Decision
1. Introduce **`InfraSpec`** (`packages/cloud-schema/infraspec.go`) as a strict JSON intermediate representation between the Visual Builder / AI Planner and the OpenTofu HCL compiler (`services/infrastructure-engine/internal/compiler/hcl.go`).
2. Store both normalized resource attributes (`JSONB`) and graph relationships (`resource_edges`) in **PostgreSQL 17** rather than introducing a separate graph database (e.g., Neo4j).

## Trade-Offs
- **Pros**:
  - Neither the React UI nor the LLM writes raw HCL directly, eliminating syntax hallucinations and enabling strict Pydantic + Go schema validation before `tofu plan` runs.
  - Keeping graph edges in PostgreSQL avoids operating an extra database in local/ECS deployments while supporting transactional reconciliation (`ReconcileDiscovery`).
- **Cons**:
  - Deep multi-hop graph traversals (e.g., 5+ hops) require recursive CTEs in SQL instead of Cypher; acceptable for typical VPC/Subnet/SG/Compute topologies.
  - Only resource types explicitly modeled in `InfraSpec` (`SupportedBuilderTypes`) can be compiled in Builder mode.
