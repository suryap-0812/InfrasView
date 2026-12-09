# InfraView — Visual AWS Cloud Control Plane

An AI-powered, visual AWS Cloud Control Plane inspired by n8n's workflow editor.

## Local Infrastructure Setup (Milestone 0)

Start PostgreSQL, Redis, MinIO (local S3), Temporal, and OPA:

```powershell
cd deployments/local
Copy-Item .env.example .env
docker compose up -d
docker compose ps
```

### Local Endpoints
- **PostgreSQL 17**: `localhost:5433` (db: `infraview`, user: `infraview`)
- **Redis**: `localhost:6379`
- **Temporal (gRPC / Web UI)**: `localhost:7233` / `http://localhost:8233`
- **OPA Server**: `http://localhost:8181`
