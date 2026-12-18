'use client';

import { useEffect, useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { Bot, Loader2, Send, Sparkles, Wand2, X } from 'lucide-react';
import { api } from '@/lib/api';
import type { AIChatResponse, InfraSpec } from '@/lib/types';
import { useExplorerStore } from '@/store/useExplorerStore';

interface ChatTurn {
  role: 'user' | 'assistant';
  text: string;
  meta?: AIChatResponse;
}

const QUICK_PROMPTS = [
  'Explain my current AWS infrastructure',
  'Check for security misconfigurations',
  'Identify unused AWS resources',
  'Deploy a PostgreSQL database and VPC',
];

export function AiEngineerDrawer() {
  const {
    aiDrawerOpen,
    setAiDrawerOpen,
    aiPrefillPrompt,
    setAiPrefillPrompt,
    activeAccountId,
    activeRegion,
    setPendingBuilderSpec,
    setMode,
  } = useExplorerStore();

  const [input, setInput] = useState('');
  const [turns, setTurns] = useState<ChatTurn[]>([]);

  useEffect(() => {
    if (aiDrawerOpen && aiPrefillPrompt) {
      setInput(aiPrefillPrompt);
      setAiPrefillPrompt(null);
    }
  }, [aiDrawerOpen, aiPrefillPrompt, setAiPrefillPrompt]);

  const chatMutation = useMutation({
    mutationFn: (message: string) =>
      api.aiChat({
        account_id: activeAccountId || undefined,
        region: activeRegion || undefined,
        message,
      }),
    onSuccess: (res) => {
      setTurns((prev) => [
        ...prev,
        { role: 'assistant', text: res.reply, meta: res },
      ]);
    },
  });

  if (!aiDrawerOpen) return null;

  const send = (text: string) => {
    const trimmed = text.trim();
    if (!trimmed || chatMutation.isPending) return;
    setTurns((prev) => [...prev, { role: 'user', text: trimmed }]);
    setInput('');
    chatMutation.mutate(trimmed);
  };

  const loadInBuilder = (spec: InfraSpec) => {
    setPendingBuilderSpec(spec);
    setMode('builder');
  };

  return (
    <aside className="ui-drawer-right flex h-full w-[420px] shrink-0 flex-col border-l border-[#1E2D42] bg-[#0F172A]">
      <div className="flex items-center justify-between border-b border-[#1E2D42] px-4 py-3">
        <div className="flex items-center gap-2.5">
          <div className="flex h-8 w-8 items-center justify-center rounded-lg border border-sky-500/30 bg-sky-500/15 text-[#38BDF8]">
            <Bot className="h-4 w-4" />
          </div>
          <div>
            <h3 className="text-xs font-semibold text-slate-100">AI Cloud Engineer</h3>
            <p className="text-[11px] text-slate-400">
              Read-only AWS inspection • Approval-gated InfraSpec
            </p>
          </div>
        </div>
        <button
          onClick={() => setAiDrawerOpen(false)}
          className="ui-press rounded p-1 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-200"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <div className="flex-1 space-y-3 overflow-y-auto p-4 text-xs">
        {turns.length === 0 && (
          <div className="space-y-2">
            <p className="text-zinc-400">
              Ask me to explain your discovered topology, audit security, find unused
              resources, or draft a new stack:
            </p>
            <div className="flex flex-wrap gap-1.5">
              {QUICK_PROMPTS.map((p) => (
                <button
                  key={p}
                  onClick={() => send(p)}
                  className="ui-press ui-hover-surface rounded-md border border-zinc-800 bg-zinc-900 px-2.5 py-1.5 text-left text-[11px] text-zinc-300 hover:border-violet-500/50 hover:text-white"
                >
                  {p}
                </button>
              ))}
            </div>
          </div>
        )}

        {turns.map((t, idx) => (
          <div
            key={idx}
            className={`ui-enter rounded-lg border p-3 ${
              t.role === 'user'
                ? 'ml-8 border-blue-900/60 bg-blue-950/30 text-zinc-100'
                : 'mr-4 border-zinc-800 bg-zinc-900/70 text-zinc-200'
            }`}
          >
            {t.meta && (
              <div className="mb-1.5 flex items-center gap-1.5 text-[10px] font-medium text-violet-400">
                <Sparkles className="h-3 w-3" />
                <span>{t.meta.agent}</span>
              </div>
            )}
            <div className="whitespace-pre-wrap leading-relaxed">{t.text}</div>

            {(t.meta?.findings || []).length > 0 && (
              <div className="mt-2.5 space-y-1.5 border-t border-zinc-800 pt-2">
                {t.meta!.findings.map((f, i) => (
                  <div
                    key={i}
                    className="rounded border border-zinc-800 bg-zinc-950/70 p-2 text-[11px]"
                  >
                    <div className="font-semibold text-amber-300">
                      [{f.severity.toUpperCase()}] {f.title}
                    </div>
                    <div className="mt-0.5 text-zinc-400">{f.recommendation}</div>
                  </div>
                ))}
              </div>
            )}

            {t.meta?.draft_spec && (
              <button
                onClick={() => loadInBuilder(t.meta!.draft_spec!)}
                className="ui-press mt-3 flex h-8 w-full items-center justify-center gap-1.5 rounded-md bg-[#FF9900] text-xs font-semibold text-slate-950 hover:bg-[#FFB033]"
              >
                <Wand2 className="h-3.5 w-3.5" />
                Load into Builder ({t.meta.draft_spec.nodes.length} resources)
              </button>
            )}
          </div>
        ))}

        {chatMutation.isPending && (
          <div className="flex items-center gap-2 text-zinc-400">
            <Loader2 className="h-3.5 w-3.5 animate-spin text-violet-400" />
            Analyzing infrastructure...
          </div>
        )}

        {chatMutation.isError && (
          <div className="rounded-md border border-rose-800 bg-rose-950/50 p-2.5 text-rose-300">
            {(chatMutation.error as Error).message}
          </div>
        )}
      </div>

      <form
        onSubmit={(e) => {
          e.preventDefault();
          send(input);
        }}
        className="flex gap-2 border-t border-[#1E2D42] p-3"
      >
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Ask AI Cloud Engineer..."
          className="h-9 flex-1 rounded-md border border-[#24344D] bg-[#131C2B] px-3 text-xs text-slate-100 placeholder:text-slate-500 outline-none focus:border-[#FF9900]"
        />
        <button
          type="submit"
          disabled={!input.trim() || chatMutation.isPending}
          className="ui-press flex h-9 w-9 items-center justify-center rounded-md bg-[#FF9900] text-slate-950 hover:bg-[#FFB033] disabled:opacity-50"
        >
          <Send className="h-3.5 w-3.5" />
        </button>
      </form>
    </aside>
  );
}
