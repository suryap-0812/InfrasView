export type OwnershipState = 'discovered' | 'managed' | 'external' | 'drifted';

export interface AWSAccount {
  id: string;
  aws_account_id: string;
  alias: string;
  read_role_arn: string;
  write_role_arn?: string;
  enabled_regions: string[];
  status: 'pending' | 'connected' | 'degraded' | 'disconnected';
  last_error?: string;
  last_validated_at?: string;
  last_synced_at?: string;
  created_at: string;
}

export interface CloudResource {
  id: string;
  account_id: string;
  region: string;
  service: string;
  resource_type: string;
  native_id: string;
  arn?: string;
  name: string;
  ownership_state: OwnershipState;
  status: string;
  attributes: Record<string, unknown>;
  tags: Record<string, string>;
  config_hash: string;
  last_synced_at: string;
}

export interface CloudEdge {
  id: string;
  account_id: string;
  source_id: string;
  target_id: string;
  edge_type:
    | 'CONTAINS'
    | 'ATTACHED_TO'
    | 'SECURED_BY'
    | 'ROUTES_TO'
    | 'ASSUMES_ROLE'
    | 'EXPOSES'
    | 'CONNECTS_TO';
  metadata?: Record<string, unknown>;
  last_seen_at: string;
}

export interface ResourceDetail extends CloudResource {
  edges: CloudEdge[];
}

export interface GraphPayload {
  nodes: CloudResource[];
  edges: CloudEdge[];
}

export type BuilderResourceType =
  | 'aws_vpc'
  | 'aws_subnet'
  | 'aws_security_group'
  | 'aws_instance'
  | 'aws_s3_bucket'
  | 'aws_db_instance';

export interface InfraSpec {
  spec_version: string;
  stack_id?: string;
  name: string;
  account_id: string;
  region: string;
  nodes: {
    id: string;
    type: BuilderResourceType;
    label: string;
    config: Record<string, unknown>;
    ui?: { x: number; y: number };
  }[];
  edges: {
    from: string;
    to: string;
    type: string;
  }[];
}

export interface StackRecord {
  id: string;
  account_id: string;
  name: string;
  region: string;
  spec: InfraSpec;
  status: string;
}

export interface DeploymentRecord {
  id: string;
  stack_id: string;
  temporal_workflow_id: string;
  action: string;
  status: string;
  plan_summary: {
    hcl?: string;
    binary_found?: boolean;
    output?: string;
  };
  opa_report: {
    passed?: boolean;
    violations?: string[];
    engine?: string;
  };
  approved_by?: string;
  error_message?: string;
  created_at: string;
}

export interface AIFinding {
  severity: 'critical' | 'high' | 'medium' | 'low' | 'info';
  title: string;
  resource_id?: string;
  recommendation: string;
}

export interface AIChatResponse {
  agent: string;
  intent: string;
  reply: string;
  findings: AIFinding[];
  draft_spec?: InfraSpec | null;
  used_llm: boolean;
}
