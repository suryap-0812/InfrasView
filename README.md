# InfraView — Visual AWS Cloud Control Plane

InfraView is an AI-powered, visual **AWS Cloud Control Plane** inspired by n8n's workflow editor. It connects to AWS accounts via temporary cross-account credentials, discovers existing cloud resources, maps their relationships onto an interactive visual canvas, and provides a foundation for policy-gated Infrastructure as Code (OpenTofu) and AI-assisted cloud engineering.

---

## Use Cases

- **Multi-Account Cloud Visibility**: Connect one or more AWS accounts across multiple regions without storing permanent AWS access keys.
- **Automated Topology & Dependency Mapping**: Discover VPCs, Subnets, Security Groups, EC2 instances, RDS databases, ELBv2 load balancers, Lambda functions, S3 buckets, and IAM roles, and visualize relationships (`CONTAINS`, `SECURED_BY`, `ASSUMES_ROLE`).
- **Configuration & Ownership Inspection**: Inspect live resource attributes, tags, status, and edges while distinguishing `discovered`, `managed`, `external`, and `drifted` resources.
- **Auditability & Security-First Access**: Every account connection, disconnection, and discovery sync is logged to an immutable PostgreSQL `audit_logs` table and validated via AWS STS `ExternalId`.
- **Planned (Milestones 3–5)**: Visual drag-and-drop OpenTofu builder, OPA/Trivy policy gates, Temporal approval workflows, LangGraph AI Cloud Engineer, and CloudWatch/Cost/Drift intelligence.

---

## Project Status

| Milestone | Scope | Status |
| :--- | :--- | :--- |
| **Milestone 0** | Monorepo scaffold, Docker Compose (`postgres:17`, `redis`, `opa`), initial SQL schema & OPA baseline policy | Implemented |
| **Milestone 1** | Cross-account IAM CloudFormation template, Go `discovery-engine` (STS + multi-region AWS SDK v2), Go `control-plane` API & WebSocket hub | Implemented |
| **Milestone 2** | Next.js IDE (`apps/web`), React Flow canvas, ELK.js auto-layout, Resource Inspector, Account onboarding modal, live WebSocket updates | Implemented |
| **Milestone 3** | Visual Builder, `InfraSpec` → HCL compiler, OpenTofu `plan`/`apply`, OPA/Trivy gates, STS `WriteRoleARN` | Implemented |
| **Milestone 4** | Python `ai-engine` (LangGraph + LiteLLM/Ollama) with read-only Control Plane tools & Builder handoff | Implemented |
| **Milestone 5** | CloudWatch metrics, Cost Explorer, CloudTrail history, drift detection, Temporal `workflow-engine`, Prometheus/Docker/Terraform/CI | Implemented |

---

## Repository Structure

```text
InfraView/
├── apps/
│   └── web/                         # Next.js 16 + React Flow + ELK.js + Zustand + TanStack Query IDE
├── services/
│   ├── control-plane/               # Go Chi HTTP API, pgx PostgreSQL store, AES-GCM crypto, WebSocket hub
│   ├── discovery-engine/            # Go AWS SDK v2 STS AssumeRole & multi-region resource/edge scanner
│   ├── infrastructure-engine/       # (Milestone 3) InfraSpec -> HCL compiler & OpenTofu runner
│   ├── workflow-engine/             # (Milestone 3) Temporal workers
│   └── ai-engine/                   # (Milestone 4) Python LangGraph AI Cloud Engineer
├── packages/
│   ├── cloud-schema/                # Canonical Go resource/edge models & deterministic config hashing
│   ├── graph-schema/                # Graph taxonomy & layout definitions
│   └── api-contracts/               # Internal service contracts
├── infrastructure/
│   └── aws/
│       └── infraview-onboarding.yaml # CloudFormation template for InfraViewReadRole & InfraViewProvisionRole
├── policies/
│   └── opa/
│       └── baseline.rego            # Starter OPA guardrails (S3 public ACL, SSH/RDP 0.0.0.0/0)
└── deployments/
    └── local/
        ├── docker-compose.yml       # PostgreSQL 17 (port 5433), Redis (6379), OPA (8181), Temporal (7233/8233)
        └── .env.example             # Local environment template
```

---

## Prerequisites

- **Docker Desktop** (running)
- **Go 1.23+** (tested with Go 1.27)
- **Node.js & pnpm**
- **An AWS Account** with local IAM bootstrap credentials (an IAM user or role permitted to call `sts:AssumeRole`)

---

## Quick Start (Local Development)

### 1. Start Backing Infrastructure
Start PostgreSQL 17, Redis, and OPA:

```powershell
cd deployments/local
Copy-Item .env.example .env
docker compose up -d postgres redis opa
docker compose ps
```

PostgreSQL automatically initializes the schema from [001_initial_schema.sql](file:///c:/Dev/Project-dir/InfraView/services/control-plane/migrations/001_initial_schema.sql) on port **`5433`**.

### 2. Configure Environment Variables
Edit `deployments/local/.env` and set your local AWS bootstrap credentials (used by `control-plane` to call `sts:AssumeRole`):

```env
DATABASE_URL=postgres://infraview:infraview_dev@localhost:5433/infraview?sslmode=disable
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=YOUR_IAM_USER_ACCESS_KEY
AWS_SECRET_ACCESS_KEY=YOUR_IAM_USER_SECRET_KEY
```

### 3. Start the Go Control Plane
From the repository root (`control-plane` automatically loads `deployments/local/.env`):

```powershell
go run ./services/control-plane/cmd/server
```
If `go` is not on your `PATH`, use `& "C:\Program Files\Go\bin\go.exe" run ./services/control-plane/cmd/server`.

### 4. Start the Visual IDE (`apps/web`)
In a second terminal:

```powershell
cd apps/web
pnpm install
pnpm dev
```

Open **`http://localhost:3000`**.

---

## How to Use InfraView

### 1. Connect an AWS Account
1. In the top bar at `http://localhost:3000`, click **Connect Account**.
2. Copy the auto-generated **`ExternalId`** (e.g., `iv-...`).
3. In the **AWS Console → CloudFormation → Create stack**, upload `infrastructure/aws/infraview-onboarding.yaml`:
   - **TrustedPrincipalArn**: ARN of the local IAM user/role whose credentials are in `.env` (e.g., `arn:aws:iam::123456789012:user/your-user`).
   - **ExternalId**: Paste the `iv-...` value copied from InfraView.
   - **CreateProvisionRole**: `false` (read-only discovery).
4. Once the stack finishes (`CREATE_COMPLETE`), copy **`InfraViewReadRoleArn`** from the stack **Outputs** tab.
5. Back in InfraView, enter an **Account Alias**, paste **`InfraViewReadRoleArn`**, specify regions (e.g., `us-east-1`), and click **Validate & Connect**.

### 2. Discover & Explore Infrastructure
- Click **Sync AWS** in the top bar to scan all enabled regions.
- Discovered resources and relationships automatically render on the React Flow canvas with ELK.js layered layout.
- Use the **Account**, **Region**, **Service**, and **Search** controls in the top bar to filter the graph.
- Click any node to open the **Resource Inspector** on the right, view its JSON configuration, tags, status, and click through connected relationships.

---

## Local Endpoints & API Reference

### Backing Services
- **PostgreSQL 17**: `localhost:5433` (`db: infraview`, `user: infraview`)
- **Redis**: `localhost:6379`
- **OPA Server**: `http://localhost:8181`
- **Temporal** *(optional profile/pull)*: `localhost:7233` (gRPC) / `http://localhost:8233` (UI)

### Control Plane REST & WebSocket API (`http://localhost:8080`)
- `GET /healthz` — Service health check
- `POST /api/v1/accounts/external-id` — Generate a cryptographic `ExternalId`
- `POST /api/v1/accounts` — Validate `InfraViewReadRole` via STS `GetCallerIdentity` and register account
- `GET /api/v1/accounts` — List connected AWS accounts
- `DELETE /api/v1/accounts/{id}` — Disconnect an AWS account
- `POST /api/v1/accounts/{id}/sync` — Run multi-region discovery and reconcile PostgreSQL inventory
- `GET /api/v1/resources` — Search/filter discovered resources (`account_id`, `region`, `service`, `ownership`, `q`)
- `GET /api/v1/resources/{id}` — Get full resource details and edges
- `GET /api/v1/graph` — Get graph nodes and edges for visualization
- `GET /api/v1/audit-logs` — View recent audit log entries
- `WS /api/v1/ws` — Live WebSocket events (`account.connected`, `discovery.updated`)

---

## Testing & Verification

Run Go unit tests:
```powershell
go test ./packages/cloud-schema/... ./services/control-plane/...
```

Verify Next.js production build & TypeScript types:
```powershell
cd apps/web
pnpm build
```
