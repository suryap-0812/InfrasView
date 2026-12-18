'use client';

import { useEffect, useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Copy, Check, Loader2, ShieldCheck, X } from 'lucide-react';
import { api } from '@/lib/api';
import { useExplorerStore } from '@/store/useExplorerStore';

export function ConnectAccountModal() {
  const queryClient = useQueryClient();
  const { connectModalOpen, setConnectModalOpen, setActiveAccountId } =
    useExplorerStore();

  const [alias, setAlias] = useState('');
  const [readRoleArn, setReadRoleArn] = useState('');
  const [writeRoleArn, setWriteRoleArn] = useState('');
  const [regionsText, setRegionsText] = useState('us-east-1');
  const [externalId, setExternalId] = useState('');
  const [extIdError, setExtIdError] = useState('');
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (connectModalOpen && !externalId) {
      api
        .generateExternalId()
        .then((res) => {
          setExternalId(res.external_id);
          setExtIdError('');
        })
        .catch((err: Error) => {
          setExtIdError(err.message || 'Failed to generate ExternalId from Control Plane');
        });
    }
  }, [connectModalOpen, externalId]);

  const connectMutation = useMutation({
    mutationFn: () =>
      api.connectAccount({
        alias: alias.trim(),
        read_role_arn: readRoleArn.trim(),
        write_role_arn: writeRoleArn.trim() || undefined,
        external_id: externalId.trim(),
        enabled_regions: regionsText
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean),
      }),
    onSuccess: (acc) => {
      queryClient.invalidateQueries({ queryKey: ['accounts'] });
      setActiveAccountId(acc.id);
      setConnectModalOpen(false);
      setAlias('');
      setReadRoleArn('');
      setWriteRoleArn('');
      setExternalId('');
    },
  });

  if (!connectModalOpen) return null;

  const copyExtId = () => {
    navigator.clipboard.writeText(externalId);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  return (
    <div className="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4 backdrop-blur-sm">
      <div className="ui-modal-panel w-full max-w-lg rounded-xl border border-[#24344D] bg-[#0F172A] p-5 shadow-2xl">
        <div className="flex items-center justify-between border-b border-[#1E2D42] pb-3">
          <div className="flex items-center gap-2">
            <ShieldCheck className="h-5 w-5 text-[#FF9900]" />
            <h2 className="text-sm font-semibold text-slate-100">
              Connect AWS Account (STS Cross-Account)
            </h2>
          </div>
          <button
            onClick={() => setConnectModalOpen(false)}
            className="ui-press rounded p-1 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="mt-4 space-y-3.5 text-xs">
          <div>
            <label className="mb-1 block font-medium text-zinc-300">
              1. Generated ExternalId (paste into CloudFormation parameter)
            </label>
            <div className="flex gap-2">
              <input
                value={externalId}
                readOnly
                className="h-9 flex-1 rounded-md border border-zinc-800 bg-zinc-900 px-3 font-mono text-xs text-emerald-400 outline-none"
              />
              <button
                type="button"
                onClick={copyExtId}
                className="ui-press flex h-9 items-center gap-1 rounded-md border border-zinc-700 bg-zinc-900 px-3 text-zinc-200 hover:bg-zinc-800"
              >
                {copied ? <Check className="h-3.5 w-3.5 text-emerald-400" /> : <Copy className="h-3.5 w-3.5" />}
                {copied ? 'Copied' : 'Copy'}
              </button>
            </div>
          </div>

          <div>
            <label className="mb-1 block font-medium text-zinc-300">
              2. Account Alias
            </label>
            <input
              value={alias}
              onChange={(e) => setAlias(e.target.value)}
              placeholder="e.g., prod-sandbox"
              className="h-9 w-full rounded-md border border-zinc-800 bg-zinc-900 px-3 text-zinc-100 outline-none focus:border-blue-500"
            />
          </div>

          <div>
            <label className="mb-1 block font-medium text-zinc-300">
              3. InfraViewReadRole ARN
            </label>
            <input
              value={readRoleArn}
              onChange={(e) => setReadRoleArn(e.target.value)}
              placeholder="arn:aws:iam::123456789012:role/InfraViewReadRole"
              className="h-9 w-full rounded-md border border-zinc-800 bg-zinc-900 px-3 font-mono text-zinc-100 outline-none focus:border-blue-500"
            />
          </div>

          <div>
            <label className="mb-1 block font-medium text-zinc-300">
              4. InfraViewProvisionRole ARN (Optional — for Builder Apply)
            </label>
            <input
              value={writeRoleArn}
              onChange={(e) => setWriteRoleArn(e.target.value)}
              placeholder="arn:aws:iam::123456789012:role/InfraViewProvisionRole"
              className="h-9 w-full rounded-md border border-zinc-800 bg-zinc-900 px-3 font-mono text-zinc-100 outline-none focus:border-blue-500"
            />
          </div>

          <div>
            <label className="mb-1 block font-medium text-zinc-300">
              5. Regions (comma-separated)
            </label>
            <input
              value={regionsText}
              onChange={(e) => setRegionsText(e.target.value)}
              placeholder="us-east-1, us-west-2"
              className="h-9 w-full rounded-md border border-zinc-800 bg-zinc-900 px-3 font-mono text-zinc-100 outline-none focus:border-blue-500"
            />
          </div>

          {extIdError && (
            <div className="rounded-md border border-rose-800/70 bg-rose-950/50 p-2.5 text-rose-300">
              {extIdError}
            </div>
          )}

          {connectMutation.isError && (
            <div className="rounded-md border border-rose-800/70 bg-rose-950/50 p-2.5 text-rose-300">
              {(connectMutation.error as Error).message}
            </div>
          )}
        </div>

        <div className="mt-5 flex justify-end gap-2 border-t border-zinc-800 pt-3">
          <button
            onClick={() => setConnectModalOpen(false)}
            className="ui-press h-8 rounded-md border border-zinc-700 px-3 text-xs text-zinc-300 hover:bg-zinc-900"
          >
            Cancel
          </button>
          <button
            disabled={connectMutation.isPending || !alias || !readRoleArn || !externalId}
            onClick={() => connectMutation.mutate()}
            className="ui-press flex h-8 items-center gap-1.5 rounded-md bg-[#FF9900] px-4 text-xs font-semibold text-slate-950 hover:bg-[#FFB033] disabled:opacity-50"
          >
            {connectMutation.isPending && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
            Validate & Connect
          </button>
        </div>
      </div>
    </div>
  );
}
