'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Bot,
  Cloud,
  Plus,
  RefreshCw,
  Search,
  Wifi,
  WifiOff,
} from 'lucide-react';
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
    aiDrawerOpen,
    wsConnected,
    setMode,
    setActiveAccountId,
    setActiveRegion,
    setServiceFilter,
    setSearchQuery,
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
    },
  });

  return (
    <header className="flex h-13 shrink-0 items-center justify-between gap-2 border-b border-zinc-800/90 bg-zinc-950 px-3">
      <div className="flex min-w-0 items-center gap-2">
        <div className="flex shrink-0 items-center gap-2">
          <div className="flex h-7 w-7 items-center justify-center rounded-md bg-blue-600/20 text-blue-400 ring-1 ring-blue-500/30">
            <Cloud className="h-4 w-4" />
          </div>
          <span className="whitespace-nowrap text-sm font-semibold tracking-tight text-zinc-100">
            InfraView
          </span>
          <span className="whitespace-nowrap rounded border border-zinc-800 bg-zinc-900 px-1.5 py-0.5 font-mono text-[11px] text-zinc-400">
            Control Plane
          </span>
        </div>

        <div className="h-4 w-px shrink-0 bg-zinc-800" />

        {/* Mode switcher — unified active surface */}
        <div className="flex shrink-0 rounded-md border border-zinc-800 bg-zinc-900/90 p-0.5 text-xs">
          {(
            [
              { id: 'explorer', label: 'Explorer' },
              { id: 'builder', label: 'Builder' },
              { id: 'intelligence', label: 'Intelligence' },
            ] as const
          ).map((item) => (
            <button
              key={item.id}
              onClick={() => setMode(item.id)}
              className={`ui-press whitespace-nowrap rounded px-2.5 py-1 font-medium transition-[background-color,color,transform] duration-150 ${
                mode === item.id
                  ? 'bg-zinc-800 text-zinc-50 shadow-sm ring-1 ring-zinc-700/80'
                  : 'text-zinc-400 hover:text-zinc-200'
              }`}
            >
              {item.label}
            </button>
          ))}
        </div>

        {/* Account selector */}
        <select
          value={selectedAccount?.id || ''}
          onChange={(e) => setActiveAccountId(e.target.value)}
          className="h-8 max-w-[150px] shrink-0 rounded-md border border-zinc-800 bg-zinc-900 px-2 text-xs text-zinc-200 outline-none focus:border-blue-500"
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

        {/* Region filter */}
        <select
          value={activeRegion}
          onChange={(e) => setActiveRegion(e.target.value)}
          className="h-8 max-w-[110px] shrink-0 rounded-md border border-zinc-800 bg-zinc-900 px-2 text-xs text-zinc-200 outline-none focus:border-blue-500"
        >
          <option value="">All Regions</option>
          {(selectedAccount?.enabled_regions || ['us-east-1']).map((reg) => (
            <option key={reg} value={reg}>
              {reg}
            </option>
          ))}
          <option value="global">global</option>
        </select>

        {/* Service filter */}
        <select
          value={serviceFilter}
          onChange={(e) => setServiceFilter(e.target.value)}
          className="h-8 max-w-[115px] shrink-0 rounded-md border border-zinc-800 bg-zinc-900 px-2 text-xs uppercase text-zinc-200 outline-none focus:border-blue-500"
        >
          {SERVICES.map((svc) => (
            <option key={svc} value={svc}>
              {svc === 'all' ? 'All Services' : svc}
            </option>
          ))}
        </select>

        {/* Search */}
        <div className="relative shrink-0">
          <Search className="pointer-events-none absolute left-2.5 top-2 h-3.5 w-3.5 text-zinc-500" />
          <input
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search name, ID, type..."
            className="h-8 w-36 rounded-md border border-zinc-800 bg-zinc-900 pl-8 pr-2.5 text-xs text-zinc-200 placeholder:text-zinc-500 outline-none focus:border-blue-500 xl:w-40"
          />
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-1.5">
        <button
          onClick={() => setAiDrawerOpen(!aiDrawerOpen)}
          className={`ui-press flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border px-2.5 text-xs font-medium transition-[background-color,border-color,color,transform] duration-150 ${
            aiDrawerOpen
              ? 'border-violet-500 bg-violet-600/20 text-violet-300'
              : 'border-zinc-800 bg-zinc-900 text-zinc-300 hover:bg-zinc-800'
          }`}
        >
          <Bot className="h-3.5 w-3.5 shrink-0 text-violet-400" />
          AI Engineer
        </button>

        <div
          title={wsConnected ? 'Live updates connected' : 'Live updates disconnected'}
          className={`flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border px-2 text-[11px] font-medium transition-[background-color,border-color,color] duration-200 ${
            wsConnected
              ? 'border-emerald-800/60 bg-emerald-950/40 text-emerald-400'
              : 'border-zinc-800 bg-zinc-900 text-zinc-500'
          }`}
        >
          {wsConnected ? <Wifi className="h-3 w-3 shrink-0" /> : <WifiOff className="h-3 w-3 shrink-0" />}
          <span>{wsConnected ? 'Live' : 'Offline'}</span>
        </div>

        {selectedAccount ? (
          <>
            <button
              onClick={() => syncMutation.mutate(selectedAccount.id)}
              disabled={syncMutation.isPending}
              className="ui-press flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md border border-zinc-700 bg-zinc-900 px-2.5 text-xs font-medium text-zinc-200 hover:bg-zinc-800 disabled:opacity-50"
            >
              <RefreshCw
                className={`h-3.5 w-3.5 shrink-0 ${syncMutation.isPending ? 'animate-spin' : ''}`}
              />
              {syncMutation.isPending ? 'Syncing...' : 'Sync AWS'}
            </button>
            <button
              onClick={() => setConnectModalOpen(true)}
              title="Add another AWS account"
              className="ui-press flex h-8 shrink-0 items-center gap-1 whitespace-nowrap rounded-md border border-zinc-800 bg-zinc-900 px-2.5 text-xs text-zinc-300 hover:bg-zinc-800"
            >
              <Plus className="h-3.5 w-3.5 shrink-0" />
              Add Account
            </button>
          </>
        ) : (
          <button
            onClick={() => setConnectModalOpen(true)}
            className="ui-press flex h-8 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-md bg-blue-600 px-3 text-xs font-medium text-white hover:bg-blue-500"
          >
            <Plus className="h-3.5 w-3.5 shrink-0" />
            Connect Account
          </button>
        )}
      </div>
    </header>
  );
}
