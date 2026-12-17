'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Activity,
  ArrowRight,
  Bot,
  Check,
  Clock,
  Copy,
  Info,
  Loader2,
  Tag,
  X,
} from 'lucide-react';
import { api } from '@/lib/api';
import type { ResourceMetricSeries } from '@/lib/types';
import { useExplorerStore } from '@/store/useExplorerStore';

type InspectorTab = 'overview' | 'metrics' | 'history';

export function ResourceInspector() {
  const { selectedResourceId, setSelectedResourceId, openAiWithPrompt } =
    useExplorerStore();
  const [tab, setTab] = useState<InspectorTab>('overview');

  const { data, isLoading } = useQuery({
    queryKey: ['resource', selectedResourceId],
    queryFn: () => api.getResource(selectedResourceId!),
    enabled: Boolean(selectedResourceId),
  });

  const metricsQuery = useQuery({
    queryKey: ['resource-metrics', selectedResourceId],
    queryFn: () => api.getResourceMetrics(selectedResourceId!),
    enabled: Boolean(selectedResourceId) && tab === 'metrics',
  });

  const historyQuery = useQuery({
    queryKey: ['resource-history', selectedResourceId],
    queryFn: () => api.getResourceHistory(selectedResourceId!),
    enabled: Boolean(selectedResourceId) && tab === 'history',
  });

  if (!selectedResourceId) return null;

  const seriesList: ResourceMetricSeries[] =
    metricsQuery.data?.series || metricsQuery.data?.metrics || [];

  const handleExplainWithAi = () => {
    if (!data) {
      openAiWithPrompt(`Explain AWS resource ${selectedResourceId} and its configuration.`);
      return;
    }
    openAiWithPrompt(
      `Explain AWS resource "${data.name || data.native_id}" (${data.resource_type}, native ID ${data.native_id}, region ${data.region}, status ${data.status}, ownership ${data.ownership_state}). Summarize its role, relationships (${(data.edges ?? []).length} edges), and any security or cost considerations.`
    );
  };

  return (
    <aside className="ui-drawer-right flex h-full w-96 shrink-0 flex-col border-l border-zinc-800 bg-zinc-950">
      <div className="flex items-center justify-between border-b border-zinc-800 px-4 py-3">
        <div className="min-w-0">
          <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-400">
            Resource Inspector
          </h3>
          {data && (
            <p className="mt-0.5 truncate text-sm font-semibold text-zinc-100">
              {data.name || data.native_id}
            </p>
          )}
        </div>
        <div className="flex items-center gap-1.5">
          <button
            onClick={handleExplainWithAi}
            title="Explain this resource with AI Cloud Engineer"
            className="ui-press flex h-7 items-center gap-1 rounded-md border border-violet-600/50 bg-violet-600/15 px-2 text-[11px] font-medium text-violet-300 hover:bg-violet-600/25"
          >
            <Bot className="h-3.5 w-3.5 text-violet-400" />
            Explain with AI
          </button>
          <button
            onClick={() => setSelectedResourceId(null)}
            className="ui-press rounded p-1 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </div>

      {/* Sub-navigation tabs */}
      <div className="flex border-b border-zinc-800 px-2">
        {(
          [
            { id: 'overview', label: 'Overview', Icon: Info },
            { id: 'metrics', label: 'Metrics', Icon: Activity },
            { id: 'history', label: 'History', Icon: Clock },
          ] as const
        ).map(({ id, label, Icon }) => (
          <button
            key={id}
            onClick={() => setTab(id)}
            className={`ui-press flex flex-1 items-center justify-center gap-1.5 border-b-2 py-2 text-xs font-medium transition-[color,border-color] duration-150 ${
              tab === id
                ? 'border-blue-500 text-blue-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            <Icon className="h-3.5 w-3.5" />
            {label}
          </button>
        ))}
      </div>

      <div className="flex-1 overflow-y-auto p-4 text-xs">
        {tab === 'overview' && (
          <>
            {isLoading || !data ? (
              <div className="flex items-center gap-2 text-zinc-400">
                <Loader2 className="h-4 w-4 animate-spin text-blue-500" />
                Loading resource details...
              </div>
            ) : (
              <div className="ui-enter space-y-5">
                {/* Summary metadata */}
                <div className="space-y-2 rounded-lg border border-zinc-800 bg-zinc-900/60 p-3">
                  <Row label="Type" value={data.resource_type} mono />
                  <Row label="Native ID" value={data.native_id} mono copyable />
                  {data.arn && <Row label="ARN" value={data.arn} mono copyable />}
                  <Row label="Region" value={data.region} mono />
                  <Row label="Status" value={data.status} />
                  <Row label="Ownership" value={data.ownership_state} />
                </div>

                {/* Relationships */}
                <div>
                  <h4 className="mb-2 font-semibold tabular-nums text-zinc-300">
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
                            className="ui-press ui-hover-surface flex w-full items-center justify-between rounded border border-zinc-800 bg-zinc-900/50 px-2.5 py-1.5 text-left"
                          >
                            <span className="font-mono text-[11px] text-sky-400">
                              {isOutbound ? `→ ${e.edge_type}` : `← ${e.edge_type}`}
                            </span>
                            <span className="flex items-center gap-1 font-mono text-[11px] text-zinc-400">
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
          </>
        )}

        {tab === 'metrics' && (
          <div className="ui-enter space-y-3">
            {metricsQuery.isLoading ? (
              <div className="flex items-center gap-2 text-zinc-400">
                <Loader2 className="h-4 w-4 animate-spin text-blue-500" />
                Loading CloudWatch metrics...
              </div>
            ) : metricsQuery.isError ? (
              <div className="rounded-lg border border-rose-800/60 bg-rose-950/30 p-3 text-rose-300">
                {(metricsQuery.error as Error).message}
              </div>
            ) : (
              <>
                {metricsQuery.data?.note && (
                  <div className="rounded-md border border-zinc-800 bg-zinc-900/70 p-2.5 text-[11px] text-zinc-400">
                    {metricsQuery.data.note}
                  </div>
                )}
                {seriesList.length === 0 ? (
                  <p className="text-zinc-500">
                    No CloudWatch metric series available for this resource.
                  </p>
                ) : (
                  seriesList.map((s) => {
                    const pts = s.points || [];
                    const maxVal = Math.max(...pts.map((p) => p.value), 1);
                    const latest =
                      typeof s.latest === 'number'
                        ? s.latest
                        : pts.length > 0
                        ? pts[pts.length - 1].value
                        : undefined;
                    return (
                      <div
                        key={s.name}
                        className="rounded-lg border border-zinc-800 bg-zinc-900/60 p-3"
                      >
                        <div className="flex items-center justify-between">
                          <span className="font-medium text-zinc-200">
                            {s.label || s.name}
                          </span>
                          {typeof latest === 'number' && (
                            <span className="font-mono text-xs font-semibold tabular-nums text-sky-400">
                              {latest.toFixed(2)} {s.unit || ''}
                            </span>
                          )}
                        </div>
                        {pts.length > 0 ? (
                          <div className="mt-2.5 flex h-12 items-end gap-1">
                            {pts.slice(-20).map((pt, i) => {
                              const hPct = Math.max(8, Math.round((pt.value / maxVal) * 100));
                              return (
                                <div
                                  key={`${pt.timestamp}-${i}`}
                                  title={`${new Date(pt.timestamp).toLocaleTimeString()}: ${pt.value} ${s.unit || ''}`}
                                  className="flex-1 rounded-t bg-sky-500/70 transition-[height] duration-200 ease-[var(--ease-out)]"
                                  style={{ height: `${hPct}%` }}
                                />
                              );
                            })}
                          </div>
                        ) : (
                          <p className="mt-1.5 text-[11px] text-zinc-500">No datapoints in window.</p>
                        )}
                      </div>
                    );
                  })
                )}
              </>
            )}
          </div>
        )}

        {tab === 'history' && (
          <div className="ui-enter space-y-2.5">
            {historyQuery.isLoading ? (
              <div className="flex items-center gap-2 text-zinc-400">
                <Loader2 className="h-4 w-4 animate-spin text-blue-500" />
                Loading CloudTrail history...
              </div>
            ) : historyQuery.isError ? (
              <div className="rounded-lg border border-rose-800/60 bg-rose-950/30 p-3 text-rose-300">
                {(historyQuery.error as Error).message}
              </div>
            ) : (
              <>
                {historyQuery.data?.note && (
                  <div className="rounded-md border border-zinc-800 bg-zinc-900/70 p-2.5 text-[11px] text-zinc-400">
                    {historyQuery.data.note}
                  </div>
                )}
                {(historyQuery.data?.events || []).length === 0 ? (
                  <p className="text-zinc-500">
                    No CloudTrail events found for this resource.
                  </p>
                ) : (
                  (historyQuery.data?.events || []).map((ev, idx) => (
                    <div
                      key={ev.event_id || `${ev.event_name}-${idx}`}
                      className="rounded-lg border border-zinc-800 bg-zinc-900/60 p-2.5"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-[11px] font-semibold text-zinc-100">
                          {ev.event_name}
                        </span>
                        {ev.error_code ? (
                          <span className="rounded bg-rose-950/60 px-1.5 py-0.5 font-mono text-[10px] text-rose-300">
                            {ev.error_code}
                          </span>
                        ) : (
                          <span className="rounded bg-zinc-800 px-1.5 py-0.5 font-mono text-[10px] text-zinc-400">
                            {ev.read_only ? 'read' : 'write'}
                          </span>
                        )}
                      </div>
                      <div className="mt-1 flex flex-wrap items-center justify-between gap-1 text-[10px] text-zinc-500">
                        <span className="font-mono">
                          {ev.username || ev.event_source || 'aws-iam'}
                        </span>
                        <span>{new Date(ev.event_time).toLocaleString()}</span>
                      </div>
                    </div>
                  ))
                )}
              </>
            )}
          </div>
        )}
      </div>
    </aside>
  );
}

function Row({
  label,
  value,
  mono,
  copyable,
}: {
  label: string;
  value: string;
  mono?: boolean;
  copyable?: boolean;
}) {
  const [copied, setCopied] = useState(false);

  const handleCopy = () => {
    navigator.clipboard?.writeText(value);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  return (
    <div className="flex items-center justify-between gap-3">
      <span className="shrink-0 text-zinc-500">{label}</span>
      <div className="flex min-w-0 items-center gap-1.5">
        <span
          title={value}
          className={`truncate text-right text-zinc-200 ${mono ? 'font-mono text-[11px]' : ''}`}
        >
          {value}
        </span>
        {copyable && (
          <button
            type="button"
            onClick={handleCopy}
            title={`Copy ${label}`}
            className="ui-press shrink-0 rounded p-1 text-zinc-500 hover:bg-zinc-800 hover:text-zinc-200"
          >
            {copied ? (
              <Check className="h-3 w-3 text-emerald-400" />
            ) : (
              <Copy className="h-3 w-3" />
            )}
          </button>
        )}
      </div>
    </div>
  );
}
