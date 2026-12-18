# ADR-0004: Go Control Plane & Independent Python AI Service

- **Status**: Accepted
- **Date**: 2026-12-18

## Context
InfrasView requires:
1. A high-concurrency, strongly-typed Control Plane handling AWS SDK v2 APIs, STS credential lifecycles, PostgreSQL transactions, WebSocket fan-out, and OpenTofu subprocess orchestration.
2. An AI Cloud Engineer built with modern LLM orchestration (LangGraph, Pydantic, LiteLLM, Ollama).

## Decision
- Use **Go** (`chi`, `pgx`, `aws-sdk-go-v2`, `gorilla/websocket`) for `control-plane`, `discovery-engine`, `infrastructure-engine`, and `workflow-engine`.
- Isolate AI capabilities in an independent **Python** service (`services/ai-engine` using FastAPI, LangGraph, Pydantic, and LiteLLM) communicating over HTTP (`X-InfraView-Service-Token`) using strictly read-only Control Plane endpoints.

## Trade-Offs
- **Pros**:
  - Go gives single-binary deployment, fast startup, strong concurrency for multi-region AWS scanning, and first-class Temporal SDK + AWS SDK v2 support.
  - Python gives native access to the LangGraph/LiteLLM ecosystem without polluting Go services with Python runtime dependencies.
  - Process-level isolation guarantees the AI service **never** holds AWS credentials or shell/OpenTofu access.
- **Cons**:
  - Requires maintaining two language runtimes (`Go` and `Python` via `uv`) and keeping `InfraSpec` schemas synchronized between Go (`packages/cloud-schema/infraspec.go`) and Python (`services/ai-engine/app/schemas.py`).
