-- InfraView Initial Control Plane Schema
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 1. Connected AWS Accounts (never stores static IAM access keys)
CREATE TABLE IF NOT EXISTS aws_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aws_account_id VARCHAR(12) NOT NULL UNIQUE,
    alias VARCHAR(128) NOT NULL,
    read_role_arn TEXT NOT NULL,
    write_role_arn TEXT,
    external_id_hash TEXT NOT NULL,
    external_id_encrypted TEXT NOT NULL,
    enabled_regions TEXT[] NOT NULL DEFAULT ARRAY['us-east-1'],
    status VARCHAR(32) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'connected', 'degraded', 'disconnected')),
    last_error TEXT,
    last_validated_at TIMESTAMPTZ,
    last_synced_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Desired-State Stacks (Visual Builder / AI InfraSpec)
CREATE TABLE IF NOT EXISTS stacks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES aws_accounts(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    region VARCHAR(32) NOT NULL,
    spec_version VARCHAR(16) NOT NULL DEFAULT '1.0',
    spec JSONB NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'planned', 'deployed', 'drifted', 'failed', 'destroyed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (account_id, name)
);

-- 3. Normalized AWS Resource Inventory (Actual State)
CREATE TABLE IF NOT EXISTS resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES aws_accounts(id) ON DELETE CASCADE,
    region VARCHAR(32) NOT NULL,
    service VARCHAR(64) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    native_id TEXT NOT NULL,
    arn TEXT,
    name VARCHAR(256),
    ownership_state VARCHAR(32) NOT NULL DEFAULT 'discovered'
        CHECK (ownership_state IN ('discovered', 'managed', 'external', 'drifted')),
    managed_stack_id UUID REFERENCES stacks(id) ON DELETE SET NULL,
    status VARCHAR(64) NOT NULL DEFAULT 'unknown',
    attributes JSONB NOT NULL DEFAULT '{}'::jsonb,
    tags JSONB NOT NULL DEFAULT '{}'::jsonb,
    config_hash VARCHAR(64) NOT NULL,
    last_synced_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (account_id, region, resource_type, native_id)
);

CREATE INDEX IF NOT EXISTS idx_resources_account_region ON resources(account_id, region) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_resources_service ON resources(service) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_resources_ownership ON resources(ownership_state) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_resources_attributes_gin ON resources USING GIN (attributes);

-- 4. Infrastructure Graph Edges (Relational Graph in PostgreSQL)
CREATE TABLE IF NOT EXISTS resource_edges (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES aws_accounts(id) ON DELETE CASCADE,
    source_id UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    target_id UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    edge_type VARCHAR(64) NOT NULL
        CHECK (edge_type IN (
            'CONTAINS',
            'ATTACHED_TO',
            'SECURED_BY',
            'ROUTES_TO',
            'ASSUMES_ROLE',
            'EXPOSES',
            'CONNECTS_TO'
        )),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (source_id, target_id, edge_type)
);

CREATE INDEX IF NOT EXISTS idx_edges_account ON resource_edges(account_id);
CREATE INDEX IF NOT EXISTS idx_edges_source ON resource_edges(source_id);
CREATE INDEX IF NOT EXISTS idx_edges_target ON resource_edges(target_id);

-- 5. Execution & Approval Pipeline Runs
CREATE TABLE IF NOT EXISTS deployments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stack_id UUID NOT NULL REFERENCES stacks(id) ON DELETE CASCADE,
    temporal_workflow_id VARCHAR(256) NOT NULL,
    temporal_run_id VARCHAR(256),
    action VARCHAR(32) NOT NULL CHECK (action IN ('plan', 'apply', 'destroy')),
    status VARCHAR(32) NOT NULL DEFAULT 'planning'
        CHECK (status IN (
            'planning',
            'policy_failed',
            'awaiting_approval',
            'approved',
            'rejected',
            'applying',
            'verifying',
            'succeeded',
            'failed'
        )),
    hcl_s3_key TEXT,
    plan_json_s3_key TEXT,
    plan_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    opa_report JSONB NOT NULL DEFAULT '{}'::jsonb,
    trivy_report JSONB NOT NULL DEFAULT '{}'::jsonb,
    approved_by VARCHAR(128),
    approved_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_deployments_stack ON deployments(stack_id, created_at DESC);

-- 6. Immutable Append-Only Audit Log
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    correlation_id VARCHAR(128) NOT NULL,
    actor_type VARCHAR(32) NOT NULL CHECK (actor_type IN ('user', 'ai_agent', 'workflow', 'system')),
    actor_id VARCHAR(128) NOT NULL,
    action VARCHAR(128) NOT NULL,
    target_type VARCHAR(64),
    target_id TEXT,
    decision VARCHAR(32) NOT NULL CHECK (decision IN ('allowed', 'denied', 'pending')),
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON audit_logs(actor_type, actor_id);
