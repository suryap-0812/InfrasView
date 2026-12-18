'use client';

import { AlertTriangle, RefreshCw } from 'lucide-react';

export default function GlobalError({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <div className="flex h-screen w-screen flex-col items-center justify-center bg-[#0B111B] p-6 text-center text-slate-100">
      <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-xl border border-rose-700/60 bg-rose-950/40 text-rose-400">
        <AlertTriangle className="h-6 w-6" />
      </div>
      <h2 className="text-base font-semibold">Something went wrong in InfraView</h2>
      <p className="mt-1.5 max-w-md text-xs text-slate-400">
        {error.message || 'An unexpected client error occurred.'}
      </p>
      <button
        onClick={reset}
        className="ui-press mt-4 flex items-center gap-1.5 rounded-md bg-[#FF9900] px-4 py-2 text-xs font-semibold text-slate-950 hover:bg-[#FFB033]"
      >
        <RefreshCw className="h-3.5 w-3.5" />
        Try Again
      </button>
    </div>
  );
}
