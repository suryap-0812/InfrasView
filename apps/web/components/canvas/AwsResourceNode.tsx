'use client';

import { memo } from 'react';
import { Handle, Position, type NodeProps } from '@xyflow/react';
import { getServiceVisual } from '@/components/icons/AwsServiceIcons';
import type { CloudResource } from '@/lib/types';

export interface AwsNodeData extends Record<string, unknown> {
  resource: CloudResource;
}

const OWNERSHIP_BADGE: Record<string, string> = {
  discovered: 'text-slate-400',
  managed: 'rounded bg-emerald-950/70 px-1.5 py-0.5 text-emerald-300 ring-1 ring-emerald-700/50',
  external: 'rounded bg-slate-800/80 px-1.5 py-0.5 text-slate-300 ring-1 ring-slate-700',
  drifted: 'rounded bg-amber-950/70 px-1.5 py-0.5 text-amber-300 ring-1 ring-amber-600/60',
};

function AwsResourceNodeInner({ data, selected }: NodeProps) {
  const resource = (data as AwsNodeData).resource;
  const visual = getServiceVisual(resource.service, resource.resource_type);
  const isHealthy = ['running', 'available', 'active'].includes(
    resource.status.toLowerCase()
  );

  return (
    <div
      className={`group w-[250px] rounded-lg border border-l-[3px] bg-[#162032] px-3 py-2.5 shadow-md transition-[border-color,box-shadow,background-color] duration-150 ${
        visual.borderLeft
      } ${
        selected
          ? 'border-[#FF9900] bg-[#1A273D] ring-2 ring-[#FF9900]/30'
          : 'border-[#24344D] hover:border-[#364E73] hover:bg-[#19253A]'
      }`}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!h-2 !w-2 !border-[#0F172A] !bg-sky-400 !opacity-30 transition-opacity group-hover:!opacity-100"
      />

      <div className="flex items-start justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2.5">
          <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-[#24344D] bg-[#0F172A]">
            {visual.icon({ className: 'h-5 w-5' })}
          </div>
          <div className="min-w-0">
            <div className="truncate text-xs font-semibold text-slate-100">
              {resource.name || resource.native_id}
            </div>
            <div className="truncate font-mono text-[11px] text-slate-400">
              {resource.resource_type}
            </div>
          </div>
        </div>
        <span
          title={`Status: ${resource.status}`}
          className={`mt-1 h-2 w-2 shrink-0 rounded-full ${
            isHealthy ? 'bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.6)]' : 'bg-[#FF9900]'
          }`}
        />
      </div>

      <div className="mt-2 flex items-center justify-between gap-2">
        <span className="truncate font-mono text-[11px] text-slate-400">
          {resource.region}
        </span>
        <span
          className={`text-[11px] font-medium capitalize ${
            OWNERSHIP_BADGE[resource.ownership_state] || OWNERSHIP_BADGE.discovered
          }`}
        >
          {resource.ownership_state}
        </span>
      </div>

      <Handle
        type="source"
        position={Position.Right}
        className="!h-2 !w-2 !border-[#0F172A] !bg-sky-400 !opacity-30 transition-opacity group-hover:!opacity-100"
      />
    </div>
  );
}

export const AwsResourceNode = memo(AwsResourceNodeInner);
