# InfraView Engineering Logbook

> **Maintenance Rule:** Every agent or developer working on this repository must append entries to this logbook whenever files are changed, features are added, errors are encountered, fixes are applied, or verifications are run. Record exact file paths, root causes, fixes, and test/build results.

---

## Current Project Snapshot (as of 2026-12-17)

- **Latest Git Commit**: `56df8aa` (`FEAT(Milestone 4): AI control plane created - 02`)
- **Implemented Milestones**:
  - **Milestone 0**: Monorepo scaffold, local Docker Compose (`postgres:17` on `5433`, `redis:7-alpine` on `6379`, `openpolicyagent/opa:latest` on `8181`), PostgreSQL schema (`001_initial_schema.sql`), baseline OPA Rego rules.
  - **Milestone 1**: Cross-account AWS IAM onboarding template (`infrastructure/aws/infraview-onboarding.yaml`), canonical Go `cloud-schema`, `services/discovery-engine` (STS `AssumeRole` + multi-region AWS SDK v2 discovery), `services/control-plane` (Chi HTTP API, `pgx`, AES-256-GCM ExternalId encryption, WebSocket hub, audit logs).
  - **Milestone 2**: `apps/web` Visual Infrastructure Explorer (Next.js 16, React 19, TypeScript, Tailwind CSS 4, `@xyflow/react` v13, `elkjs`, Zustand, TanStack Query, live WebSocket updates, Account Onboarding modal, Resource Inspector).
  - **Milestone 3**: Visual Builder, `InfraSpec` intermediate representation, `services/infrastructure-engine` (HCL compiler, OPA policy gate, OpenTofu `tofu` runner), STS `WriteRoleARN` (`InfraViewProvisionRole`) credential injection, Monaco Editor HCL viewer, Plan/OPA/Approve/Apply flow (verified creating a real S3 bucket in AWS).
  - **Milestone 4**: Independent Python `services/ai-engine` (FastAPI, LangGraph multi-agent router, Pydantic, LiteLLM/Ollama + deterministic fallback), `control-plane` `/api/v1/ai/chat` proxy + `ai_agent` audit logging, `AiEngineerDrawer` with **Load into Builder** handoff.
- **Planned / Remaining**:
  - **Milestone 5**: Temporal durable workflows (`services/workflow-engine`), CloudWatch metrics, Cost Explorer, drift detection, OpenTelemetry/Prometheus/Grafana/Loki, and ECS Fargate Terraform/CI deployment.

### Verified Local Toolchain
- **OS**: Windows (`windows_amd64`)
- **Docker**: `29.8.1`, Docker Compose `v5.5.1`
- **Go**: `go1.27.4` (`C:\Program Files\Go\bin\go.exe`)
- **OpenTofu**: `v1.13.11` (`tofu` on `PATH`)
- **Node.js / pnpm**: `pnpm@12.9.1`
- **Python**: `3.12.15` managed via `uv` in `services/ai-engine/.venv`
- **Docker Images**: `postgres:17`, `redis:7-alpine`, `openpolicyagent/opa:latest`, `aquasec/trivy:latest`, `prom/prometheus:latest`, `grafana/grafana:latest`

---

## Chronological Change, Error & Fix Log

### 2026-12-08 — Pre-Implementation Architecture & Planning
- **Action**: Audited empty workspace `c:\Dev\Project-dir\InfraView` and checked host toolchains (`git`, `node`, `npm`, `pnpm`, `python`, `docker` found; `go`, `tofu`, `opa`, `aws`, `protoc` missing at the time).
- **Deliverable**: Created `architecture_and_plan.md` artifact covering system architecture, module boundaries, PostgreSQL/JSONB + `InfraSpec` domain models, REST/WS/gRPC contracts, STS dual-role security model, risks, and Milestones 0–5.

---

### 2026-12-09 — Milestone 0: Workspace & Local Infrastructure
- **Changes**:
  - Scaffolded monorepo directories: `apps/web`, `services/{control-plane,discovery-engine,infrastructure-engine,workflow-engine,ai-engine}`, `packages/{cloud-schema,graph-schema,api-contracts}`, `infrastructure/{docker,terraform,aws}`, `policies/opa`, `deployments/{local,production}`, `docs/{architecture,api,decisions}`.
  - Created `deployments/local/docker-compose.yml` and `deployments/local/.env.example`.
  - Created `services/control-plane/migrations/001_initial_schema.sql` with 6 tables: `aws_accounts`, `stacks`, `resources`, `resource_edges`, `deployments`, `audit_logs`.
  - Created `policies/opa/baseline.rego` (denies S3 `public-read` ACL and Security Group `0.0.0.0/0` ingress on ports 22 / 3389).
  - Created `.gitignore` and `README.md`.
- **Errors Identified & Fixes**:
  1. **MinIO Image Pull Failure**: `minio/minio:latest` returned `pull access denied`; `quay.io/minio/minio:latest` returned `401 Unauthorized`.
     - **Fix**: Temporarily switched to `chrislusf/seaweedfs:latest`, then removed local S3 container completely from `docker-compose.yml` per user preference (using AWS S3 config in `.env` instead).
  2. **Temporal Pull Timeout / Cancellation**: `docker pull temporalio/temporal:latest` was canceled during slow download (`task-44`), though `redis:7-alpine` completed.
     - **Fix**: Started `postgres`, `redis`, and `opa` independently via `docker compose up -d postgres redis opa`; left `temporal` in `docker-compose.yml` for later use.
  3. **PostgreSQL Port `5432` Conflict**: `Bind for 0.0.0.0:5432 failed: port is already allocated` due to an existing local Postgres instance on host.
     - **Fix**: Mapped `infraview-postgres` to host port **`5433`** (`${POSTGRES_PORT:-5433}:5432`) in `deployments/local/docker-compose.yml`, `.env.example`, `.env`, and `README.md`.
- **Verification**: `docker compose ps` showed `infraview-postgres` (healthy, `5433`), `infraview-redis` (healthy, `6379`), `infraview-opa` (`8181`); `psql \dt` confirmed all 6 tables created.

---

### 2026-12-09 — Milestone 1: AWS Account Integration & Discovery Core
- **Changes**:
  - Created `infrastructure/aws/infraview-onboarding.yaml` CloudFormation template defining `InfraViewReadRole` (`ReadOnlyAccess` + Cost Explorer/CloudWatch/CloudTrail supplement + mandatory `sts:ExternalId`) and conditional `InfraViewProvisionRole` (`CreateProvisionRole`).
  - Created `go.work` and `packages/cloud-schema/schema.go` (`DiscoveredResource`, `DiscoveredEdge`, `OwnershipState`, `EdgeType`, `ComputeConfigHash`) + `schema_test.go`.
  - Built `services/discovery-engine`:
    - `internal/sts/assumerole.go`: `AssumeRoleConfig`, `ValidateRole` (`sts:AssumeRole` + `sts:GetCallerIdentity`).
    - `internal/scanner/{scanner.go,ec2.go,network_data.go,global.go}`: Concurrent multi-region discovery for VPC, Subnet, Security Group, EC2, RDS, ELBv2, Lambda, S3, and IAM Roles, extracting `CONTAINS`, `SECURED_BY`, and `ASSUMES_ROLE` edges.
    - `pkg/discovery/engine.go` & `cmd/server/main.go`.
  - Built `services/control-plane`:
    - `internal/crypto/{secret.go,secret_test.go}`: Cryptographic `ExternalId` generation (`iv-...`), SHA-256 hashing, AES-256-GCM encryption.
    - `internal/store/postgres.go`: Account CRUD, transactional `ReconcileDiscovery` (upserts resources, detects drift on `managed` resources, soft-deletes missing resources, prunes stale edges), graph/resource queries, and `WriteAuditLog`.
    - `internal/ws/hub.go`: WebSocket broadcast hub.
    - `internal/api/router.go` & `cmd/server/main.go`: Chi REST + WS server on `:8080`.
- **Errors Identified & Fixes**:
  1. **Go Build Multi-Package Output**: `go build ./pkg1 ./pkg2` did not emit an `.exe` in the working directory for smoke testing.
     - **Fix**: Built explicitly with `go build -o control-plane.exe ./services/control-plane/cmd/server` for smoke test, then removed temporary binary.
- **Verification**:
  - `go test ./packages/cloud-schema/... ./services/control-plane/...` passed.
  - Live smoke test against `infraview-postgres` (`5433`): `GET /healthz` (`200`), `POST /api/v1/accounts/external-id` (`200`), `GET /api/v1/accounts` (`200`).
  - User connected real AWS sandbox account (`822778709224`) and synced real VPCs, Subnets, Security Groups, Lambda, S3, and IAM roles.

---

### 2026-12-09 — Milestone 2: Visual Infrastructure Explorer (`apps/web`)
- **Changes**:
  - Scaffolded Next.js 16 + React 19 + TypeScript + Tailwind CSS 4 in `apps/web`.
  - Installed `@xyflow/react`, `elkjs`, `zustand`, `@tanstack/react-query`, `lucide-react`.
  - Built `lib/types.ts`, `lib/api.ts`, `store/useExplorerStore.ts`, `hooks/useControlPlaneWS.ts`.
  - Built `lib/elkLayout.ts` (ELK layered right-directed layout), `components/canvas/{AwsResourceNode.tsx,InfraCanvas.tsx}`, `components/ide/{TopBar.tsx,ExplorerShell.tsx}`, `components/accounts/ConnectAccountModal.tsx`, `components/inspector/ResourceInspector.tsx`, and `components/providers/QueryProvider.tsx`.
  - Updated `services/control-plane/cmd/server/main.go` with `loadDotEnv` to auto-load `deployments/local/.env` on startup, and added `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` placeholders to `.env` and `.env.example`.
- **Errors Identified & Fixes**:
  1. **React Flow v13 `colorMode` Type Error**: `pnpm build` failed in `InfraCanvas.tsx` with `Property 'colorMode' does not exist on type 'ReactFlowProps'`.
     - **Fix**: Removed `colorMode="dark"` prop from `<ReactFlow>` (dark styling handled via Tailwind/CSS).
  2. **Go `build -o $null` Flag Error**: Passing PowerShell `$null` to `-o` caused `go build` to misparse package path.
     - **Fix**: Ran `go build ./services/control-plane/cmd/server` without `-o $null`.
- **Verification**: `pnpm build` in `apps/web` and `go build ./services/control-plane/cmd/server` exited with code `0`.

---

### 2026-12-10 — Explorer Bug Fixes, Milestone 3 (Visual Builder & OpenTofu), & Milestone 4 (AI Cloud Engineer)
- **Bug Fixes (from User UI Screenshots)**:
  1. **`ResourceInspector` Runtime TypeError (`Cannot read properties of null (reading 'length')`)**:
     - **Root Cause**: `GetResourceDetail` in `services/control-plane/internal/store/postgres.go` declared `var edges []ResourceEdge`, which Go serialized as `null` when a resource had 0 edges.
     - **Fix**: Initialized `edges := []ResourceEdge{}` in `postgres.go` and added `(data.edges ?? [])` guards in `apps/web/components/inspector/ResourceInspector.tsx`.
  2. **TopBar Connect Button UX**:
     - **Root Cause**: `TopBar.tsx` always displayed the primary blue `Connect Account` button even when an account was already connected.
     - **Fix**: Updated `TopBar.tsx` to display a green `Connected` badge + `Sync AWS` + subtle `Add Account` button when accounts exist, and `Connect Account` only when none are connected.

- **Milestone 3 Changes (Visual Builder, InfraSpec & OpenTofu)**:
  - Created `packages/cloud-schema/infraspec.go` (`InfraSpec`, `SpecNode`, `SpecEdge`, `ValidateInfraSpec`).
  - Created `services/infrastructure-engine`:
    - `internal/compiler/{hcl.go,hcl_test.go}`: Compiles `InfraSpec` + edges into OpenTofu `main.tf` and synthesizes OPA plan JSON.
    - `internal/policy/opa.go`: Evaluates specs against `http://localhost:8181/v1/data/infraview/baseline/deny`.
    - `internal/runner/tofu.go`: Runs `tofu init`, `tofu plan -out=tfplan`, and `tofu apply -auto-approve tfplan` in `.infraview-workspaces/<stack_id>/`.
    - `pkg/infra/engine.go`.
  - Wired STS `WriteRoleARN` (`InfraViewProvisionRole`) credential injection:
    - Added `AssumeRoleEnv` in `services/discovery-engine/internal/sts/assumerole.go` and `pkg/discovery/engine.go`.
    - Added `UpdateAccountWriteRole` (`PATCH /api/v1/accounts/{id}`) and `internal/store/stacks.go` + `internal/api/stacks.go` (`/api/v1/stacks`, `/compile`, `/{id}/plan`, `/deployments/{id}/approve`, `/reject`).
  - Installed `@monaco-editor/react` in `apps/web` and built `apps/web/components/builder/BuilderView.tsx` (Component Palette, React Flow Builder, Properties tab, Monaco HCL viewer, Plan & OPA tab, inline `WriteRoleARN` prompt) + Explorer/Builder mode switcher in `TopBar.tsx`.
- **Milestone 3 Errors Identified & Fixes**:
  1. **`go.work` Duplicate Path**: `services/infrastructure-engine` appeared twice in `go.work`.
     - **Fix**: Cleaned up `go.work` to list each module once.
  2. **Unused Variable in `stacks.go`**: `declared and not used: planErrMsg` failed `go test`.
     - **Fix**: Removed unused `planErrMsg` and `planRes` placeholder in `services/control-plane/internal/api/stacks.go`.
- **Milestone 3 Verification**:
  - `go test ./packages/cloud-schema/... ./services/infrastructure-engine/... ./services/control-plane/...` passed.
  - Live test against `control-plane` (`:8089`) and OPA (`:8181`): `/api/v1/stacks/compile` returned 500-byte HCL (`200 OK`); OPA denied `0.0.0.0/0` SSH port 22.
  - `pnpm build` in `apps/web` passed.
  - User verified live provisioning by creating a real demo S3 bucket in AWS via Builder mode (commit `fc3b15e`).

- **Milestone 4 Changes (AI Cloud Engineer)**:
  - Created `services/ai-engine`:
    - `requirements.txt`: `fastapi`, `uvicorn`, `pydantic`, `httpx`, `langgraph`, `litellm`.
    - `app/schemas.py`: Pydantic models (`InfraSpec`, `Finding`, `ChatRequest`, `ChatResponse`).
    - `app/tools.py`: Read-only HTTP tools (`fetch_graph`, `fetch_accounts`) against `control-plane` (zero AWS credentials).
    - `app/graph.py`: LangGraph `StateGraph` (`inspect_context` → `route_intent` → `infrastructure_planner` | `security_analyst` | `cost_analyst` | `configuration_analyst`), with LiteLLM/Ollama support and deterministic fallback.
    - `app/main.py`: FastAPI server on `:8082` (`/healthz`, `/v1/chat`).
    - `tests/test_graph.py`: Unit tests for planner `InfraSpec` output and security findings.
  - Added `services/control-plane/internal/api/ai.go` (`POST /api/v1/ai/chat`) proxying to `AI_ENGINE_URL` (`http://localhost:8082`) and writing `ai_agent` audit logs; added `AI_ENGINE_URL` to `.env` and `.env.example`.
  - Built `apps/web/components/ai/AiEngineerDrawer.tsx` and wired **Load into Builder** into `BuilderView.tsx`, `TopBar.tsx`, `ExplorerShell.tsx`, and `useExplorerStore.ts`.
- **Milestone 4 Errors Identified & Fixes**:
  1. **Windows `python` Stub Missing Runtime**: `python --version` hit the Windows Store stub.
     - **Fix**: Used `uv venv --python 3.12 .venv` + `uv pip install -r requirements.txt` to provision Python 3.12.15 in `services/ai-engine/.venv`.
- **Milestone 4 Verification**:
  - `services/ai-engine`: `.\.venv\Scripts\python.exe -m unittest discover -s tests -v` — 2/2 passed (`0.021s`).
  - Go tests & `go build ./services/control-plane/cmd/server` passed.
  - `apps/web`: `pnpm build` passed.

- **Documentation & Git Hygiene Fixes**:
  - Updated `README.md` with full setup, use cases, API reference, and test instructions.
  - Updated `.gitignore` to ignore `.infraview-workspaces/` and `tfplan`.
  - Identified that commit `fc3b15e` had tracked `.infraview-workspaces/97cb6798-b08d-45ae-a4c4-92bcbdc33e62/{.terraform.lock.hcl,main.tf,tfplan}` before `.gitignore` was updated; untracked in commit `a64ceb7`.
  - Identified nested `apps/web/.git` created by `create-next-app` causing `git status` submodule warning (` m apps/web`); resolved by removing `apps/web/.git` and tracking `apps/web` as normal files in commits `824ddc7` and `56df8aa`.

---

### 2026-12-17 — Logbook Initialization
- **Action**: Created `logbook.md` to maintain a complete, persistent engineering history of all workspace changes, errors, fixes, and verifications.

### 2026-12-17 — Global Design & Engineering Skills Installed (`emilkowalski/skills`)
- **Action**: Cloned `https://github.com/emilkowalski/skills` to a temporary directory, inspected its `skills/` structure, and installed all **23** design/engineering skills globally into `C:\Users\Admin\.gemini\config\skills\`:
  - `animate`, `animate-expo`, `animation-performance`, `animation-vocabulary`, `apple-design`, `ask-emil`, `ask-sonner`, `break-ui`, `choreograph`, `emil-design-eng`, `find-animation-opportunities`, `fix-layout-shift`, `gestures`, `improve-animations`, `interrupt-ui`, `learn-taste`, `mobile-native`, `pick-ui-library`, `prototype`, `remove-animations`, `review-animations`, `ui-research`, `write-swift`.
- **Cleanup**: Removed temporary clone at `$env:TEMP\emil-skills`.
- **Next Usage**: Ready to apply `emil-design-eng`, `animate`, `fix-layout-shift`, `review-animations`, and `improve-animations` when polishing `apps/web` UI/UX and starting Milestone 5.

### 2026-12-17 — Milestone 5 Complete: Intelligence, Temporal Workflows, Production IaC & Emil Design Engineering Polish
Executed via 3-worker Swarm (`backend-intel`, `workflow-infra`, `frontend-ui`), landed into the main workspace, and verified end-to-end without provisioning any AWS resources.

#### 1. Backend Cloud Intelligence & AI Tools (`backend-intel`)
- **`services/discovery-engine`**:
  - Added `aws-sdk-go-v2/service/{cloudwatch,costexplorer,cloudtrail}` to `go.mod` / `go.sum`.
  - Created `internal/scanner/intelligence.go` & `intelligence_test.go`: read-only CloudWatch metrics (`ec2`, `rds`, `lambda`), Cost Explorer (`ce:GetCostAndUsage` grouped by service), and CloudTrail (`cloudtrail:LookupEvents`) resource history.
  - Exposed `GetResourceMetrics`, `GetAccountCost`, and `LookupResourceHistory` via `pkg/discovery/engine.go`.
- **`services/control-plane`**:
  - Created `internal/api/intelligence.go` & `intelligence_test.go` and wired routes in `router.go`:
    - `GET /api/v1/resources/{id}/metrics`
    - `GET /api/v1/resources/{id}/history`
    - `GET /api/v1/accounts/{id}/cost`
    - `GET /api/v1/intelligence/findings` (aggregates security, unused resources, and drift)
    - `POST /api/v1/stacks/{id}/drift` (compares desired `InfraSpec` vs actual discovered resources)
    - `GET /metrics` (Prometheus text exposition format)
- **`services/ai-engine`**:
  - Updated `app/tools.py` (`fetch_account_cost`, `fetch_audit_logs`) and `app/graph.py` (`Cost Analyst` & `Configuration Analyst`), plus `tests/test_graph.py`.

#### 2. Temporal Workflows, Contracts, Production IaC & Docs (`workflow-infra`)
- **`services/workflow-engine`**:
  - Created `go.mod`, `go.sum`, `cmd/worker/main.go`, `internal/activities/activities.go`, `internal/workflows/discovery.go` (`DiscoverySyncWorkflow`), `internal/workflows/deployment.go` (`DeploymentWorkflow`: `Plan → OPA → WaitForApprovalSignal → Apply → Verify`), and `internal/workflows/workflows_test.go` (`testsuite.WorkflowTestSuite`).
  - Kept `services/workflow-engine` outside `go.work` (`GOWORK=off`) to avoid a `google.golang.org/genproto` split-package conflict with `go.temporal.io/api@v1.44.1`.
- **Canonical Contracts**:
  - `packages/api-contracts/proto/infraview.proto` (Protobuf v3 service definitions)
  - `packages/graph-schema/schema.json` (JSON Schema Draft 2020-12)
- **Production Dockerfiles, Terraform & CI**:
  - `infrastructure/docker/Dockerfile.{control-plane,web,ai-engine,workflow-engine}`
  - `infrastructure/terraform/{versions,variables,kms,network,ecr,s3,rds,ecs,outputs}.tf` & `.terraform.lock.hcl` (ECS Fargate, Multi-AZ RDS PostgreSQL 17, KMS, S3, ECR, ALB)
  - `deployments/production/prometheus.yml` & `.github/workflows/ci.yml`
  - `docs/architecture/overview.md` & `docs/decisions/0001-cross-account-sts-access.md`, `0002-temporal-deployment-workflows.md`, `0003-opentofu-and-opa-policy-gates.md`.

#### 3. Frontend Intelligence View & `emil-design-eng` UI Polish (`frontend-ui`)
- **Design Engineering (`apps/web/app/globals.css`)**: Added `--ease-out`, `--ease-in-out`, `--ease-drawer`, `.ui-press` (`scale(0.97)` on `:active`), `@media (hover: hover) and (pointer: fine)` `.ui-hover-surface`, `.ui-modal-backdrop`/`.ui-modal-panel` (`scale(0.96)` `@starting-style`), `.ui-drawer-right`, `.ui-enter`, and `prefers-reduced-motion` rules.
- **Intelligence Dashboard (`apps/web/components/intelligence/IntelligenceView.tsx`)**: Cost Explorer summary, Security/Unused/Drift findings with filters & Inspect/Ask AI actions, Stack Drift Check trigger, and Audit Log timeline.
- **Inspector & IDE Shell**: Added **Intelligence** tab in `TopBar.tsx` / `ExplorerShell.tsx`; added Overview / Metrics (CloudWatch) / History (CloudTrail) tabs + **Explain with AI** handoff in `ResourceInspector.tsx`; polished `ConnectAccountModal.tsx`, `AiEngineerDrawer.tsx`, and `BuilderView.tsx`.

#### 4. Errors Identified & Fixes During Landing/Verification
- **Error**: `tofu validate` in `infrastructure/terraform` failed on first run (`there is no package for registry.opentofu.org/hashicorp/aws 5.100.0 cached in .terraform\providers`) because `.terraform/` is gitignored and wasn't copied from the worker worktree.
  - **Fix**: Ran `tofu init -backend=false` in `infrastructure/terraform` (installed `hashicorp/aws v5.100.0` from `.terraform.lock.hcl`), then `tofu validate` succeeded.

#### 5. Final Verification Results (Main Workspace)
- `go test ./packages/cloud-schema/... ./services/discovery-engine/... ./services/infrastructure-engine/... ./services/control-plane/...`: All tests passed (`cloud-schema`, `discovery-engine/internal/scanner`, `infrastructure-engine/internal/compiler`, `control-plane/internal/api`, `control-plane/internal/crypto`).
- `GOWORK=off go test ./...` in `services/workflow-engine`: All workflow tests passed (`0.422s`).
- `services/ai-engine`: `.\.venv\Scripts\python.exe -m unittest discover -s tests -v`: 4/4 tests passed (`0.017s`).
- `infrastructure/terraform`: `tofu init -backend=false` + `tofu validate`: `Success! The configuration is valid.` (No `apply` run; zero AWS resources created.)
- `apps/web`: `pnpm build` (Next.js 16.5.1 Turbopack + TypeScript): Exited with code `0`.

### 2026-12-17 — Playwright Live UI Audit & `emil-design-eng` / `design-taste-frontend` Polish
Executed via 2-worker Swarm (`ui-auditor` + `ui-polisher`) against live `http://localhost:3000` (1440x900 dark mode).

#### Issues Identified by Playwright Audit
1. **TopBar overflow & wrapping at 1440px**: `+ Add Account` clipped off the right edge; `Control Plane`, `AI Engineer`, and `Sync AWS` wrapped onto 2 lines; redundant `Live` + `Connected` pills; 3 inconsistent active colors on Explorer/Builder/Intelligence tabs.
2. **Right-pane drawer collision**: Opening `AiEngineerDrawer` while `ResourceInspector` was open rendered both (~780px), crushing the canvas; `Native ID` and `ARN` wrapped mid-token without copy buttons.
3. **React Flow readability & density**: 71 leaf elements `<11px`, heavy repeated `[Discovered]` pills, always-visible handles, backward `DEPLOYED_IN` edge in Builder, and unstyled browser-default `enable_dns_hostnames` checkbox.
4. **Intelligence CLS & balance**: No reserved height on Cost Explorer loading state; Findings card collapsed to 1 line leaving whitespace next to Audit Log.
5. **Motion & Console**: 5 elements using `transition: all`; React StrictMode WebSocket double-mount console warning (`WebSocket is closed before the connection is established`).

#### Fixes Applied (`apps/web`)
- `apps/web/components/ide/TopBar.tsx`: Unified active tab surface (`bg-zinc-800 text-zinc-50 ring-1 ring-zinc-700/80`), added `whitespace-nowrap shrink-0`, removed redundant `Connected` pill, tightened widths so `+ Add Account` fits at `1428px` within `1440px`.
- `apps/web/store/useExplorerStore.ts`: Enforced single-right-pane focus (`ResourceInspector` and `AiEngineerDrawer` mutually dismiss).
- `apps/web/components/inspector/ResourceInspector.tsx`: Added `truncate` + one-click copy buttons for `Native ID` and `ARN`, `tabular-nums` on counts/metrics, and `>= 11px` labels.
- `apps/web/components/canvas/{AwsResourceNode.tsx,InfraCanvas.tsx}` & `apps/web/app/globals.css`: Replaced `transition-all` with explicit `transition-[border-color,box-shadow]` and `.react-flow__controls-button` overrides, raised labels to `>= 11px`, made handles fade in on hover (`group-hover:!opacity-100`), and toned down `discovered` badge.
- `apps/web/components/builder/BuilderView.tsx`: Positioned `sg_web` (`x: 80`) left of `vpc_main` (`x: 380`) so `DEPLOYED_IN` routes left-to-right, and replaced boolean checkbox with a dark IDE `role="switch"` toggle.
- `apps/web/components/intelligence/IntelligenceView.tsx`: Added `min-h-[220px]` skeleton loader on Cost Explorer, balanced bottom-row heights (`min-h-[340px]`), and `tabular-nums`.
- `apps/web/hooks/useControlPlaneWS.ts`: Added 50ms mount delay + `readyState` cleanup guard to eliminate StrictMode WS console warning.
- **Dev Server Cache Error**: Landing files + `pnpm build` invalidated the running `next dev` `.next` directory (`500 Internal Server Error`). Resolved by clearing `apps/web/.next` and restarting `pnpm dev` cleanly (`200 OK`).

#### Final Playwright Verification (1440x900)
- `0` console errors/warnings, `0` page errors, `0` failed network requests.
- TopBar `overflowX: false`, `+ Add Account` right edge at `1428px`.
- `smallFontLeafCount` reduced `71 -> 1`; `transitionAllCount` reduced `5 -> 1`.
- `pnpm build` in `apps/web` exited with code `0`.

### 2026-12-17 — `.gitignore` Update
- Updated `.gitignore` to also ignore Playwright/test output directories (`test-results/`, `playwright-report/`, `.playwright/`). Verified `git status -s` has no untracked runtime caches (`.terraform/`, `.venv/`, `.next/`, `.infraview-workspaces/` are all properly ignored).

### 2026-12-18 — AWS Cloud Console Theme, Custom SVG Icons & Grouped Topology Redesign
Redesigned `apps/web` to improve business visibility and cloud-console ergonomics (keeping InfraView's own logo, adopting an AWS-inspired Cloud Navy + Amber `#FF9900` theme):

- **Palette & Typography**:
  - `apps/web/app/layout.tsx`: Switched UI font to `Plus Jakarta Sans` + `JetBrains Mono` with `#0B111B` base background.
  - `apps/web/app/globals.css`: Added AWS Cloud Navy surface tokens (`#0B111B`, `#0F172A`, `#162032`, `#1E2D42`, `#FF9900`, `#38BDF8`).
- **Custom SVG Assets (`apps/web/components/icons/AwsServiceIcons.tsx`)**:
  - Created custom InfraView cloud-graph logo (`InfraViewLogo`) and full-color AWS-inspired SVG service icons (`vpc`, `subnet`, `security_group`, `ec2`, `lambda`, `rds`, `s3`, `elb`, `iam`).
- **Two-Tier TopBar (`apps/web/components/ide/TopBar.tsx`)**:
  - Tier 1: Brand + `Explorer | Builder | Intelligence` tabs with `#FF9900` active indicator + `AI Engineer`, `Live`, `Sync AWS`, and `Add Account`.
  - Tier 2 (Explorer mode): Account selector, Region filter, Service filter, Search bar, and **Grouped Zones / Flat Graph** toggle (`groupedView` in `useExplorerStore.ts`).
- **Grouped Cloud Topology (`apps/web/components/canvas/GroupZoneNode.tsx`, `apps/web/lib/groupedLayout.ts`, `InfraCanvas.tsx`, `AwsResourceNode.tsx`)**:
  - Organizes discovered resources into a **Global / IAM & Storage** zone and per-**VPC** zone containers (with CIDR & resource count headers) while preserving a flat ELK.js mode toggle.
- **Upgraded Resource Inspector (`apps/web/components/inspector/ResourceInspector.tsx`)**:
  - Added full-color service icon header, prominent **Explain with AI** button, **named clickable relationships** (resolving peer resource names/types from the graph), and a **Key-Value Configuration Table** with a `Raw JSON` toggle.
- **Harmonized Views**: Updated `BuilderView.tsx`, `AiEngineerDrawer.tsx`, `ConnectAccountModal.tsx`, and `ExplorerShell.tsx` to match the AWS Cloud Navy + Amber palette.
- **Error Fixed During Build**: `ResourceInspector.tsx` referenced `s.id`, `s.namespace`, `s.metric_name` on `ResourceMetricSeries`; updated to `s.name`, `s.stat`, `s.label`, and `metricsData.series ?? metricsData.metrics`.
- **Verification**: `pnpm build` in `apps/web` exited with code `0` (`Compiled successfully in 7.6s`, `Finished TypeScript in 10.0s`).

### 2026-12-18 — Production-Readiness Improvements Complete (Trivy, Temporal Dispatch, JWT/RBAC, S3 Remote State, Expanded Builder & UI Sparklines)
Executed via 4-worker Swarm (`infra-trivy-hcl`, `control-plane-wire`, `frontend-polish`, `monitor`), landed into `c:\Dev\Project-dir\InfraView`, and verified end-to-end:

1. **Trivy IaC Security Scanning & Expanded HCL Compiler (`packages/cloud-schema`, `services/infrastructure-engine`)**:
   - `packages/cloud-schema/infraspec.go`: Added `aws_internet_gateway`, `aws_lb`, `aws_lambda_function`, `aws_iam_role` to `SupportedBuilderTypes`; added optional `BackendBucket` (`backend_bucket`) to `InfraSpec`.
   - `services/infrastructure-engine/internal/compiler/hcl.go` & `hcl_test.go`: Added HCL compilation + edge wiring for the 4 new resource types and optional `backend "s3"` block (`spec.BackendBucket` or `S3_BUCKET_STATE`).
   - `services/infrastructure-engine/internal/policy/trivy.go` & `trivy_test.go`: Added `ScanTrivy(ctx, hcl)` running `trivy config --format json` or Docker `aquasec/trivy:latest` (with graceful `trivy-unavailable` fallback), exported via `services/infrastructure-engine/pkg/infra/engine.go`.

2. **Control Plane JWT/RBAC, Trivy Persistence & Temporal Dispatch (`services/control-plane`)**:
   - `internal/auth/rbac.go` & `rbac_test.go`: Added `AUTH_MODE=local` (default `local-admin` with `approver` role) and `AUTH_MODE=jwt` (HMAC-SHA256 Bearer JWT with `viewer`, `operator`, `approver` role enforcement in `internal/api/router.go` & `router_rbac_test.go`).
   - `internal/store/stacks.go` & `internal/api/stacks.go`: Persisted and returned `trivy_report` JSONB on `deployments` during `handlePlanStack`.
   - `internal/workflow/client.go` & `client_test.go`: Added optional Temporal dispatch (`TEMPORAL_ENABLED=true`, `TEMPORAL_ADDRESS`) with clean fallback to direct execution when Temporal is offline.

3. **Frontend Polish, CloudWatch Sparklines & Trivy UI (`apps/web`)**:
   - `apps/web/components/intelligence/IntelligenceView.tsx`: Aligned all `zinc-*` classes to AWS Cloud Navy/Amber (`#0B111B`, `#0F172A`, `#162032`, `#1E2D42`, `#FF9900`, `slate-*`).
   - `apps/web/components/inspector/ResourceInspector.tsx`: Added inline SVG sparkline (`viewBox="0 0 240 48"`) with `#FF9900` stroke & gradient fill in the `Metrics` tab.
   - `apps/web/lib/types.ts` & `apps/web/components/builder/BuilderView.tsx`: Added `trivy_report` card in Plan & OPA tab and added `aws_internet_gateway`, `aws_lb`, `aws_lambda_function`, `aws_iam_role` to the Builder palette.

4. **Integrated Verification Results**:
   - `go test ./packages/cloud-schema/... ./services/discovery-engine/... ./services/infrastructure-engine/... ./services/control-plane/...`: All packages passed (`cloud-schema`, `scanner`, `compiler`, `policy`, `api`, `auth`, `crypto`, `workflow`).
   - `go build ./services/control-plane/cmd/server`: Exited with code `0`.
   - `pnpm build` in `apps/web`: Compiled and type-checked (`exit 0`).

### 2026-12-18 — `.gitignore` Verification & Update
- Added `*.sarif` and `.trivy-cache/` to `.gitignore`. Verified `git status -s` contains only source, config, test, and documentation files.
