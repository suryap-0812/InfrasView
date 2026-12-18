'use client';

import { useMemo, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Activity,
  AlertTriangle,
  Bot,
  CheckCircle2,
  Clock,
  DollarSign,
  GitCompare,
  Loader2,
  RefreshCw,
  ShieldAlert,
  Sparkles,
  Trash2,
} from 'lucide-react';
import { api } from '@/lib/api';
import type { DriftResult, IntelligenceFinding } from '@/lib/types';
import { useExplorerStore } from '@/store/useExplorerStore';

type FindingFilter = 'all' | 'security' | 'unused' | 'drift';

const SEVERITY_STYLE: Record<string, string> = {
  critical: 'border-rose-700/70 bg-rose-950/60 text-rose-300',
  high: 'border-amber-700/70 bg-amber-950/60 text-amber-300',
  medium: 'border-yellow-700/60 bg-yellow-950/40 text-yellow-300',
  low: 'border-sky-800/60 bg-sky-950/40 text-sky-300',
  info: 'border-[#1E2D42] bg-[#162032] text-slate-300',
};

export function IntelligenceView() {
  const queryClient = useQueryClient();
  const {
    activeAccountId,
    activeRegion,
    setMode,
    setSelectedResourceId,
    openAiWithPrompt,
  } = useExplorerStore();

  const [findingFilter, setFindingFilter] = useState<FindingFilter>('all');
  const [driftResults, setDriftResults] = useState<Record<string, DriftResult>>({});
  const [activeDriftStackId, setActiveDriftStackId] = useState<string | null>(null);

  const { data: accountsData } = useQuery({
    queryKey: ['accounts'],
    queryFn: api.listAccounts,
  });

  const accounts = accountsData?.accounts || [];
  const selectedAccount = accounts.find((a) => a.id === activeAccountId) || accounts[0];
  const accountId = selectedAccount?.id || '';

  const costQuery = useQuery({
    queryKey: ['account-cost', accountId],
    queryFn: () => api.getAccountCost(accountId),
    enabled: Boolean(accountId),
  });

  const findingsQuery = useQuery({
    queryKey: ['intelligence-findings', accountId, activeRegion],
    queryFn: () =>
      api.getIntelligenceFindings({
        accountId: accountId || undefined,
        region: activeRegion || undefined,
      }),
  });

  const auditQuery = useQuery({
    queryKey: ['audit-logs'],
    queryFn: api.listAuditLogs,
  });

  const stacksQuery = useQuery({
    queryKey: ['stacks', accountId],
    queryFn: () => api.listStacks(accountId || undefined),
  });

  const driftMutation = useMutation({
    mutationFn: (stackId: string) => {
      setActiveDriftStackId(stackId);
      return api.checkStackDrift(stackId);
    },
    onSuccess: (res) => {
      setDriftResults((prev) => ({ ...prev, [res.stack_id]: res }));
      queryClient.invalidateQueries({ queryKey: ['intelligence-findings'] });
      queryClient.invalidateQueries({ queryKey: ['audit-logs'] });
    },
    onSettled: () => {
      setActiveDriftStackId(null);
    },
  });

  const findings = useMemo(
    () => findingsQuery.data?.findings || [],
    [findingsQuery.data?.findings]
  );

  const filteredFindings = useMemo(() => {
    if (findingFilter === 'all') return findings;
    return findings.filter((f) => f.category?.toLowerCase() === findingFilter);
  }, [findings, findingFilter]);

  const categoryCounts = useMemo(() => {
    const counts = { all: findings.length, security: 0, unused: 0, drift: 0 };
    for (const f of findings) {
      const cat = f.category?.toLowerCase();
      if (cat === 'security') counts.security += 1;
      else if (cat === 'unused') counts.unused += 1;
      else if (cat === 'drift') counts.drift += 1;
    }
    return counts;
  }, [findings]);

  const costData = costQuery.data;
  const maxServiceCost = useMemo(() => {
    const items = costData?.by_service || [];
    return Math.max(...items.map((s) => s.amount), 1);
  }, [costData]);

  const auditLogs = auditQuery.data?.audit_logs || [];
  const stacks = stacksQuery.data?.stacks || [];

  const refreshAll = () => {
    if (accountId) queryClient.invalidateQueries({ queryKey: ['account-cost', accountId] });
    queryClient.invalidateQueries({ queryKey: ['intelligence-findings'] });
    queryClient.invalidateQueries({ queryKey: ['audit-logs'] });
    queryClient.invalidateQueries({ queryKey: ['stacks'] });
  };

  const inspectFinding = (f: IntelligenceFinding) => {
    if (!f.resource_id) return;
    setSelectedResourceId(f.resource_id);
    setMode('explorer');
  };

  const askAiAboutFinding = (f: IntelligenceFinding) => {
    openAiWithPrompt(
      `Analyze this ${f.category} finding (${f.severity}): "${f.title}". ${
        f.resource_id ? `Resource ID: ${f.resource_id}. ` : ''
      }${f.recommendation ? `Recommendation: ${f.recommendation}. ` : ''}Explain the risk and exact remediation steps.`
    );
  };

  return (
    <div className="flex h-full w-full flex-col overflow-y-auto bg-[#0B111B] p-5 text-slate-100">
      {/* Header */}
      <div className="mb-5 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="flex items-center gap-2 text-base font-semibold tracking-tight text-slate-100">
            <Sparkles className="h-4 w-4 text-[#FF9900]" />
            Cloud Intelligence &amp; Governance
          </h1>
          <p className="mt-0.5 text-xs text-slate-400">
            Cost Explorer, security &amp; unused-resource posture, stack drift detection, and
            control-plane audit timeline
            {selectedAccount ? ` • ${selectedAccount.alias} (${selectedAccount.aws_account_id})` : ''}
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() =>
              openAiWithPrompt(
                'Summarize my current AWS cost drivers, security findings, and unused resources.'
              )
            }
            className="ui-press flex h-8 items-center gap-1.5 rounded-md border border-violet-500/40 bg-violet-600/15 px-3 text-xs font-medium text-violet-200 hover:bg-violet-600/25"
          >
            <Bot className="h-3.5 w-3.5 text-violet-400" />
            AI Posture Brief
          </button>
          <button
            onClick={refreshAll}
            className="ui-press flex h-8 items-center gap-1.5 rounded-md border border-[#1E2D42] bg-[#162032] px-3 text-xs font-medium text-slate-200 hover:bg-[#1E2D42]"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            Refresh
          </button>
        </div>
      </div>

      {/* Top Row: Cost Explorer + Drift Check */}
      <div className="mb-5 grid grid-cols-1 items-stretch gap-4 lg:grid-cols-12">
        {/* Cost Explorer Card */}
        <section className="ui-enter flex min-h-[220px] flex-col rounded-xl border border-[#1E2D42] bg-[#0F172A] p-4 lg:col-span-7">
          <div className="mb-3 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <div className="flex h-7 w-7 items-center justify-center rounded-md bg-emerald-500/15 text-emerald-400">
                <DollarSign className="h-4 w-4" />
              </div>
              <div>
                <h2 className="text-xs font-semibold uppercase tracking-wider text-slate-300">
                  Cost Explorer Summary
                </h2>
                {costData?.period_start && costData?.period_end && (
                  <p className="text-[11px] text-slate-500">
                    {costData.period_start} → {costData.period_end}
                  </p>
                )}
              </div>
            </div>

            {costData && typeof costData.total_cost === 'number' && (
              <div className="text-right">
                <div className="font-mono text-lg font-semibold tabular-nums text-emerald-400">
                  {costData.currency === 'USD' || !costData.currency ? '$' : `${costData.currency} `}
                  {costData.total_cost.toFixed(2)}
                </div>
                <div className="text-[11px] text-slate-500">Period Total</div>
              </div>
            )}
          </div>

          {!accountId ? (
            <div className="flex flex-1 items-center justify-center rounded-lg border border-[#1E2D42] bg-[#162032]/60 p-4 text-xs text-slate-400">
              Connect an AWS account to inspect Cost Explorer spend.
            </div>
          ) : costQuery.isLoading ? (
            <div className="flex flex-1 flex-col justify-between space-y-3 py-1">
              <div className="flex items-center gap-2 text-xs text-slate-400">
                <Loader2 className="h-3.5 w-3.5 animate-spin text-emerald-400" />
                Fetching Cost Explorer data...
              </div>
              <div className="space-y-2.5">
                {[78, 52, 34].map((w, i) => (
                  <div key={i} className="space-y-1.5">
                    <div className="flex justify-between">
                      <div className="h-3 w-28 rounded bg-[#162032]" />
                      <div className="h-3 w-12 rounded bg-[#162032]" />
                    </div>
                    <div className="h-1.5 w-full rounded-full bg-[#162032]">
                      <div className="h-full rounded-full bg-[#1E2D42]" style={{ width: `${w}%` }} />
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ) : costQuery.isError ? (
            <div className="rounded-lg border border-rose-800/60 bg-rose-950/30 p-3 text-xs text-rose-300">
              {(costQuery.error as Error).message}
            </div>
          ) : (
            <div className="space-y-3">
              {costData?.note && (
                <p className="rounded-md border border-[#1E2D42] bg-[#162032] px-2.5 py-1.5 text-[11px] text-slate-400">
                  {costData.note}
                </p>
              )}

              {(costData?.by_service || []).length === 0 ? (
                <p className="text-xs text-slate-500">No service-level cost breakdown returned.</p>
              ) : (
                <div className="space-y-2">
                  {(costData?.by_service || []).slice(0, 6).map((item) => {
                    const pct = Math.max(4, Math.round((item.amount / maxServiceCost) * 100));
                    return (
                      <div key={item.service} className="space-y-1">
                        <div className="flex items-center justify-between text-xs">
                          <span className="truncate text-slate-300">{item.service}</span>
                          <span className="font-mono tabular-nums text-slate-200">
                            ${item.amount.toFixed(2)}
                          </span>
                        </div>
                        <div className="h-1.5 w-full overflow-hidden rounded-full bg-[#162032]">
                          <div
                            className="h-full rounded-full bg-emerald-500/80 transition-[width] duration-300 ease-[var(--ease-out)]"
                            style={{ width: `${pct}%` }}
                          />
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          )}
        </section>

        {/* Stack Drift Check Card */}
        <section className="ui-enter flex min-h-[220px] flex-col rounded-xl border border-[#1E2D42] bg-[#0F172A] p-4 lg:col-span-5">
          <div className="mb-3 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <div className="flex h-7 w-7 items-center justify-center rounded-md bg-sky-500/15 text-sky-400">
                <GitCompare className="h-4 w-4" />
              </div>
              <div>
                <h2 className="text-xs font-semibold uppercase tracking-wider text-slate-300">
                  Stack Drift Detection
                </h2>
                <p className="text-[11px] text-slate-500">
                  Compare OpenTofu state against live AWS
                </p>
              </div>
            </div>
          </div>

          {stacksQuery.isLoading ? (
            <div className="flex items-center gap-2 py-6 text-xs text-slate-400">
              <Loader2 className="h-4 w-4 animate-spin text-sky-400" />
              Loading stacks...
            </div>
          ) : stacks.length === 0 ? (
            <div className="rounded-lg border border-[#1E2D42] bg-[#162032]/60 p-4 text-xs text-slate-400">
              No saved stacks yet. Create and plan a stack in <strong>Builder</strong> to run
              drift checks.
            </div>
          ) : (
            <div className="space-y-2.5">
              {stacks.map((st) => {
                const drift = driftResults[st.id];
                const isChecking = driftMutation.isPending && activeDriftStackId === st.id;
                return (
                  <div
                    key={st.id}
                    className="ui-hover-surface rounded-lg border border-[#1E2D42] bg-[#162032]/70 p-3"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="min-w-0">
                        <div className="truncate text-xs font-semibold text-slate-100">
                          {st.name}
                        </div>
                        <div className="font-mono text-[10px] text-slate-500">
                          {st.region} • {st.status}
                        </div>
                      </div>
                      <button
                        onClick={() => driftMutation.mutate(st.id)}
                        disabled={isChecking}
                        className="ui-press flex h-7 shrink-0 items-center gap-1.5 rounded-md border border-sky-700/60 bg-sky-600/20 px-2.5 text-[11px] font-medium text-sky-300 hover:bg-sky-600/30 disabled:opacity-50"
                      >
                        {isChecking ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : (
                          <GitCompare className="h-3 w-3" />
                        )}
                        {isChecking ? 'Checking...' : 'Check Drift'}
                      </button>
                    </div>

                    {drift && (
                      <div className="mt-2.5 border-t border-[#1E2D42] pt-2 text-[11px]">
                        <div className="flex items-center justify-between">
                          <span
                            className={`inline-flex items-center gap-1 font-medium ${
                              drift.drifted ? 'text-amber-300' : 'text-emerald-400'
                            }`}
                          >
                            {drift.drifted ? (
                              <>
                                <AlertTriangle className="h-3.5 w-3.5" />
                                Drift Detected
                              </>
                            ) : (
                              <>
                                <CheckCircle2 className="h-3.5 w-3.5" />
                                In Sync
                              </>
                            )}
                          </span>
                          {drift.checked_at && (
                            <span className="font-mono text-[10px] text-slate-500">
                              {new Date(drift.checked_at).toLocaleTimeString()}
                            </span>
                          )}
                        </div>
                        {(drift.changes || []).length > 0 && (
                          <ul className="mt-1.5 space-y-1 font-mono text-[10px] text-amber-200/90">
                            {drift.changes!.map((c, idx) => (
                              <li key={idx}>
                                {c.action || 'change'}: {c.address || c.resource || c.detail}
                              </li>
                            ))}
                          </ul>
                        )}
                        {drift.output && (
                          <pre className="mt-1.5 max-h-24 overflow-auto rounded bg-[#0B111B] p-2 font-mono text-[10px] text-slate-300">
                            {drift.output}
                          </pre>
                        )}
                      </div>
                    )}
                  </div>
                );
              })}
              {driftMutation.isError && (
                <div className="rounded-md border border-rose-800/70 bg-rose-950/40 p-2.5 text-xs text-rose-300">
                  {(driftMutation.error as Error).message}
                </div>
              )}
            </div>
          )}
        </section>
      </div>

      {/* Bottom Row: Findings + Audit Log */}
      <div className="grid grid-cols-1 items-stretch gap-4 lg:grid-cols-12">
        {/* Findings Panel */}
        <section className="ui-enter flex min-h-[340px] flex-col rounded-xl border border-[#1E2D42] bg-[#0F172A] p-4 lg:col-span-7">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <div className="flex h-7 w-7 items-center justify-center rounded-md bg-[#FF9900]/15 text-[#FF9900]">
                <ShieldAlert className="h-4 w-4" />
              </div>
              <div>
                <h2 className="text-xs font-semibold uppercase tracking-wider text-slate-300">
                  Security, Unused &amp; Drift Findings
                </h2>
                <p className="text-[11px] text-slate-500">
                  Automated posture checks across discovered resources
                </p>
              </div>
            </div>

            <div className="flex rounded-md border border-[#1E2D42] bg-[#0B111B] p-0.5 text-[11px]">
              {(
                [
                  { id: 'all', label: `All (${categoryCounts.all})` },
                  { id: 'security', label: `Security (${categoryCounts.security})` },
                  { id: 'unused', label: `Unused (${categoryCounts.unused})` },
                  { id: 'drift', label: `Drift (${categoryCounts.drift})` },
                ] as const
              ).map((tab) => (
                <button
                  key={tab.id}
                  onClick={() => setFindingFilter(tab.id)}
                  className={`ui-press rounded px-2 py-1 font-medium tabular-nums transition-[background-color,color] duration-150 ${
                    findingFilter === tab.id
                      ? 'bg-[#1E2D42] text-slate-100'
                      : 'text-slate-400 hover:text-slate-200'
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </div>
          </div>

          {findingsQuery.isLoading ? (
            <div className="flex items-center gap-2 py-6 text-xs text-slate-400">
              <Loader2 className="h-4 w-4 animate-spin text-[#FF9900]" />
              Evaluating infrastructure findings...
            </div>
          ) : findingsQuery.isError ? (
            <div className="rounded-lg border border-rose-800/60 bg-rose-950/30 p-3 text-xs text-rose-300">
              {(findingsQuery.error as Error).message}
            </div>
          ) : filteredFindings.length === 0 ? (
            <div className="flex flex-1 flex-col items-center justify-center rounded-lg border border-emerald-800/35 bg-emerald-950/15 p-6 text-center">
              <CheckCircle2 className="mb-2 h-6 w-6 text-emerald-400/80" />
              <div className="text-xs font-medium text-emerald-300">
                No {findingFilter === 'all' ? '' : `${findingFilter} `}findings detected
              </div>
              <p className="mt-1 max-w-sm text-[11px] text-slate-500">
                Automated security, unused-resource, and drift checks are clear for the current scope.
              </p>
            </div>
          ) : (
            <div className="space-y-2.5">
              {filteredFindings.map((f, idx) => (
                <div
                  key={f.id || `${f.title}-${idx}`}
                  className="ui-hover-surface rounded-lg border border-[#1E2D42] bg-[#162032]/70 p-3"
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <span
                        className={`rounded border px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase ${
                          SEVERITY_STYLE[f.severity] || SEVERITY_STYLE.info
                        }`}
                      >
                        {f.severity}
                      </span>
                      <span className="inline-flex items-center gap-1 rounded bg-[#0F172A] px-1.5 py-0.5 font-mono text-[10px] text-slate-400">
                        {f.category === 'unused' ? (
                          <Trash2 className="h-3 w-3 text-slate-400" />
                        ) : f.category === 'drift' ? (
                          <GitCompare className="h-3 w-3 text-sky-400" />
                        ) : (
                          <ShieldAlert className="h-3 w-3 text-[#FF9900]" />
                        )}
                        {f.category}
                      </span>
                      {f.region && (
                        <span className="font-mono text-[10px] text-slate-500">{f.region}</span>
                      )}
                    </div>

                    <div className="flex items-center gap-1.5">
                      {f.resource_id && (
                        <button
                          onClick={() => inspectFinding(f)}
                          className="ui-press rounded border border-[#1E2D42] bg-[#0F172A] px-2 py-0.5 text-[11px] text-slate-300 hover:border-[#FF9900]/50 hover:text-white"
                        >
                          Inspect
                        </button>
                      )}
                      <button
                        onClick={() => askAiAboutFinding(f)}
                        className="ui-press flex items-center gap-1 rounded border border-violet-700/50 bg-violet-950/40 px-2 py-0.5 text-[11px] text-violet-300 hover:bg-violet-900/50"
                      >
                        <Bot className="h-3 w-3" />
                        Ask AI
                      </button>
                    </div>
                  </div>

                  <div className="mt-2 text-xs font-semibold text-slate-100">{f.title}</div>
                  {f.description && (
                    <p className="mt-1 text-[11px] text-slate-400">{f.description}</p>
                  )}
                  {f.recommendation && (
                    <p className="mt-1 text-[11px] text-slate-300">
                      <span className="text-slate-500">Fix: </span>
                      {f.recommendation}
                    </p>
                  )}
                </div>
              ))}
            </div>
          )}
        </section>

        {/* Audit Log Timeline */}
        <section className="ui-enter flex min-h-[340px] flex-col rounded-xl border border-[#1E2D42] bg-[#0F172A] p-4 lg:col-span-5">
          <div className="mb-3 flex items-center gap-2">
            <div className="flex h-7 w-7 items-center justify-center rounded-md bg-violet-500/15 text-violet-400">
              <Activity className="h-4 w-4" />
            </div>
            <div>
              <h2 className="text-xs font-semibold uppercase tracking-wider text-slate-300">
                Audit Log Timeline
              </h2>
              <p className="text-[11px] text-slate-500">
                Immutable control-plane &amp; OPA decisions
              </p>
            </div>
          </div>

          {auditQuery.isLoading ? (
            <div className="flex items-center gap-2 py-6 text-xs text-slate-400">
              <Loader2 className="h-4 w-4 animate-spin text-violet-400" />
              Loading audit trail...
            </div>
          ) : auditQuery.isError ? (
            <div className="rounded-lg border border-rose-800/60 bg-rose-950/30 p-3 text-xs text-rose-300">
              {(auditQuery.error as Error).message}
            </div>
          ) : auditLogs.length === 0 ? (
            <div className="rounded-lg border border-[#1E2D42] bg-[#162032]/60 p-4 text-xs text-slate-400">
              No audit log entries recorded yet.
            </div>
          ) : (
            <div className="relative max-h-[400px] space-y-2.5 overflow-y-auto pl-4 pr-1 before:absolute before:bottom-2 before:left-1.5 before:top-2 before:w-px before:bg-[#1E2D42]">
              {auditLogs.slice(0, 25).map((log) => {
                const isDenied =
                  log.decision === 'deny' ||
                  log.decision === 'rejected' ||
                  log.decision === 'failed';
                return (
                  <div
                    key={log.id}
                    className="relative rounded-lg border border-[#1E2D42] bg-[#162032]/70 p-2.5 text-xs"
                  >
                    <span
                      className={`absolute -left-[13px] top-3.5 h-2 w-2 rounded-full ring-2 ring-[#0F172A] ${
                        isDenied ? 'bg-rose-400' : 'bg-emerald-400'
                      }`}
                    />
                    <div className="flex items-center justify-between gap-2">
                      <span className="font-mono text-[11px] font-semibold text-slate-200">
                        {log.action}
                      </span>
                      <span
                        className={`rounded px-1.5 py-0.5 font-mono text-[10px] ${
                          isDenied
                            ? 'bg-rose-950/60 text-rose-300'
                            : 'bg-emerald-950/60 text-emerald-300'
                        }`}
                      >
                        {log.decision}
                      </span>
                    </div>
                    <div className="mt-1 flex flex-wrap items-center justify-between gap-1 text-[11px] text-slate-500">
                      <span className="font-mono">
                        {log.actor_type}:{log.actor_id}
                        {log.target_type ? ` → ${log.target_type}` : ''}
                      </span>
                      <span className="inline-flex items-center gap-1 tabular-nums">
                        <Clock className="h-3 w-3" />
                        {new Date(log.created_at).toLocaleString()}
                      </span>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </section>
      </div>
    </div>
  );
}
