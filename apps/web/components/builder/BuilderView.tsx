'use client';

import { useCallback, useMemo, useState } from 'react';
import {
  addEdge,
  Background,
  BackgroundVariant,
  Controls,
  Handle,
  MarkerType,
  Position,
  ReactFlow,
  useEdgesState,
  useNodesState,
  type Connection,
  type Edge,
  type Node,
  type NodeProps,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import Editor from '@monaco-editor/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  CheckCircle2,
  Code2,
  Cpu,
  Database,
  Globe,
  HardDrive,
  KeyRound,
  Layers,
  Loader2,
  Network,
  Play,
  Plus,
  Shield,
  ShieldAlert,
  ShieldCheck,
  Sliders,
  Trash2,
  XCircle,
  Zap,
} from 'lucide-react';
import { api } from '@/lib/api';
import { getServiceVisual } from '@/components/icons/AwsServiceIcons';
import type { BuilderResourceType, DeploymentRecord, InfraSpec } from '@/lib/types';
import { useExplorerStore } from '@/store/useExplorerStore';

interface PaletteItem {
  type: BuilderResourceType;
  label: string;
  defaultConfig: Record<string, unknown>;
  Icon: typeof Cpu;
  accent: string;
}

const PALETTE: PaletteItem[] = [
  {
    type: 'aws_vpc',
    label: 'VPC',
    defaultConfig: { cidr_block: '10.0.0.0/16', enable_dns_hostnames: true },
    Icon: Network,
    accent: 'border-l-sky-500 text-sky-400',
  },
  {
    type: 'aws_subnet',
    label: 'Subnet',
    defaultConfig: { cidr_block: '10.0.1.0/24', map_public_ip_on_launch: false },
    Icon: Network,
    accent: 'border-l-blue-500 text-blue-400',
  },
  {
    type: 'aws_internet_gateway',
    label: 'Internet Gateway',
    defaultConfig: { name: 'main-igw' },
    Icon: Globe,
    accent: 'border-l-sky-400 text-sky-300',
  },
  {
    type: 'aws_security_group',
    label: 'Security Group',
    defaultConfig: { name: 'app-sg', ingress_port: 443, ingress_cidr: '10.0.0.0/16' },
    Icon: Shield,
    accent: 'border-l-cyan-500 text-cyan-400',
  },
  {
    type: 'aws_lb',
    label: 'Application LB',
    defaultConfig: { name: 'app-alb', internal: false, load_balancer_type: 'application' },
    Icon: Layers,
    accent: 'border-l-purple-500 text-purple-400',
  },
  {
    type: 'aws_instance',
    label: 'EC2 Instance',
    defaultConfig: { instance_type: 't3.micro', ami: 'ami-0c55b159cbfafe1f0' },
    Icon: Cpu,
    accent: 'border-l-amber-500 text-amber-400',
  },
  {
    type: 'aws_lambda_function',
    label: 'Lambda Function',
    defaultConfig: {
      function_name: 'api-handler',
      runtime: 'python3.12',
      handler: 'index.handler',
      memory_size: 256,
    },
    Icon: Zap,
    accent: 'border-l-orange-500 text-orange-400',
  },
  {
    type: 'aws_s3_bucket',
    label: 'S3 Bucket',
    defaultConfig: { bucket: 'infraview-demo-bucket-001' },
    Icon: HardDrive,
    accent: 'border-l-emerald-500 text-emerald-400',
  },
  {
    type: 'aws_db_instance',
    label: 'RDS Postgres',
    defaultConfig: {
      engine: 'postgres',
      engine_version: '16',
      instance_class: 'db.t4g.micro',
      allocated_storage: 20,
      storage_encrypted: true,
    },
    Icon: Database,
    accent: 'border-l-indigo-500 text-indigo-400',
  },
  {
    type: 'aws_iam_role',
    label: 'IAM Role',
    defaultConfig: { name: 'app-execution-role', service_principal: 'lambda.amazonaws.com' },
    Icon: KeyRound,
    accent: 'border-l-rose-500 text-rose-400',
  },
];

interface BuilderNodeData extends Record<string, unknown> {
  resourceType: BuilderResourceType;
  label: string;
  config: Record<string, unknown>;
}

function BuilderNode({ data, selected }: NodeProps) {
  const d = data as BuilderNodeData;
  const svc = d.resourceType.replace('aws_', '').split('_')[0];
  const visual = getServiceVisual(
    svc === 'db'
      ? 'rds'
      : svc === 'security' || svc === 'internet'
        ? 'vpc'
        : svc === 'lb'
          ? 'elb'
          : svc,
    d.resourceType
  );

  return (
    <div
      className={`group w-[232px] rounded-lg border border-l-[3px] bg-[#162032] px-3 py-2.5 shadow-lg transition-[border-color,box-shadow,background-color] duration-150 ${
        visual.borderLeft
      } ${selected ? 'border-[#FF9900] bg-[#1A273D] ring-2 ring-[#FF9900]/30' : 'border-[#24344D] hover:border-[#364E73]'}`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-2 !w-2 !border-[#0F172A] !bg-sky-400 !opacity-40 transition-opacity duration-150 group-hover:!opacity-100"
      />
      <div className="flex items-center gap-2.5">
        <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-[#24344D] bg-[#0F172A]">
          {visual.icon({ className: 'h-4 w-4' })}
        </div>
        <div className="min-w-0">
          <div className="truncate text-xs font-semibold text-slate-100">{d.label}</div>
          <div className="truncate font-mono text-[11px] text-slate-400">{d.resourceType}</div>
        </div>
      </div>
      <Handle
        type="source"
        position={Position.Right}
        className="!h-2 !w-2 !border-[#0F172A] !bg-sky-400 !opacity-40 transition-opacity duration-150 group-hover:!opacity-100"
      />
    </div>
  );
}

const builderNodeTypes = { builderNode: BuilderNode };

export function BuilderView() {
  const queryClient = useQueryClient();
  const { activeAccountId, activeRegion, pendingBuilderSpec } =
    useExplorerStore();
  const { data: accountsData } = useQuery({
    queryKey: ['accounts'],
    queryFn: api.listAccounts,
  });
  const account =
    accountsData?.accounts.find((a) => a.id === activeAccountId) || accountsData?.accounts[0];
  const [writeRoleInput, setWriteRoleInput] = useState('');

  const [stackName, setStackName] = useState(
    () => pendingBuilderSpec?.name || 'infraview-app-stack'
  );
  const [nodes, setNodes, onNodesChange] = useNodesState<Node>(
    pendingBuilderSpec
      ? pendingBuilderSpec.nodes.map((n, i) => ({
          id: n.id,
          type: 'builderNode',
          position: n.ui || { x: 100 + i * 240, y: 140 },
          data: {
            resourceType: n.type,
            label: n.label,
            config: n.config || {},
          },
        }))
      : [
          {
            id: 'sg_web',
            type: 'builderNode',
            position: { x: 80, y: 120 },
            data: {
              resourceType: 'aws_security_group',
              label: 'Web Security Group',
              config: { name: 'web-sg', ingress_port: 443, ingress_cidr: '10.0.0.0/16' },
            },
          },
          {
            id: 'vpc_main',
            type: 'builderNode',
            position: { x: 380, y: 120 },
            data: {
              resourceType: 'aws_vpc',
              label: 'Main VPC',
              config: { cidr_block: '10.0.0.0/16', enable_dns_hostnames: true },
            },
          },
        ]
  );
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>(
    pendingBuilderSpec
      ? (pendingBuilderSpec.edges || []).map((e, i) => ({
          id: `ai-edge-${i}`,
          source: e.from,
          target: e.to,
          label: e.type || 'DEPLOYED_IN',
          labelStyle: { fill: '#a1a1aa', fontSize: 11, fontWeight: 500 },
          labelBgStyle: { fill: '#09090b', fillOpacity: 0.85 },
          markerEnd: { type: MarkerType.ArrowClosed, color: '#38bdf8' },
          style: { stroke: '#38bdf8', strokeWidth: 1.5 },
        }))
      : [
          {
            id: 'e-sg-vpc',
            source: 'sg_web',
            target: 'vpc_main',
            label: 'DEPLOYED_IN',
            labelStyle: { fill: '#a1a1aa', fontSize: 11, fontWeight: 500 },
            labelBgStyle: { fill: '#09090b', fillOpacity: 0.85 },
            markerEnd: { type: MarkerType.ArrowClosed, color: '#38bdf8' },
            style: { stroke: '#38bdf8', strokeWidth: 1.5 },
          },
        ]
  );

  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(
    () => pendingBuilderSpec?.nodes[0]?.id || 'vpc_main'
  );
  const [tab, setTab] = useState<'props' | 'hcl' | 'deploy'>('props');
  const [compiledHcl, setCompiledHcl] = useState<string>('');
  const [deployment, setDeployment] = useState<DeploymentRecord | null>(null);

  const selectedNode = useMemo(
    () => nodes.find((n) => n.id === selectedNodeId) || null,
    [nodes, selectedNodeId]
  );

  const buildSpec = useCallback((): InfraSpec => {
    return {
      spec_version: '1.0',
      name: stackName || 'infraview-stack',
      account_id: account?.aws_account_id || '000000000000',
      region:
        activeRegion && activeRegion !== 'global'
          ? activeRegion
          : account?.enabled_regions?.[0] || 'us-east-1',
      nodes: nodes.map((n) => {
        const d = n.data as BuilderNodeData;
        return {
          id: n.id,
          type: d.resourceType,
          label: d.label,
          config: d.config,
          ui: { x: Math.round(n.position.x), y: Math.round(n.position.y) },
        };
      }),
      edges: edges.map((e) => ({
        from: e.source,
        to: e.target,
        type: String(e.label || 'DEPLOYED_IN'),
      })),
    };
  }, [stackName, account, activeRegion, nodes, edges]);

  const compileMutation = useMutation({
    mutationFn: () => api.compileSpec(buildSpec()),
    onSuccess: (res) => {
      setCompiledHcl(res.hcl);
      setTab('hcl');
    },
  });

  const planMutation = useMutation({
    mutationFn: async () => {
      if (!account) throw new Error('Connect an AWS account first.');
      const saved = await api.saveStack(account.id, buildSpec());
      return api.planStack(saved.id);
    },
    onSuccess: (dep) => {
      setDeployment(dep);
      if (dep.plan_summary?.hcl) setCompiledHcl(dep.plan_summary.hcl);
      setTab('deploy');
    },
  });

  const approveMutation = useMutation({
    mutationFn: (id: string) => api.approveDeployment(id),
    onSuccess: (dep) => setDeployment(dep),
  });

  const rejectMutation = useMutation({
    mutationFn: (id: string) => api.rejectDeployment(id),
    onSuccess: (dep) => setDeployment(dep),
  });

  const writeRoleMutation = useMutation({
    mutationFn: () => api.updateAccountWriteRole(account!.id, writeRoleInput.trim()),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['accounts'] });
      setWriteRoleInput('');
    },
  });

  const onConnect = useCallback(
    (conn: Connection) => {
      setEdges((eds) =>
        addEdge(
          {
            ...conn,
            label: 'CONNECTS_TO',
            markerEnd: { type: MarkerType.ArrowClosed, color: '#38bdf8' },
            style: { stroke: '#38bdf8', strokeWidth: 1.5 },
          },
          eds
        )
      );
    },
    [setEdges]
  );

  const addNodeFromPalette = (item: PaletteItem, pos?: { x: number; y: number }) => {
    const idx = nodes.length + 1;
    const prefix = item.type.replace('aws_', '');
    const id = `${prefix}_${idx}`;
    setNodes((nds) => [
      ...nds,
      {
        id,
        type: 'builderNode',
        position: pos || { x: 140 + (idx % 3) * 240, y: 80 + Math.floor(idx / 3) * 120 },
        data: {
          resourceType: item.type,
          label: `${item.label} ${idx}`,
          config: { ...item.defaultConfig },
        },
      },
    ]);
    setSelectedNodeId(id);
  };

  const updateSelectedConfig = (key: string, val: unknown) => {
    if (!selectedNode) return;
    setNodes((nds) =>
      nds.map((n) => {
        if (n.id !== selectedNode.id) return n;
        const d = n.data as BuilderNodeData;
        return { ...n, data: { ...d, config: { ...d.config, [key]: val } } };
      })
    );
  };

  const updateSelectedLabel = (label: string) => {
    if (!selectedNode) return;
    setNodes((nds) =>
      nds.map((n) => {
        if (n.id !== selectedNode.id) return n;
        const d = n.data as BuilderNodeData;
        return { ...n, data: { ...d, label } };
      })
    );
  };

  const removeSelectedNode = () => {
    if (!selectedNode) return;
    setNodes((nds) => nds.filter((n) => n.id !== selectedNode.id));
    setEdges((eds) =>
      eds.filter((e) => e.source !== selectedNode.id && e.target !== selectedNode.id)
    );
    setSelectedNodeId(null);
  };

  return (
    <div className="flex h-full w-full overflow-hidden bg-[#0B111B]">
      {/* Left Component Palette */}
      <aside className="flex w-60 shrink-0 flex-col border-r border-[#1E2D42] bg-[#0F172A] p-3">
        <div className="mb-3">
          <label className="mb-1 block text-[11px] font-medium text-slate-400">Stack Name</label>
          <input
            value={stackName}
            onChange={(e) => setStackName(e.target.value)}
            className="h-8 w-full rounded-md border border-[#24344D] bg-[#131C2B] px-2.5 font-mono text-xs text-slate-100 outline-none focus:border-[#FF9900]"
          />
        </div>
        <div className="mb-2 text-[11px] font-semibold uppercase tracking-wider text-zinc-500">
          AWS Components
        </div>
        <div className="space-y-1.5 overflow-y-auto">
          {PALETTE.map((item) => {
            const Icon = item.Icon;
            return (
              <button
                key={item.type}
                onClick={() => addNodeFromPalette(item)}
                className="ui-press ui-hover-surface flex w-full items-center justify-between rounded-md border border-zinc-800 bg-zinc-900/70 px-2.5 py-2 text-left text-xs text-zinc-200 hover:bg-zinc-900"
              >
                <span className="flex items-center gap-2">
                  <Icon className={`h-4 w-4 ${item.accent.split(' ')[1]}`} />
                  <span>{item.label}</span>
                </span>
                <Plus className="h-3.5 w-3.5 text-zinc-500" />
              </button>
            );
          })}
        </div>
        <div className="mt-auto space-y-2 border-t border-zinc-800 pt-3">
          <button
            onClick={() => compileMutation.mutate()}
            disabled={compileMutation.isPending}
            className="ui-press flex h-8 w-full items-center justify-center gap-1.5 rounded-md border border-zinc-700 bg-zinc-900 text-xs font-medium text-zinc-200 hover:bg-zinc-800"
          >
            <Code2 className="h-3.5 w-3.5" />
            Compile HCL
          </button>
          <button
            onClick={() => planMutation.mutate()}
            disabled={planMutation.isPending}
            className="ui-press flex h-8 w-full items-center justify-center gap-1.5 rounded-md bg-[#FF9900] text-xs font-semibold text-slate-950 hover:bg-[#FFB033] disabled:opacity-50"
          >
            {planMutation.isPending ? (
              <Loader2 className="h-3.5 w-3.5 animate-spin" />
            ) : (
              <Play className="h-3.5 w-3.5" />
            )}
            Plan & OPA Check
          </button>
        </div>
      </aside>

      {/* Center Builder Canvas */}
      <div className="min-w-0 flex-1">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          nodeTypes={builderNodeTypes}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          onNodeClick={(_, n) => {
            setSelectedNodeId(n.id);
            setTab('props');
          }}
          fitView
        >
          <Background variant={BackgroundVariant.Dots} gap={20} size={1} color="#27272a" />
          <Controls className="!border-zinc-800 !bg-zinc-900" />
        </ReactFlow>
      </div>

      {/* Right Properties / HCL / Deploy Drawer */}
      <aside className="flex w-[420px] shrink-0 flex-col border-l border-[#1E2D42] bg-[#0F172A]">
        <div className="flex border-b border-[#1E2D42]">
          {[
            { id: 'props', label: 'Properties', Icon: Sliders },
            { id: 'hcl', label: 'HCL (Monaco)', Icon: Code2 },
            { id: 'deploy', label: 'Plan & OPA', Icon: Shield },
          ].map(({ id, label, Icon }) => (
            <button
              key={id}
              onClick={() => setTab(id as 'props' | 'hcl' | 'deploy')}
              className={`ui-press flex flex-1 items-center justify-center gap-1.5 py-2.5 text-xs font-medium transition-[color,border-color,transform] duration-150 ${
                tab === id
                  ? 'border-b-2 border-blue-500 text-blue-400'
                  : 'text-zinc-400 hover:text-zinc-200'
              }`}
            >
              <Icon className="h-3.5 w-3.5" />
              {label}
            </button>
          ))}
        </div>

        <div className="flex-1 overflow-y-auto p-4 text-xs">
          {tab === 'props' && (
            <div>
              {!selectedNode ? (
                <p className="text-zinc-500">Select a node on the canvas to configure it.</p>
              ) : (
                <div className="space-y-4">
                  <div className="flex items-center justify-between">
                    <span className="font-mono text-[11px] text-zinc-400">{selectedNode.id}</span>
                    <button
                      onClick={removeSelectedNode}
                      className="ui-press flex items-center gap-1 rounded px-2 py-1 text-[11px] text-rose-400 hover:bg-rose-950/50"
                    >
                      <Trash2 className="h-3 w-3" /> Delete
                    </button>
                  </div>
                  <div>
                    <label className="mb-1 block text-zinc-400">Label</label>
                    <input
                      value={(selectedNode.data as BuilderNodeData).label}
                      onChange={(e) => updateSelectedLabel(e.target.value)}
                      className="h-8 w-full rounded border border-zinc-800 bg-zinc-900 px-2.5 text-zinc-100 outline-none focus:border-blue-500"
                    />
                  </div>
                  <div className="space-y-2.5">
                    <div className="font-semibold text-zinc-300">Configuration</div>
                    {Object.entries((selectedNode.data as BuilderNodeData).config).map(
                      ([k, v]) => (
                        <div key={k}>
                          <label className="mb-1 block font-mono text-[11px] text-zinc-400">
                            {k}
                          </label>
                          {typeof v === 'boolean' ? (
                            <button
                              type="button"
                              role="switch"
                              aria-checked={v}
                              onClick={() => updateSelectedConfig(k, !v)}
                              className={`ui-press flex items-center gap-2.5 rounded-md border px-2.5 py-1.5 text-xs transition-[background-color,border-color] duration-150 ${
                                v
                                  ? 'border-blue-500/40 bg-blue-950/30 text-blue-200'
                                  : 'border-zinc-800 bg-zinc-900 text-zinc-400'
                              }`}
                            >
                              <span
                                className={`relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors duration-150 ${
                                  v ? 'bg-blue-600' : 'bg-zinc-700'
                                }`}
                              >
                                <span
                                  className={`inline-block h-3 w-3 rounded-full bg-white transition-transform duration-150 ease-[var(--ease-out)] ${
                                    v ? 'translate-x-3.5' : 'translate-x-0.5'
                                  }`}
                                />
                              </span>
                              <span className="font-mono text-[11px]">{v ? 'true' : 'false'}</span>
                            </button>
                          ) : (
                            <input
                              type={typeof v === 'number' ? 'number' : 'text'}
                              value={String(v ?? '')}
                              onChange={(e) =>
                                updateSelectedConfig(
                                  k,
                                  typeof v === 'number' ? Number(e.target.value) : e.target.value
                                )
                              }
                              className="h-8 w-full rounded border border-zinc-800 bg-zinc-900 px-2.5 font-mono text-zinc-100 outline-none focus:border-blue-500"
                            />
                          )}
                        </div>
                      )
                    )}
                  </div>
                </div>
              )}
            </div>
          )}

          {tab === 'hcl' && (
            <div className="h-full min-h-[480px] overflow-hidden rounded-md border border-zinc-800">
              <Editor
                height="500px"
                defaultLanguage="hcl"
                theme="vs-dark"
                value={compiledHcl || '# Click "Compile HCL" to generate OpenTofu configuration'}
                options={{ readOnly: true, minimap: { enabled: false }, fontSize: 12 }}
              />
            </div>
          )}

          {tab === 'deploy' && (
            <div className="space-y-4">
              {account && !account.write_role_arn && (
                <div className="rounded-lg border border-amber-800/60 bg-amber-950/30 p-3">
                  <div className="font-semibold text-amber-300">
                    Provision Role Not Configured
                  </div>
                  <p className="mt-1 text-[11px] text-amber-200/80">
                    Plan works read-only, but <strong>Approve &amp; Apply</strong> requires{' '}
                    <code>InfraViewProvisionRole</code> ARN.
                  </p>
                  <div className="mt-2 flex gap-1.5">
                    <input
                      value={writeRoleInput}
                      onChange={(e) => setWriteRoleInput(e.target.value)}
                      placeholder="arn:aws:iam::...:role/InfraViewProvisionRole"
                      className="h-7 flex-1 rounded border border-zinc-800 bg-zinc-900 px-2 font-mono text-[11px] text-zinc-100 outline-none"
                    />
                    <button
                      onClick={() => writeRoleMutation.mutate()}
                      disabled={!writeRoleInput.trim() || writeRoleMutation.isPending}
                      className="ui-press h-7 rounded bg-amber-600 px-2.5 text-[11px] font-medium text-white hover:bg-amber-500 disabled:opacity-50"
                    >
                      Save
                    </button>
                  </div>
                </div>
              )}

              {(compileMutation.isError || planMutation.isError || approveMutation.isError) && (
                <div className="rounded-md border border-rose-800 bg-rose-950/50 p-3 text-rose-300">
                  {((compileMutation.error || planMutation.error || approveMutation.error) as Error)?.message}
                </div>
              )}

              {!deployment ? (
                <p className="text-zinc-500">
                  Click <strong>Plan &amp; OPA Check</strong> to compile HCL, evaluate OPA
                  guardrails, and generate a deployment plan.
                </p>
              ) : (
                <>
                  <div className="rounded-lg border border-zinc-800 bg-zinc-900/60 p-3">
                    <div className="flex items-center justify-between">
                      <span className="text-zinc-400">Deployment Status</span>
                      <span className="rounded bg-zinc-800 px-2 py-0.5 font-mono text-[11px] text-zinc-100">
                        {deployment.status}
                      </span>
                    </div>
                  </div>

                  {/* OPA Result */}
                  <div
                    className={`rounded-lg border p-3 ${
                      deployment.opa_report?.passed
                        ? 'border-emerald-800/60 bg-emerald-950/30'
                        : 'border-rose-800/60 bg-rose-950/30'
                    }`}
                  >
                    <div className="flex items-center gap-2 font-semibold">
                      {deployment.opa_report?.passed ? (
                        <>
                          <CheckCircle2 className="h-4 w-4 text-emerald-400" />
                          <span className="text-emerald-300">OPA Policy Passed</span>
                        </>
                      ) : (
                        <>
                          <ShieldAlert className="h-4 w-4 text-rose-400" />
                          <span className="text-rose-300">OPA Policy Violations</span>
                        </>
                      )}
                    </div>
                    {(deployment.opa_report?.violations || []).length > 0 && (
                      <ul className="mt-2 list-disc space-y-1 pl-4 text-rose-200">
                        {deployment.opa_report.violations!.map((v, i) => (
                          <li key={i}>{v}</li>
                        ))}
                      </ul>
                    )}
                  </div>

                  {/* Trivy Security Scan */}
                  {deployment.trivy_report && (
                    <div
                      className={`rounded-lg border p-3 ${
                        deployment.trivy_report.passed
                          ? 'border-emerald-800/60 bg-emerald-950/30'
                          : 'border-amber-700/60 bg-amber-950/30'
                      }`}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-2 font-semibold">
                          {deployment.trivy_report.passed ? (
                            <>
                              <ShieldCheck className="h-4 w-4 text-emerald-400" />
                              <span className="text-emerald-300">Trivy Security Scan Passed</span>
                            </>
                          ) : (
                            <>
                              <ShieldAlert className="h-4 w-4 text-amber-400" />
                              <span className="text-amber-300">
                                Trivy Security Scan (
                                {deployment.trivy_report.findings_count ??
                                  deployment.trivy_report.findings?.length ??
                                  0}{' '}
                                findings)
                              </span>
                            </>
                          )}
                        </div>
                        {deployment.trivy_report.engine && (
                          <span className="rounded bg-[#0F172A] px-1.5 py-0.5 font-mono text-[10px] text-slate-400">
                            {deployment.trivy_report.engine}
                          </span>
                        )}
                      </div>

                      {(deployment.trivy_report.findings || []).length > 0 && (
                        <ul className="mt-2 space-y-1.5">
                          {deployment.trivy_report.findings!.map((f, i) => (
                            <li
                              key={`${f.id}-${i}`}
                              className="rounded border border-[#1E2D42] bg-[#0F172A]/80 p-2 text-[11px]"
                            >
                              <div className="flex items-center gap-1.5">
                                <span className="rounded border border-amber-700/60 bg-amber-950/50 px-1 py-0.5 font-mono text-[9px] font-semibold uppercase text-amber-300">
                                  {f.severity}
                                </span>
                                <span className="font-mono text-[10px] text-slate-400">{f.id}</span>
                              </div>
                              <div className="mt-1 font-medium text-slate-200">{f.title}</div>
                              {f.resolution && (
                                <div className="mt-0.5 text-slate-400">Fix: {f.resolution}</div>
                              )}
                            </li>
                          ))}
                        </ul>
                      )}
                    </div>
                  )}

                  {/* Plan output */}
                  {deployment.plan_summary?.output && (
                    <div>
                      <div className="mb-1 font-semibold text-zinc-300">Plan Output</div>
                      <pre className="max-h-48 overflow-auto rounded border border-zinc-800 bg-zinc-900 p-2.5 font-mono text-[11px] text-zinc-300">
                        {deployment.plan_summary.output}
                      </pre>
                    </div>
                  )}

                  {deployment.error_message && (
                    <div className="rounded border border-rose-800 bg-rose-950/40 p-2.5 font-mono text-[11px] text-rose-300">
                      {deployment.error_message}
                    </div>
                  )}

                  {deployment.status === 'awaiting_approval' && (
                    <div className="flex gap-2 pt-2">
                      <button
                        onClick={() => approveMutation.mutate(deployment.id)}
                        disabled={approveMutation.isPending}
                        className="ui-press flex h-8 flex-1 items-center justify-center gap-1.5 rounded-md bg-emerald-600 font-medium text-white hover:bg-emerald-500 disabled:opacity-50"
                      >
                        <CheckCircle2 className="h-3.5 w-3.5" />
                        Approve &amp; Apply
                      </button>
                      <button
                        onClick={() => rejectMutation.mutate(deployment.id)}
                        disabled={rejectMutation.isPending}
                        className="ui-press flex h-8 items-center justify-center gap-1 rounded-md border border-zinc-700 px-3 text-zinc-300 hover:bg-zinc-900"
                      >
                        <XCircle className="h-3.5 w-3.5" />
                        Reject
                      </button>
                    </div>
                  )}
                </>
              )}
            </div>
          )}
        </div>
      </aside>
    </div>
  );
}
