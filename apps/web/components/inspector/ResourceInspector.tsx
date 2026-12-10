'use client';

import { useQuery } from '@tanstack/react-query';
import { ArrowRight, Loader2, Tag, X } from 'lucide-react';
import { api } from '@/lib/api';
import { useExplorerStore } from '@/store/useExplorerStore';

export function ResourceInspector() {
  const { selectedResourceId, setSelectedResourceId } = useExplorerStore();

  const { data, isLoading } = useQuery({
    queryKey: ['resource', selectedResourceId],
    queryFn: () => api.getResource(selectedResourceId!),
    enabled: Boolean(selectedResourceId),
  });

  if (!selectedResourceId) return null;

  return (
    <aside className="flex h-full w-96 shrink-0 flex-col border-l border-zinc-800 bg-zinc-950">
      <div className="flex items-center justify-between border-b border-zinc-800 px-4 py-3">
        <div>
          <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-400">
            Resource Inspector
          </h3>
          {data && (
            <p className="mt-0.5 truncate text-sm font-semibold text-zinc-100">
              {data.name || data.native_id}
            </p>
          )}
        </div>
        <button
          onClick={() => setSelectedResourceId(null)}
          className="rounded p-1 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <div className="flex-1 overflow-y-auto p-4 text-xs">
        {isLoading || !data ? (
          <div className="flex items-center gap-2 text-zinc-400">
            <Loader2 className="h-4 w-4 animate-spin text-blue-500" />
            Loading resource details...
          </div>
        ) : (
          <div className="space-y-5">
            {/* Summary metadata */}
            <div className="space-y-2 rounded-lg border border-zinc-800 bg-zinc-900/60 p-3">
              <Row label="Type" value={data.resource_type} mono />
              <Row label="Native ID" value={data.native_id} mono />
              {data.arn && <Row label="ARN" value={data.arn} mono />}
              <Row label="Region" value={data.region} mono />
              <Row label="Status" value={data.status} />
              <Row label="Ownership" value={data.ownership_state} />
            </div>

            {/* Relationships */}
            <div>
              <h4 className="mb-2 font-semibold text-zinc-300">
                Relationships ({(data.edges ?? []).length})
              </h4>
              {(data.edges ?? []).length === 0 ? (
                <p className="text-zinc-500">No discovered edges.</p>
              ) : (
                <div className="space-y-1.5">
                  {(data.edges ?? []).map((e) => {
                    const isOutbound = e.source_id === data.id;
                    const peerId = isOutbound ? e.target_id : e.source_id;
                    return (
                      <button
                        key={e.id}
                        onClick={() => setSelectedResourceId(peerId)}
                        className="flex w-full items-center justify-between rounded border border-zinc-800 bg-zinc-900/50 px-2.5 py-1.5 text-left hover:border-zinc-700"
                      >
                        <span className="font-mono text-[11px] text-sky-400">
                          {isOutbound ? `→ ${e.edge_type}` : `← ${e.edge_type}`}
                        </span>
                        <span className="flex items-center gap-1 font-mono text-[10px] text-zinc-400">
                          {peerId.slice(0, 8)}
                          <ArrowRight className="h-3 w-3" />
                        </span>
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            {/* Attributes */}
            <div>
              <h4 className="mb-2 font-semibold text-zinc-300">Configuration</h4>
              <pre className="overflow-x-auto rounded-lg border border-zinc-800 bg-zinc-900 p-3 font-mono text-[11px] text-zinc-300">
                {JSON.stringify(data.attributes, null, 2)}
              </pre>
            </div>

            {/* Tags */}
            <div>
              <h4 className="mb-2 flex items-center gap-1.5 font-semibold text-zinc-300">
                <Tag className="h-3.5 w-3.5" /> Tags
              </h4>
              {Object.keys(data.tags || {}).length === 0 ? (
                <p className="text-zinc-500">No tags.</p>
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {Object.entries(data.tags).map(([k, v]) => (
                    <span
                      key={k}
                      className="rounded border border-zinc-800 bg-zinc-900 px-2 py-0.5 font-mono text-[10px] text-zinc-300"
                    >
                      {k}={v}
                    </span>
                  ))}
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </aside>
  );
}

function Row({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="flex items-start justify-between gap-3">
      <span className="shrink-0 text-zinc-500">{label}</span>
      <span
        className={`break-all text-right text-zinc-200 ${mono ? 'font-mono text-[11px]' : ''}`}
      >
        {value}
      </span>
    </div>
  );
}
