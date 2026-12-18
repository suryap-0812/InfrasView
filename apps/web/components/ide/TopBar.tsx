'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Activity,
  Bot,
  Compass,
  Hammer,
  Layers,
  Plus,
  RefreshCw,
  Search,
  Wifi,
  WifiOff,
} from 'lucide-react';
import { InfraViewLogo } from '@/components/icons/AwsServiceIcons';
import { api } from '@/lib/api';
import { useExplorerStore } from '@/store/useExplorerStore';

const SERVICES = ['all', 'vpc', 'ec2', 'rds', 'elb', 'lambda', 's3', 'iam'];

export function TopBar() {
  const queryClient = useQueryClient();
  const {
    mode,
    activeAccountId,
    activeRegion,
    serviceFilter,
    searchQuery,
    groupedView,
    aiDrawerOpen,
    wsConnected,
    setMode,
    setActiveAccountId,
    setActiveRegion,
    setServiceFilter,
    setSearchQuery,
    setGroupedView,
    setConnectModalOpen,
    setAiDrawerOpen,
  } = useExplorerStore();

  const { data: accountsData } = useQuery({
    queryKey: ['accounts'],
    queryFn: api.listAccounts,
  });

  const accounts = accountsData?.accounts || [];
  const selectedAccount = accounts.find((a) => a.id === activeAccountId) || accounts[0];

  const syncMutation = useMutation({
    mutationFn: (accountId: string) => api.syncAccount(accountId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['graph'] });
      queryClient.invalidateQueries({ queryKey: ['accounts'] });
      queryClient.invalidateQueries({ queryKey: ['intelligence-findings'] });
    },
  });

  const navTabs = [
    { id: 'explorer' as const, label: 'Explorer', Icon: Compass },
    { id: 'builder' as const, label: 'Builder', Icon: Hammer },
    { id: 'intelligence' as const, label: 'Intelligence', Icon: Activity },
  ];

  return (
    <header className="shrink-0 border-b border-[#1E2D42] bg-[#0F172A]">
      {/* Tier 1: Brand, Primary Mode Tabs, and Global Actions */}
      <div className="flex h-12 items-center justify-between gap-4 px-4">
        <div className="flex min-w-0 items-center gap-4">
          <div className="flex shrink-0 items-center gap-2.5">
            <InfraViewLogo className="h-7 w-7" />
            <span className="whitespace-nowrap text-sm font-semibold tracking-tight text-slate-50">
              InfraView
            </span>
            <span className="hidden whitespace-nowrap rounded border border-[#26364D] bg-[#162032] px-2 py-0.5 font-mono text-[11px] text-slate-400 sm:inline-block">
              Control Plane
            </span>
          </div>

          <div className="h-5 w-px shrink-0 bg-[#1E2D42]" />

          <nav className="flex h-12 items-stretch gap-1">
            {navTabs.map(({ id, label, Icon }) => {
              const active = mode === id;
              return (
                <button
                  key={id}
                  onClick={() => setMode(id)}
                  className={`ui-press relative flex items-center gap-1.5 whitespace-nowrap px-3 text-xs font-medium ${
                    active
                      ? 'text-white'
                      : 'text-slate-400 hover:text-slate-200'
                  }`}
                >
                  <Icon className={`h-3.5 w-3.5 ${active ? 'text-[#FF9900]' : 'text-slate-400'}`} />
                  <span>{label}</span>
                  {active && (
                    <span className="absolute inset-x-1.5 bottom-0 h-0.5 rounded-t bg-[#FF9900]" />
                  )}
                </button>
              );
            })}
          </nav>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          <button
            onClick={() => setAiDrawerOpen(!aiDrawerOpen)}
            className={`ui-press flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md border px-2.5 text-xs font-medium ${
              aiDrawerOpen
                ? 'border-sky-500/60 bg-sky-500/15 text-sky-200'
                : 'border-[#26364D] bg-[#162032] text-slate-200 hover:border-[#354B6B] hover:bg-[#1B283E]'
            }`}
          >
            <Bot className="h-3.5 w-3.5 text-[#38BDF8]" />
            <span>AI Engineer</span>
          </button>

          <div
            title={wsConnected ? 'Live WebSocket updates connected' : 'Live updates disconnected'}
            className={`flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md border px-2.5 text-[11px] font-medium ${
              wsConnected
                ? 'border-emerald-700/50 bg-emerald-950/40 text-emerald-300'
                : 'border-[#26364D] bg-[#162032] text-slate-400'
            }`}
          >
            {wsConnected ? <Wifi className="h-3 w-3" /> : <WifiOff className="h-3 w-3" />}
            <span>{wsConnected ? 'Live' : 'Offline'}</span>
          </div>

          {selectedAccount ? (
            <>
              <button
                onClick={() => syncMutation.mutate(selectedAccount.id)}
                disabled={syncMutation.isPending}
                className="ui-press flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md border border-[#26364D] bg-[#162032] px-3 text-xs font-medium text-slate-200 hover:border-[#354B6B] hover:bg-[#1B283E] disabled:opacity-50"
              >
                <RefreshCw
                  className={`h-3.5 w-3.5 text-[#FF9900] ${
                    syncMutation.isPending ? 'animate-spin' : ''
                  }`}
                />
                <span>{syncMutation.isPending ? 'Syncing...' : 'Sync AWS'}</span>
              </button>
              <button
                onClick={() => setConnectModalOpen(true)}
                title="Add another AWS account"
                className="ui-press flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md bg-[#FF9900] px-3 text-xs font-semibold text-slate-950 hover:bg-[#FFB033]"
              >
                <Plus className="h-3.5 w-3.5" />
                <span>Add Account</span>
              </button>
            </>
          ) : (
            <button
              onClick={() => setConnectModalOpen(true)}
              className="ui-press flex h-8 items-center gap-1.5 whitespace-nowrap rounded-md bg-[#FF9900] px-3 text-xs font-semibold text-slate-950 hover:bg-[#FFB033]"
            >
              <Plus className="h-3.5 w-3.5" />
              <span>Connect Account</span>
            </button>
          )}
        </div>
      </div>

      {/* Tier 2: Explorer Context & Filter Bar */}
      {mode === 'explorer' && (
        <div className="flex h-10 items-center justify-between gap-3 border-t border-[#1A2639] bg-[#0B111B]/80 px-4">
          <div className="flex min-w-0 items-center gap-2">
            <select
              aria-label="Select AWS account"
              value={selectedAccount?.id || ''}
              onChange={(e) => setActiveAccountId(e.target.value)}
              className="h-7 max-w-[230px] truncate rounded border border-[#243247] bg-[#131C2B] px-2 text-xs text-slate-200 outline-none focus:border-[#FF9900]"
            >
              {accounts.length === 0 ? (
                <option value="">No accounts connected</option>
              ) : (
                accounts.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.alias} ({a.aws_account_id})
                  </option>
                ))
              )}
            </select>

            <select
              aria-label="Filter by region"
              value={activeRegion}
              onChange={(e) => setActiveRegion(e.target.value)}
              className="h-7 rounded border border-[#243247] bg-[#131C2B] px-2 text-xs text-slate-200 outline-none focus:border-[#FF9900]"
            >
              <option value="">All Regions</option>
              {(selectedAccount?.enabled_regions || ['us-east-1']).map((reg) => (
                <option key={reg} value={reg}>
                  {reg}
                </option>
              ))}
              <option value="global">global</option>
            </select>

            <select
              aria-label="Filter by AWS service"
              value={serviceFilter}
              onChange={(e) => setServiceFilter(e.target.value)}
              className="h-7 rounded border border-[#243247] bg-[#131C2B] px-2 text-xs uppercase text-slate-200 outline-none focus:border-[#FF9900]"
            >
              {SERVICES.map((svc) => (
                <option key={svc} value={svc}>
                  {svc === 'all' ? 'All Services' : svc}
                </option>
              ))}
            </select>

            <div className="relative">
              <Search className="pointer-events-none absolute left-2.5 top-1.5 h-3.5 w-3.5 text-slate-500" />
              <input
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Search resources, tags, types..."
                className="h-7 w-64 rounded border border-[#243247] bg-[#131C2B] pl-8 pr-3 text-xs text-slate-200 placeholder:text-slate-500 outline-none focus:border-[#FF9900]"
              />
            </div>
          </div>

          <button
            onClick={() => setGroupedView(!groupedView)}
            title="Toggle VPC & Global Zone grouping"
            className={`ui-press flex h-7 items-center gap-1.5 whitespace-nowrap rounded border px-2.5 text-[11px] font-medium ${
              groupedView
                ? 'border-[#FF9900]/50 bg-[#FF9900]/10 text-[#FFB84D]'
                : 'border-[#243247] bg-[#131C2B] text-slate-400 hover:text-slate-200'
            }`}
          >
            <Layers className="h-3.5 w-3.5" />
            <span>{groupedView ? 'Grouped Zones' : 'Flat Graph'}</span>
          </button>
        </div>
      )}
    </header>
  );
}
