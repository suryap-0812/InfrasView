'use client';

import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Activity,
  ArrowRight,
  Braces,
  Check,
  Copy,
  History,
  Info,
  Loader2,
  Sparkles,
  Tag,
  X,
} from 'lucide-react';
import { getServiceVisual } from '@/components/icons/AwsServiceIcons';
import { api } from '@/lib/api';
import { useExplorerStore } from '@/store/useExplorerStore';

type InspectorTab = 'overview' | 'metrics' | 'history';

function formatKey(key: string): string {
  return key
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

export function ResourceInspector() {
  const {
    selectedResourceId,
    activeAccountId,
    activeRegion,
    setSelectedResourceId,
    openAiWithPrompt,
  } = useExplorerStore();
  const [tab, setTab] = useState<InspectorTab>('overview');
  const [copiedField, setCopiedField] = useState<string | null>(null);
  const [rawJson, setRawJson] = useState(false);

  const { data, isLoading } = useQuery({
    queryKey: ['resource', selectedResourceId],
    queryFn: () => api.getResource(selectedResourceId!),
    enabled: Boolean(selectedResourceId),
  });

  const { data: graphData } = useQuery({
    queryKey: ['graph', activeAccountId, activeRegion],
    queryFn: () =>
      api.getGraph({
        accountId: activeAccountId || undefined,
        region: activeRegion || undefined,
      }),
    enabled: Boolean(selectedResourceId),
  });

  const nodeMap = useMemo(() => {
    const m = new Map<string, { name: string; resource_type: string; service: string }>();
    for (const n of graphData?.nodes || []) {
      m.set(n.id, { name: n.name || n.native_id, resource_type: n.resource_type, service: n.service });
    }
    return m;
  }, [graphData]);

  const { data: metricsData, isLoading: metricsLoading } = useQuery({
    queryKey: ['resource-metrics', selectedResourceId],
    queryFn: () => api.getResourceMetrics(selectedResourceId!),
    enabled: Boolean(selectedResourceId) && tab === 'metrics',
  });

  const { data: historyData, isLoading: historyLoading } = useQuery({
    queryKey: ['resource-history', selectedResourceId],
    queryFn: () => api.getResourceHistory(selectedResourceId!),
    enabled: Boolean(selectedResourceId) && tab === 'history',
  });

  if (!selectedResourceId) return null;

  const edges = data?.edges ?? [];
  const visual = data ? getServiceVisual(data.service, data.resource_type) : null;

  const copyValue = (field: string, value: string) => {
    navigator.clipboard.writeText(value);
    setCopiedField(field);
    setTimeout(() => setCopiedField(null), 1400);
  };

  return (
    <aside className="ui-drawer-right flex h-full w-96 shrink-0 flex-col border-l border-[#1E2D42] bg-[#0F172A]">
      <div className="border-b border-[#1E2D42] px-4 py-3">
        <div className="flex items-start justify-between gap-2">
          <div className="flex min-w-0 items-center gap-2.5">
            {visual && (
              <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-[#24344D] bg-[#162032]">
                {visual.icon({ className: 'h-5 w-5' })}
              </div>
            )}
            <div className="min-w-0">
              <div className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                Resource Inspector
              </div>
              <p className="truncate text-sm font-semibold text-slate-50">
                {data ? data.name || data.native_id : 'Loading...'}
              </p>
              {data && (
                <p className="truncate font-mono text-[11px] text-slate-400">
                  {data.resource_type}
                </p>
              )}
            </div>
          </div>
          <button
            onClick={() => setSelectedResourceId(null)}
            aria-label="Close inspector"
            className="ui-press rounded p-1 text-slate-400 hover:bg-[#162032] hover:text-slate-200"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {data && (
          <button
            onClick={() =>
              openAiWithPrompt(
                `Explain the ${data.resource_type} resource "${data.name || data.native_id}" (${data.native_id}) in ${data.region}, its relationships, and any security or cost recommendations.`
              )
            }
            className="ui-press mt-3 flex h-8 w-full items-center justify-center gap-1.5 rounded-md border border-sky-500/40 bg-sky-500/12 text-xs font-medium text-sky-200 hover:bg-sky-500/20"
          >
            <Sparkles className="h-3.5 w-3.5 text-[#38BDF8]" />
            Explain with AI
          </button>
        )}
      </div>

      {/* Tabs */}
      <div className="flex border-b border-[#1E2D42] px-2 text-xs">
        {[
          { id: 'overview' as const, label: 'Overview', Icon: Info },
          { id: 'metrics' as const, label: 'Metrics', Icon: Activity },
          { id: 'history' as const, label: 'History', Icon: History },
        ].map(({ id, label, Icon }) => {
          const active = tab === id;
          return (
            <button
              key={id}
              onClick={() => setTab(id)}
              className={`ui-press relative flex flex-1 items-center justify-center gap-1.5 py-2.5 font-medium ${
                active ? 'text-white' : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              <Icon className={`h-3.5 w-3.5 ${active ? 'text-[#FF9900]' : ''}`} />
              {label}
              {active && (
                <span className="absolute inset-x-2 bottom-0 h-0.5 rounded-t bg-[#FF9900]" />
              )}
            </button>
          );
        })}
      </div>

      <div className="flex-1 overflow-y-auto p-4 text-xs">
        {isLoading || !data ? (
          <div className="flex items-center gap-2 text-slate-400">
            <Loader2 className="h-4 w-4 animate-spin text-[#FF9900]" />
            Loading resource details...
          </div>
        ) : tab === 'overview' ? (
          <div className="ui-enter space-y-5">
            <div className="space-y-2 rounded-lg border border-[#24344D] bg-[#162032] p-3">
              <Row label="Type" value={data.resource_type} mono />
              <CopyRow
                label="Native ID"
                value={data.native_id}
                copied={copiedField === 'native_id'}
                onCopy={() => copyValue('native_id', data.native_id)}
              />
              {data.arn && (
                <CopyRow
                  label="ARN"
                  value={data.arn}
                  copied={copiedField === 'arn'}
                  onCopy={() => copyValue('arn', data.arn!)}
                />
              )}
              <Row label="Region" value={data.region} mono />
              <Row label="Status" value={data.status} badge="status" />
              <Row label="Ownership" value={data.ownership_state} badge="ownership" />
            </div>

            <div>
              <h4 className="mb-2 font-semibold tabular-nums text-slate-200">
                Relationships ({edges.length})
              </h4>
              {edges.length === 0 ? (
                <p className="rounded-md border border-[#1E2D42] bg-[#131C2B] p-2.5 text-slate-400">
                  No discovered edges for this resource.
                </p>
              ) : (
                <div className="space-y-1.5">
                  {edges.map((e) => {
                    const isOutbound = e.source_id === data.id;
                    const peerId = isOutbound ? e.target_id : e.source_id;
                    const peer = nodeMap.get(peerId);
                    return (
                      <button
                        key={e.id}
                        onClick={() => setSelectedResourceId(peerId)}
                        className="ui-press ui-hover-surface flex w-full items-center justify-between gap-2 rounded-md border border-[#24344D] bg-[#162032] px-2.5 py-2 text-left"
                      >
                        <div className="min-w-0">
                          <div className="truncate font-medium text-slate-100">
                            {peer ? peer.name : peerId.slice(0, 8)}
                          </div>
                          <div className="font-mono text-[11px] text-[#38BDF8]">
                            {isOutbound ? `→ ${e.edge_type}` : `← ${e.edge_type}`}
                            {peer ? ` · ${peer.resource_type}` : ''}
                          </div>
                        </div>
                        <ArrowRight className="h-3.5 w-3.5 shrink-0 text-slate-400" />
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div>
              <div className="mb-2 flex items-center justify-between">
                <h4 className="font-semibold text-slate-200">Configuration</h4>
                <button
                  onClick={() => setRawJson(!rawJson)}
                  className="ui-press flex items-center gap-1 rounded border border-[#24344D] bg-[#131C2B] px-2 py-0.5 font-mono text-[11px] text-slate-300 hover:border-[#354B6B]"
                >
                  <Braces className="h-3 w-3 text-[#FF9900]" />
                  {rawJson ? 'Table' : 'Raw JSON'}
                </button>
              </div>
              {rawJson ? (
                <pre className="overflow-x-auto rounded-lg border border-[#24344D] bg-[#0B111B] p-3 font-mono text-[11px] text-slate-300">
                  {JSON.stringify(data.attributes ?? {}, null, 2)}
                </pre>
              ) : (
                <div className="divide-y divide-[#1E2D42] rounded-lg border border-[#24344D] bg-[#162032]">
                  {Object.entries(data.attributes ?? {}).length === 0 ? (
                    <div className="p-3 text-slate-400">No configuration attributes.</div>
                  ) : (
                    Object.entries(data.attributes ?? {}).map(([k, v]) => (
                      <div key={k} className="flex items-start justify-between gap-3 px-3 py-2">
                        <span className="shrink-0 text-slate-400">{formatKey(k)}</span>
                        <span className="break-all text-right font-mono text-[11px] text-slate-100">
                          {typeof v === 'object' ? JSON.stringify(v) : String(v)}
                        </span>
                      </div>
                    ))
                  )}
                </div>
              )}
            </div>

            <div>
              <h4 className="mb-2 flex items-center gap-1.5 font-semibold text-slate-200">
                <Tag className="h-3.5 w-3.5 text-[#FF9900]" /> Tags
              </h4>
              {Object.keys(data.tags ?? {}).length === 0 ? (
                <p className="text-slate-500">No tags attached.</p>
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {Object.entries(data.tags ?? {}).map(([k, v]) => (
                    <span
                      key={k}
                      className="rounded border border-[#24344D] bg-[#162032] px-2 py-0.5 font-mono text-[11px] text-slate-300"
                    >
                      {k}: {v}
                    </span>
                  ))}
                </div>
              )}
            </div>
          </div>
        ) : tab === 'metrics' ? (
          <div className="ui-enter space-y-3">
            <p className="text-[11px] text-slate-400">
              Live CloudWatch metrics (last 3 hours).
            </p>
            {metricsLoading ? (
              <div className="flex items-center gap-2 text-slate-400">
                <Loader2 className="h-4 w-4 animate-spin text-[#FF9900]" />
                Fetching CloudWatch metrics...
              </div>
            ) : !metricsData || (metricsData.series ?? metricsData.metrics ?? []).length === 0 ? (
              <div className="rounded-lg border border-[#24344D] bg-[#162032] p-3 text-slate-400">
                {metricsData?.note || 'No CloudWatch metrics available for this resource type.'}
              </div>
            ) : (
              (metricsData.series ?? metricsData.metrics ?? []).map((s, seriesIdx) => {
                const pts = s.points ?? [];
                const spark = (() => {
                  if (pts.length < 2) return null;
                  const w = 240;
                  const h = 48;
                  const padX = 2;
                  const padY = 4;
                  const innerW = w - padX * 2;
                  const innerH = h - padY * 2;
                  const vals = pts.map((p) => p.value);
                  const min = Math.min(...vals);
                  const max = Math.max(...vals);
                  const span = max - min;
                  const coords = pts.map((p, i) => {
                    const x = padX + (i / (pts.length - 1)) * innerW;
                    const y =
                      span === 0
                        ? padY + innerH / 2
                        : padY + innerH - ((p.value - min) / span) * innerH;
                    return { x, y };
                  });
                  const linePath = coords
                    .map((c, i) => `${i === 0 ? 'M' : 'L'}${c.x.toFixed(1)},${c.y.toFixed(1)}`)
                    .join(' ');
                  const areaPath = `${linePath} L${coords[coords.length - 1].x.toFixed(1)},${h} L${coords[0].x.toFixed(1)},${h} Z`;
                  return { linePath, areaPath, last: coords[coords.length - 1] };
                })();

                const gradId = `cw-spark-${seriesIdx}-${s.name.replace(/[^a-zA-Z0-9_-]/g, '')}`;

                return (
                  <div
                    key={s.name}
                    className="rounded-lg border border-[#24344D] bg-[#162032] p-3"
                  >
                    <div className="flex items-center justify-between">
                      <span className="font-semibold text-slate-200">{s.label || s.name}</span>
                      <span className="font-mono text-sm font-semibold tabular-nums text-[#FF9900]">
                        {s.latest !== null && s.latest !== undefined ? s.latest.toFixed(2) : '—'}{' '}
                        {s.unit || ''}
                      </span>
                    </div>
                    {spark && (
                      <svg
                        viewBox="0 0 240 48"
                        className="mt-2 h-12 w-full overflow-visible"
                        preserveAspectRatio="none"
                        aria-label={`${s.label || s.name} sparkline`}
                      >
                        <defs>
                          <linearGradient id={gradId} x1="0" y1="0" x2="0" y2="1">
                            <stop offset="0%" stopColor="#FF9900" stopOpacity="0.28" />
                            <stop offset="100%" stopColor="#FF9900" stopOpacity="0" />
                          </linearGradient>
                        </defs>
                        <path d={spark.areaPath} fill={`url(#${gradId})`} />
                        <path
                          d={spark.linePath}
                          fill="none"
                          stroke="#FF9900"
                          strokeWidth="1.75"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                        />
                        <circle cx={spark.last.x} cy={spark.last.y} r="2.25" fill="#FF9900" />
                      </svg>
                    )}
                    <div className="mt-1 font-mono text-[11px] tabular-nums text-slate-500">
                      {s.name} {s.stat ? `· ${s.stat}` : ''} · {pts.length} datapoints
                    </div>
                  </div>
                );
              })
            )}
          </div>
        ) : (
          <div className="ui-enter space-y-2.5">
            <p className="text-[11px] text-slate-400">
              Recent CloudTrail management events for this resource.
            </p>
            {historyLoading ? (
              <div className="flex items-center gap-2 text-slate-400">
                <Loader2 className="h-4 w-4 animate-spin text-[#FF9900]" />
                Querying CloudTrail...
              </div>
            ) : (historyData?.events ?? []).length === 0 ? (
              <div className="rounded-lg border border-[#24344D] bg-[#162032] p-3 text-slate-400">
                No recent CloudTrail events found.
              </div>
            ) : (
              (historyData?.events ?? []).map((ev) => (
                <div
                  key={ev.event_id}
                  className="rounded-lg border border-[#24344D] bg-[#162032] p-2.5"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono font-semibold text-[#38BDF8]">{ev.event_name}</span>
                    <span className="font-mono text-[11px] tabular-nums text-slate-500">
                      {new Date(ev.event_time).toLocaleString()}
                    </span>
                  </div>
                  <div className="mt-1 text-[11px] text-slate-400">
                    Actor: <span className="text-slate-200">{ev.username || 'system'}</span> ·{' '}
                    {ev.event_source}
                  </div>
                </div>
              ))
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
  badge,
}: {
  label: string;
  value: string;
  mono?: boolean;
  badge?: 'status' | 'ownership';
}) {
  return (
    <div className="flex items-start justify-between gap-3">
      <span className="shrink-0 text-slate-400">{label}</span>
      {badge === 'status' ? (
        <span className="rounded bg-emerald-950/70 px-2 py-0.5 text-[11px] font-medium capitalize text-emerald-300 ring-1 ring-emerald-700/50">
          {value}
        </span>
      ) : badge === 'ownership' ? (
        <span className="rounded border border-[#24344D] bg-[#131C2B] px-2 py-0.5 text-[11px] capitalize text-slate-300">
          {value}
        </span>
      ) : (
        <span
          className={`break-all text-right text-slate-100 ${mono ? 'font-mono text-[11px]' : ''}`}
        >
          {value}
        </span>
      )}
    </div>
  );
}

function CopyRow({
  label,
  value,
  copied,
  onCopy,
}: {
  label: string;
  value: string;
  copied: boolean;
  onCopy: () => void;
}) {
  return (
    <div className="flex items-center justify-between gap-2">
      <span className="shrink-0 text-slate-400">{label}</span>
      <div className="flex min-w-0 items-center gap-1.5">
        <span title={value} className="truncate font-mono text-[11px] text-slate-100">
          {value}
        </span>
        <button
          type="button"
          onClick={onCopy}
          aria-label={`Copy ${label}`}
          className="ui-press shrink-0 rounded border border-[#24344D] bg-[#131C2B] p-1 text-slate-400 hover:border-[#354B6B] hover:text-slate-100"
        >
          {copied ? (
            <Check className="h-3 w-3 text-emerald-400" />
          ) : (
            <Copy className="h-3 w-3" />
          )}
        </button>
      </div>
    </div>
  );
}
