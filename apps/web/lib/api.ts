import type {
  AIChatResponse,
  AWSAccount,
  DeploymentRecord,
  GraphPayload,
  InfraSpec,
  ResourceDetail,
  StackRecord,
} from './types';

export const API_BASE =
  process.env.NEXT_PUBLIC_CONTROL_PLANE_URL || 'http://localhost:8080';

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(body.error || `Request failed (${res.status})`);
  }
  return body as T;
}

export const api = {
  generateExternalId: () =>
    request<{ external_id: string }>('/api/v1/accounts/external-id', {
      method: 'POST',
    }),

  listAccounts: () =>
    request<{ accounts: AWSAccount[] }>('/api/v1/accounts'),

  connectAccount: (payload: {
    alias: string;
    read_role_arn: string;
    write_role_arn?: string;
    external_id: string;
    enabled_regions: string[];
  }) =>
    request<AWSAccount>('/api/v1/accounts', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  deleteAccount: (id: string) =>
    request<{ status: string }>(`/api/v1/accounts/${id}`, {
      method: 'DELETE',
    }),

  updateAccountWriteRole: (id: string, writeRoleArn: string) =>
    request<AWSAccount>(`/api/v1/accounts/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ write_role_arn: writeRoleArn }),
    }),

  syncAccount: (id: string) =>
    request<{
      account_id: string;
      stats: { resources_upserted: number; resources_deleted: number; edges_upserted: number };
      warnings?: string[];
      synced_at: string;
    }>(`/api/v1/accounts/${id}/sync`, { method: 'POST' }),

  getGraph: (params: { accountId?: string; region?: string }) => {
    const sp = new URLSearchParams();
    if (params.accountId) sp.set('account_id', params.accountId);
    if (params.region) sp.set('region', params.region);
    const qs = sp.toString();
    return request<GraphPayload>(`/api/v1/graph${qs ? `?${qs}` : ''}`);
  },

  getResource: (id: string) =>
    request<ResourceDetail>(`/api/v1/resources/${id}`),

  compileSpec: (spec: InfraSpec) =>
    request<{ hcl: string }>('/api/v1/stacks/compile', {
      method: 'POST',
      body: JSON.stringify(spec),
    }),

  saveStack: (accountId: string, spec: InfraSpec) =>
    request<StackRecord>('/api/v1/stacks', {
      method: 'POST',
      body: JSON.stringify({ account_id: accountId, spec }),
    }),

  planStack: (stackId: string) =>
    request<DeploymentRecord>(`/api/v1/stacks/${stackId}/plan`, {
      method: 'POST',
    }),

  approveDeployment: (deploymentId: string) =>
    request<DeploymentRecord>(`/api/v1/deployments/${deploymentId}/approve`, {
      method: 'POST',
    }),

  rejectDeployment: (deploymentId: string) =>
    request<DeploymentRecord>(`/api/v1/deployments/${deploymentId}/reject`, {
      method: 'POST',
    }),

  aiChat: (payload: { account_id?: string; region?: string; message: string }) =>
    request<AIChatResponse>('/api/v1/ai/chat', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};
