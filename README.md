# InfrasView — Visual AWS Cloud Control Plane

### > Hello~ I am Surya P. This is my project on creating an AI powered, visual AWS Cloud Control Plane like an n8n workflow editor and a cloud visualizer. I thought to build this because I found it hard to keep track of my AWS services in check, so I decided to build one for myself that has simple drag-and-wire UI like n8n. 

**InfrasView** is an AI-powered, visual **AWS Cloud Control Plane** inspired by n8n's workflow editor. It connects to AWS accounts via temporary STS cross-account credentials, discovers existing cloud resources, maps dependencies onto an interactive canvas, compiles visual or AI-drafted `InfraSpec` graphs into OpenTofu HCL, enforces OPA + Trivy security gates, and requires explicit human approval before provisioning.
---

## Visual Demonstrations

### Live Walkthrough
> Recorded against the live local stack (`http://localhost:3000`, `1440×900`) connected to an AWS sandbox account.
> Full WebM recording: [docs/assets/demo.webm](docs/assets/demo.webm)

![InfrasView Live Demo](docs/assets/demo.gif)

### 1. Infrastructure Explorer (Grouped VPC & Global Zones)
![Explorer Canvas](docs/assets/01-explorer.png)

### 2. Resource Inspector (Key-Value Specs, Named Edges, Metrics & CloudTrail History)
![Resource Inspector](docs/assets/02-inspector.png)

### 3. Visual Infrastructure Builder (10 AWS Components + Monaco HCL + S3 Backend + OPA/Trivy)
![Visual Builder](docs/assets/03-builder.png)

### 4. Cloud Intelligence (Cost Explorer, Security/Unused/Drift Findings & Audit Log)
![Intelligence View](docs/assets/04-intelligence.png)

### 5. AI Cloud Engineer (LangGraph Multi-Agent Drawer + Builder Handoff)
![AI Cloud Engineer](docs/assets/05-ai-engineer.png)

---

## System Architecture & Deployment Lifecycle

### System Architecture

```mermaid
flowchart LR
    User["Cloud Engineer"] -->|HTTPS / WSS + HttpOnly Cookie| Web["apps/web (Next.js 16 + React Flow + ELK.js + Monaco)"]
    Web -->|REST + WS Ticket| CP["services/control-plane (Go + Chi + pgx)"]

    CP --> Disc["discovery-engine (Go + AWS SDK v2)"]
    CP --> Infra["infrastructure-engine (HCL + OpenTofu + OPA + Trivy)"]
    CP -->|X-InfraView-Service-Token| AI["ai-engine (Python + LangGraph + LiteLLM)"]
    CP -->|Optional TEMPORAL_ENABLED| WF["workflow-engine (Go + Temporal)"]

    AI -->|Read-Only HTTP Tools| CP
    CP --> PG[("PostgreSQL 17 (Inventory, Edges, Specs, Audit)")]
    CP --> Redis[("Redis 7")]
    Infra --> OPA["OPA (:8181) & Trivy (0.58.2)"]
    Disc -->|STS InfraViewReadRole| AWS["Target AWS Accounts"]
    Infra -->|STS InfraViewProvisionRole| AWS
```

### Deployment Lifecycle

```mermaid
flowchart TD
    A["Visual Builder or AI Cloud Engineer"] --> B["InfraSpec JSON (Validated by Pydantic & Go)"]
    B --> C["HCL Compiler (main.tf + Optional S3 Backend)"]
    C --> D["OpenTofu Plan (Isolated Workspace, Allowlisted Env)"]
    D --> E{"OPA Rego + Trivy Gates"}
    E -->|Violations / Fail-Closed| F["policy_failed (Blocked & Audited)"]
    E -->|Passed| G["awaiting_approval"]
    G -->|Reject| H["rejected (Audited)"]
    G -->|Approve| I["STS AssumeRole (InfraViewProvisionRole) → tofu apply"]
    I --> J["Discovery Reconciliation & Audit Log"]
```

---

## Security Architecture

InfrasView is designed as a **security-first Control Plane** with defense-in-depth across cloud access, service auth, policy enforcement, and AI boundaries:

- **AWS STS & `ExternalId` (Zero Static Target Keys)**: Target AWS accounts never share permanent IAM access keys. [infraview-onboarding.yaml](infrastructure/aws/infraview-onboarding.yaml) provisions two separated roles protected by a cryptographic `sts:ExternalId` (`iv-...`) to prevent confused-deputy attacks:
  - **`InfraViewReadRole`**: Scoped read-only discovery + CloudWatch, Cost Explorer, and CloudTrail access.
  - **`InfraViewProvisionRole`**: Opt-in write role assumed **only** during an approved `tofu apply`.
- **Temporary Credentials & AES-256-GCM**: Short-lived 1-hour STS credentials are minted per operation in memory (`services/discovery-engine/internal/sts/assumerole.go`). Stored `ExternalId` secrets are encrypted at rest with AES-256-GCM (`services/control-plane/internal/crypto/secret.go`), which fails closed if `INFRAVIEW_MASTER_KEY` (< 32 chars) is missing.
- **Fail-Closed JWT / RBAC & `HttpOnly` Cookies**:
  - `control-plane` defaults to `AUTH_MODE=jwt` (requiring `INFRAVIEW_JWT_SECRET` >= 32 chars) with 3 roles: `viewer` (read-only + AI chat), `operator` (sync, stack save/compile/plan/drift), and `approver` (approve/reject deployments, delete accounts). Local dev opts in explicitly via `AUTH_MODE=local`.
  - `apps/web` stores session JWTs in an `HttpOnly`, `SameSite=Strict` (`Secure` in production) cookie via `/api/auth/session` (never `localStorage`), and authenticates WebSockets using single-use 30-second tickets (`POST /api/v1/ws/ticket`).
- **Service-to-Service Auth & Network Limits**: Internal calls (`control-plane` ↔ `ai-engine` ↔ `workflow-engine`) authenticate via `X-InfraView-Service-Token`; HTTP requests enforce explicit `CORS_ALLOWED_ORIGINS`, WebSocket `CheckOrigin`, 1 MiB body limits, and per-IP rate limiting.
- **OPA, Trivy & Human Approval**: Every plan is evaluated by OPA ([baseline.rego](policies/opa/baseline.rego): denies public S3 ACLs and `0.0.0.0/0` / `::/0` SSH/RDP) and Trivy (`aquasec/trivy:0.58.2`, fail-closed when `TRIVY_ENFORCE=true`). OpenTofu subprocesses receive only allowlisted env vars (stripping DB/master/JWT secrets) and validated `stackID` paths.
- **AI Isolation**: `services/ai-engine` has **zero AWS credentials**, uses strictly read-only Control Plane tools, escapes `<`/`>` delimiters inside `<user_request>` and `<untrusted_inventory_json>`, and can only output a draft `InfraSpec` for human review.

---

## Supported AWS Resources

| Service | Explorer Discovery (`discovery-engine`) | Visual Builder & HCL Compiler (`infrastructure-engine`) |
| :--- | :--- | :--- |
| **VPC** (`aws_vpc`) | Yes | Yes |
| **Subnet** (`aws_subnet`) | Yes (`CONTAINS` from VPC) | Yes (`vpc_id` wiring) |
| **Security Group** (`aws_security_group`) | Yes (`CONTAINS` from VPC) | Yes (`vpc_id` wiring) |
| **Internet Gateway** (`aws_internet_gateway`) | — | Yes (`vpc_id` wiring) |
| **EC2 Instance** (`aws_instance`) | Yes (`CONTAINS`, `SECURED_BY`) | Yes (`subnet_id`, `vpc_security_group_ids`) |
| **Application Load Balancer** (`aws_lb`) | Yes (ELBv2: `CONTAINS`, `SECURED_BY`) | Yes (`subnets`, `security_groups`) |
| **RDS Instance** (`aws_db_instance`) | Yes (`CONTAINS`, `SECURED_BY`) | Yes (`vpc_security_group_ids`) |
| **Lambda Function** (`aws_lambda_function`) | Yes (`ASSUMES_ROLE`, `SECURED_BY`, `CONTAINS`) | Yes (`role` ARN, `vpc_config`) |
| **S3 Bucket** (`aws_s3_bucket`) | Yes | Yes |
| **IAM Role** (`aws_iam_role`) | Yes (`global`) | Yes |

---

## Environment-Variable Reference

See [deployments/local/.env.example](deployments/local/.env.example) for a complete local template.

| Variable | Service(s) | Default / Example | Purpose |
| :--- | :--- | :--- | :--- |
| `DATABASE_URL` | `control-plane` | `postgres://infraview:infraview_dev@localhost:5433/infraview?sslmode=disable` | PostgreSQL DSN (required when `AUTH_MODE != local`) |
| `AUTH_MODE` | `control-plane`, `ai-engine` | `jwt` (set `local` for dev) | Enforces JWT/RBAC (`jwt`) or local dev bypass (`local`) |
| `INFRAVIEW_MASTER_KEY` | `control-plane` | *(min 32 chars)* | AES-256-GCM key for encrypting stored `ExternalId`s |
| `INFRAVIEW_JWT_SECRET` | `control-plane` | *(min 32 chars)* | HMAC-SHA256 signing/verification secret for JWTs |
| `INFRAVIEW_SERVICE_TOKEN` | `control-plane`, `ai-engine`, `workflow-engine` | *(shared secret)* | `X-InfraView-Service-Token` for internal service calls |
| `CORS_ALLOWED_ORIGINS` | `control-plane` | `http://localhost:3000,http://127.0.0.1:3000` | Comma-separated origin allowlist for CORS & WS `CheckOrigin` |
| `RATE_LIMIT_RPM` | `control-plane` | `120` | Per-IP HTTP requests per minute limit |
| `CONTROL_PLANE_PORT` | `control-plane` | `8080` | Control Plane HTTP/WS listen port |
| `OPA_URL` | `control-plane` / `infrastructure-engine` | `http://localhost:8181` | OPA server endpoint |
| `TRIVY_ENFORCE` | `infrastructure-engine` | `true` | Fail closed if Trivy is unavailable (`false` to opt out) |
| `TRIVY_IMAGE` | `infrastructure-engine` | `aquasec/trivy:0.58.2` | Pinned Trivy Docker fallback image |
| `S3_BUCKET_STATE` | `infrastructure-engine` | `infraview-tfstate` | Enables `backend "s3"` HCL generation when set |
| `AI_ENGINE_URL` | `control-plane` | `http://localhost:8082` | Python AI Engine base URL |
| `AI_MODEL` / `OLLAMA_API_BASE` | `ai-engine` | `ollama/llama3.2` / `http://localhost:11434` | LiteLLM model & optional local Ollama endpoint |
| `TEMPORAL_ENABLED` / `TEMPORAL_ADDRESS` | `control-plane`, `workflow-engine` | `false` / `localhost:7233` | Enables Temporal workflow dispatch |
| `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | `control-plane` | `us-east-1` | Local bootstrap IAM credentials allowed to call `sts:AssumeRole` |
| `NEXT_PUBLIC_CONTROL_PLANE_URL` | `apps/web` | `http://localhost:8080` | Control Plane URL used by the browser |

---

## Quick Start (Local Development)

### 1. Start Backing Services
```powershell
cd deployments/local
Copy-Item .env.example .env
docker compose up -d postgres redis opa
```
PostgreSQL 17 starts on **`localhost:5433`** and runs [001_initial_schema.sql](services/control-plane/migrations/001_initial_schema.sql) automatically.

### 2. Configure `.env` & Start Services
Set your local bootstrap IAM credentials in `deployments/local/.env`, then start:

- **Control Plane (`:8080`)**:
  ```powershell
  go run ./services/control-plane/cmd/server
  ```
- **AI Engine (`:8082`)**:
  ```powershell
  cd services\ai-engine
  .\.venv\Scripts\uvicorn.exe app.main:app --port 8082
  ```
- **Visual IDE (`:3000`)**:
  ```powershell
  cd apps\web
  pnpm install
  pnpm dev
  ```
Open **`http://localhost:3000`** (use `localhost`, not your LAN IP, so Next.js HMR and `CORS_ALLOWED_ORIGINS` match).

---

## Testing & Verification Results

Latest verified test results in the workspace:

| Suite | Command | Result |
| :--- | :--- | :--- |
| **Go Static Analysis & Tests** | `go vet` & `go test ./packages/cloud-schema/... ./services/discovery-engine/... ./services/infrastructure-engine/... ./services/control-plane/...` | **PASS** (all packages passed, including RBAC, crypto fail-closed, CORS, WS ticket, traversal & env-strip regression tests) |
| **Temporal Workflows** | `GOWORK=off go test ./...` (in `services/workflow-engine`) | **PASS** (5/5 `WorkflowTestSuite` tests) |
| **Python AI Engine & Red-Team** | `.\.venv\Scripts\python.exe -m unittest discover -s tests -v` (in `services/ai-engine`) | **16 passed, 1 skipped** (`TestLiveOllamaRedTeam` timed out on `localhost:11434` during the integrated run and fell back cleanly; passed standalone in `8.569s`) |
| **Frontend Lint & Build** | `pnpm lint` & `pnpm build` (in `apps/web`) | **PASS** (0 ESLint errors, TypeScript & Next.js production build exited `0`) |
| **Terraform & Trivy** | `tofu validate` & `trivy config --severity HIGH,CRITICAL` (`infrastructure/terraform`) | **PASS** (`Success! The configuration is valid.`; **0 misconfigurations** across all 5 targets) |
| **OPA Policies** | `opa check /policies` (`policies/opa`) | **PASS** (exited `0`) |

---

## Known Limitations & Development Roadmap

### Known Limitations
- **IdP / SSO Login UI**: `/api/auth/session` sets an `HttpOnly` cookie from a signed JWT, but an interactive Cognito/OIDC login page is not yet wired.
- **AWS Cost Explorer Per-Request Fee**: `ce:GetCostAndUsage` is billed by AWS at **$0.01 per API request** (no AWS Free Tier); avoid polling the Intelligence Cost card repeatedly.
- **Temporal Execution**: `services/workflow-engine` is implemented and unit-tested with `WorkflowTestSuite`, while local runs default to `TEMPORAL_ENABLED=false` (direct execution) unless `temporalio/temporal:latest` is pulled and started.
- **Container Image Scans**: `Dockerfile.*` base images are `@sha256`-pinned, though live `docker build` + `trivy image` CVE scans and live staging `tofu apply` of `infrastructure/terraform/` have not been executed.
- **Single-Tenant Workspace**: Connected AWS accounts share one PostgreSQL workspace without `tenant_id` row-level isolation.

### Roadmap
- **Completed (Milestones 0–6)**: Monorepo & Docker stack, STS cross-account discovery, React Flow/ELK Explorer with Grouped VPC Zones, Visual Builder + OpenTofu + OPA + Trivy, LangGraph AI Cloud Engineer, CloudWatch/Cost/CloudTrail/Drift Intelligence, Temporal worker, ECS/WAFv2 Terraform, and Milestone 6 security hardening.
- **Next**: OIDC/Cognito login UI, AWS Secrets Manager injection in ECS task definitions, CI container image CVE scanning, and multi-tenant `tenant_id` scoping.

---

## Architecture Decision Records (ADRs)

| ADR | Decision | Trade-Offs |
| :--- | :--- | :--- |
| [ADR-0001](docs/decisions/0001-cross-account-sts-access.md) | Cross-account AWS STS `AssumeRole` + `ExternalId` | Zero static target keys; requires CloudFormation role onboarding per account |
| [ADR-0002](docs/decisions/0002-temporal-deployment-workflows.md) | Temporal for durable deployment & sync workflows | Survives restarts/long RDS applies; adds Temporal server dependency in production |
| [ADR-0003](docs/decisions/0003-opentofu-and-opa-policy-gates.md) | OpenTofu + OPA + Trivy before human approval | Deterministic IaC & policy gates; requires `tofu` + OPA/Trivy runtime |
| [ADR-0004](docs/decisions/0004-go-control-plane-and-python-ai-split.md) | Go Control Plane + isolated Python LangGraph AI service | Strong concurrency + native LLM ecosystem + AI isolation; two runtimes to maintain |
| [ADR-0005](docs/decisions/0005-react-flow-and-elk-visual-ide.md) | Next.js + React Flow + ELK.js + Monaco Editor | Interactive topology & editing; 500-node query cap for smooth rendering |
| [ADR-0006](docs/decisions/0006-infraspec-intermediate-representation.md) | `InfraSpec` IR & PostgreSQL JSONB/edges graph | Eliminates LLM/UI HCL syntax bugs & extra graph DB; deep multi-hop queries use SQL CTEs |
