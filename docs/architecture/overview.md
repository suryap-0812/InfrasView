# InfrasView Architecture Overview

InfrasView is a visual AWS Cloud Control Plane combining live multi-region resource discovery, policy-gated OpenTofu provisioning, durable Temporal approval workflows, and an AI Cloud Engineer.

## System Topology

```mermaid
flowchart LR
  User["Operator Browser"] --> Web["apps/web (Next.js 16 + React Flow)"]
  Web -->|REST + WebSocket| CP["services/control-plane (Go + Chi)"]
  CP --> PG["PostgreSQL 17"]
  CP --> Redis["Redis 7"]
  CP --> Disc["services/discovery-engine (AWS SDK v2)"]
  CP --> Infra["services/infrastructure-engine (HCL + OpenTofu + OPA)"]
  CP --> AI["services/ai-engine (FastAPI + LangGraph)"]
  WF["services/workflow-engine (Temporal Worker)"] -->|Activities| CP
  Temporal["Temporal Server"] <--> WF
  Infra --> OPA["OPA Server"]
  Disc -->|STS AssumeRole + ExternalId| AWS["Target AWS Accounts"]
```

## Components

| Component | Language / Stack | Responsibility |
| :--- | :--- | :--- |
| `apps/web` | Next.js 16, React 19, React Flow, ELK.js, Zustand | Interactive topology canvas, Visual Builder, Intelligence view, AI drawer |
| `services/control-plane` | Go, Chi, pgx, Gorilla WebSocket | REST & WebSocket API, PostgreSQL inventory/audit store, AES-GCM secret encryption |
| `services/discovery-engine` | Go, AWS SDK v2 | STS `AssumeRole`, multi-region resource/edge scanning, CloudWatch/Cost/CloudTrail readers |
| `services/infrastructure-engine` | Go, OpenTofu, OPA | `InfraSpec` to HCL compiler, OPA policy evaluation, OpenTofu `plan`/`apply` runner |
| `services/workflow-engine` | Go, `go.temporal.io/sdk` | Durable `DiscoverySyncWorkflow` and `DeploymentWorkflow` (`Plan -> OPA -> Approval -> Apply -> Verify`) |
| `services/ai-engine` | Python, FastAPI, LangGraph, LiteLLM | Multi-agent cloud assistant with read-only Control Plane tools |

## Shared Contracts

- `packages/cloud-schema`: Canonical Go structs (`DiscoveredResource`, `DiscoveredEdge`, `InfraSpec`) and deterministic `ComputeConfigHash`.
- `packages/api-contracts/proto/infraview.proto`: Canonical Protobuf v3 service & message definitions.
- `packages/graph-schema/schema.json`: JSON Schema (Draft 2020-12) for graph topology and `InfraSpec` validation.

## Production Deployment

Production infrastructure is defined in `infrastructure/terraform/` targeting AWS ECS Fargate, Multi-AZ RDS PostgreSQL 17, KMS-encrypted S3 artifacts, ECR repositories, and an Application Load Balancer, with Prometheus metrics scraping configured in `deployments/production/prometheus.yml`.
