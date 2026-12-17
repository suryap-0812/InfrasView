'use client';

import { memo } from 'react';
import { Handle, Position, type NodeProps } from '@xyflow/react';
import {
  Box,
  Cpu,
  Database,
  HardDrive,
  KeyRound,
  Network,
  Shield,
  Split,
  Zap,
} from 'lucide-react';
import type { CloudResource } from '@/lib/types';

export interface AwsNodeData extends Record<string, unknown> {
  resource: CloudResource;
}

const SERVICE_META: Record<
  string,
  { accent: string; bg: string; label: string; Icon: typeof Cpu }
> = {
  ec2: { accent: 'border-l-amber-500', bg: 'bg-amber-500/10 text-amber-400', label: 'EC2', Icon: Cpu },
  vpc: { accent: 'border-l-sky-500', bg: 'bg-sky-500/10 text-sky-400', label: 'VPC', Icon: Network },
  rds: { accent: 'border-l-indigo-500', bg: 'bg-indigo-500/10 text-indigo-400', label: 'RDS', Icon: Database },
  s3: { accent: 'border-l-emerald-500', bg: 'bg-emerald-500/10 text-emerald-400', label: 'S3', Icon: HardDrive },
  elb: { accent: 'border-l-violet-500', bg: 'bg-violet-500/10 text-violet-400', label: 'ELB', Icon: Split },
  lambda: { accent: 'border-l-orange-500', bg: 'bg-orange-500/10 text-orange-400', label: 'Lambda', Icon: Zap },
  iam: { accent: 'border-l-rose-500', bg: 'bg-rose-500/10 text-rose-400', label: 'IAM', Icon: KeyRound },
};

const OWNERSHIP_BADGE: Record<string, string> = {
  discovered: 'text-zinc-500 border-transparent bg-transparent px-0',
  managed: 'bg-emerald-950/60 text-emerald-300 border-emerald-700/50 px-1.5 py-0.5',
  external: 'bg-slate-800/80 text-slate-300 border-slate-700/70 px-1.5 py-0.5',
  drifted: 'bg-amber-950/70 text-amber-300 border-amber-600/70 px-1.5 py-0.5',
};

function AwsResourceNodeInner({ data, selected }: NodeProps) {
  const resource = (data as AwsNodeData).resource;
  const isSG = resource.resource_type === 'aws_security_group';
  const meta = isSG
    ? { accent: 'border-l-cyan-500', bg: 'bg-cyan-500/10 text-cyan-400', label: 'SG', Icon: Shield }
    : SERVICE_META[resource.service] || {
        accent: 'border-l-zinc-500',
        bg: 'bg-zinc-500/10 text-zinc-300',
        label: resource.service.toUpperCase(),
        Icon: Box,
      };

  const Icon = meta.Icon;
  const isHealthy = ['running', 'available', 'active'].includes(
    resource.status.toLowerCase()
  );

  return (
    <div
      className={`group w-[256px] rounded-lg border border-l-4 bg-zinc-900/95 px-3 py-2.5 shadow-lg transition-[border-color,box-shadow] duration-150 ease-[var(--ease-out)] ${
        meta.accent
      } ${
        selected
          ? 'border-blue-500 ring-2 ring-blue-500/30'
          : 'border-zinc-800/90 hover:border-zinc-700'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-1.5 !w-1.5 !border-zinc-900 !bg-zinc-600/70 !opacity-50 transition-opacity duration-150 group-hover:!opacity-100"
      />

      <div className="flex items-start justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <div className={`flex h-7 w-7 shrink-0 items-center justify-center rounded-md ${meta.bg}`}>
            <Icon className="h-4 w-4" />
          </div>
          <div className="min-w-0">
            <div className="truncate text-xs font-semibold text-zinc-100">
              {resource.name || resource.native_id}
            </div>
            <div className="truncate font-mono text-[11px] text-zinc-400">
              {resource.resource_type}
            </div>
          </div>
        </div>
        <span
          title={resource.status}
          className={`mt-1 h-2 w-2 shrink-0 rounded-full ${
            isHealthy ? 'bg-emerald-400' : 'bg-amber-400'
          }`}
        />
      </div>

      <div className="mt-2 flex items-center justify-between gap-2">
        <span className="truncate font-mono text-[11px] text-zinc-500">
          {resource.region}
        </span>
        <span
          className={`rounded border text-[11px] font-medium capitalize ${
            OWNERSHIP_BADGE[resource.ownership_state] || OWNERSHIP_BADGE.discovered
          }`}
        >
          {resource.ownership_state}
        </span>
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-1.5 !w-1.5 !border-zinc-900 !bg-zinc-600/70 !opacity-50 transition-opacity duration-150 group-hover:!opacity-100"
      />
    </div>
  );
}

export const AwsResourceNode = memo(AwsResourceNodeInner);
