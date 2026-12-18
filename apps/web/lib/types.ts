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
  | 'aws_internet_gateway'
  | 'aws_security_group'
  | 'aws_lb'
  | 'aws_instance'
  | 'aws_lambda_function'
  | 'aws_s3_bucket'
  | 'aws_db_instance'
  | 'aws_iam_role';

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
  trivy_report?: {
    passed?: boolean;
    engine?: string;
    findings_count?: number;
    findings?: Array<{
      id: string;
      severity: string;
      title: string;
      resolution?: string;
    }>;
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

export interface ResourceMetricPoint {
  timestamp: string;
  value: number;
  unit?: string;
}

export interface ResourceMetricSeries {
  name: string;
  label?: string;
  unit?: string;
  stat?: string;
  latest?: number;
  points: ResourceMetricPoint[];
}

export interface ResourceMetricsResponse {
  resource_id: string;
  native_id?: string;
  service?: string;
  window?: string;
  series?: ResourceMetricSeries[];
  metrics?: ResourceMetricSeries[];
  note?: string;
}

export interface CloudTrailEvent {
  event_id?: string;
  event_name: string;
  event_time: string;
  username?: string;
  event_source?: string;
  source_ip?: string;
  read_only?: boolean;
  error_code?: string;
}

export interface ResourceHistoryResponse {
  resource_id: string;
  events: CloudTrailEvent[];
  note?: string;
}

export interface CostServiceItem {
  service: string;
  amount: number;
  unit?: string;
}

export interface CostDayItem {
  date: string;
  amount: number;
  unit?: string;
}

export interface AccountCostResponse {
  account_id: string;
  currency?: string;
  total_cost?: number;
  period_start?: string;
  period_end?: string;
  by_service?: CostServiceItem[];
  daily?: CostDayItem[];
  note?: string;
}

export interface IntelligenceFinding {
  id?: string;
  category: 'security' | 'unused' | 'drift' | string;
  severity: 'critical' | 'high' | 'medium' | 'low' | 'info';
  title: string;
  description?: string;
  recommendation?: string;
  resource_id?: string;
  resource_name?: string;
  region?: string;
  detected_at?: string;
}

export interface IntelligenceFindingsResponse {
  findings: IntelligenceFinding[];
  summary?: {
    total?: number;
    security?: number;
    unused?: number;
    drift?: number;
  };
}

export interface AuditLogEntry {
  id: string;
  correlation_id: string;
  actor_type: string;
  actor_id: string;
  action: string;
  target_type?: string;
  target_id?: string;
  decision: string;
  details?: Record<string, unknown>;
  created_at: string;
}

export interface DriftChange {
  resource?: string;
  address?: string;
  action?: string;
  detail?: string;
}

export interface DriftResult {
  stack_id: string;
  stack_name?: string;
  drifted: boolean;
  status?: string;
  changes?: DriftChange[];
  output?: string;
  checked_at?: string;
}
