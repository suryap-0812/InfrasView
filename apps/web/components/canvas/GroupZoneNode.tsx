'use client';

import { memo } from 'react';
import type { NodeProps } from '@xyflow/react';
import { Globe, Network } from 'lucide-react';

export interface GroupZoneData extends Record<string, unknown> {
  variant: 'global' | 'vpc';
  title: string;
  subtitle?: string;
  count: number;
}

function GroupZoneNodeInner({ data }: NodeProps) {
  const d = data as GroupZoneData;
  const isVpc = d.variant === 'vpc';

  return (
    <div
      className={`h-full w-full rounded-xl border p-3.5 ${
        isVpc
          ? 'border-dashed border-sky-500/40 bg-[#0D1728]/75 shadow-[inset_0_1px_0_rgba(56,189,248,0.08)]'
          : 'border-[#24344D] bg-[#0F172A]/80 shadow-[inset_0_1px_0_rgba(255,255,255,0.03)]'
      }`}
    >
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <div
            className={`flex h-6 w-6 items-center justify-center rounded-md ${
              isVpc ? 'bg-sky-500/15 text-sky-400' : 'bg-slate-800 text-slate-300'
            }`}
          >
            {isVpc ? <Network className="h-3.5 w-3.5" /> : <Globe className="h-3.5 w-3.5" />}
          </div>
          <span className="text-xs font-semibold text-slate-100">{d.title}</span>
          {d.subtitle && (
            <span className="rounded border border-[#26364D] bg-[#162032] px-1.5 py-0.5 font-mono text-[11px] text-slate-400">
              {d.subtitle}
            </span>
          )}
        </div>
        <span className="rounded-full border border-[#24344D] bg-[#131C2B] px-2 py-0.5 font-mono text-[11px] tabular-nums text-slate-400">
          {d.count} {d.count === 1 ? 'resource' : 'resources'}
        </span>
      </div>
    </div>
  );
}

export const GroupZoneNode = memo(GroupZoneNodeInner);
