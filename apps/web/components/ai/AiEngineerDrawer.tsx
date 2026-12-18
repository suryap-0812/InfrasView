'use client';

import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import {
  Bot,
  Cpu,
  Eye,
  EyeOff,
  KeyRound,
  Loader2,
  Send,
  Settings2,
  Sparkles,
  Wand2,
  X,
} from 'lucide-react';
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

const EXTERNAL_PROVIDERS = [
  { id: 'gemini', label: 'Google Gemini', defaultModel: 'gemini/gemini-2.5-flash' },
  { id: 'openrouter', label: 'OpenRouter', defaultModel: 'openrouter/openai/gpt-4o-mini' },
  { id: 'openai', label: 'OpenAI', defaultModel: 'openai/gpt-4o-mini' },
  { id: 'groq', label: 'Groq', defaultModel: 'groq/llama-3.3-70b-versatile' },
  { id: 'anthropic', label: 'Anthropic', defaultModel: 'anthropic/claude-3-5-sonnet-latest' },
  { id: 'custom', label: 'Custom (LiteLLM)', defaultModel: 'openai/gpt-4o-mini' },
] as const;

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
  const [settingsOpen, setSettingsOpen] = useState(true);
  const [llmMode, setLlmMode] = useState<'ollama' | 'api_key'>('ollama');
  const [ollamaModel, setOllamaModel] = useState('ollama_chat/qwen3:8b');
  const [ollamaUrl, setOllamaUrl] = useState('http://localhost:11434');
  const [provider, setProvider] = useState<string>('gemini');
  const [externalModel, setExternalModel] = useState('gemini/gemini-2.5-flash');
  const [apiKey, setApiKey] = useState('');
  const [showKey, setShowKey] = useState(false);

  const effectiveInput = aiPrefillPrompt ?? input;

  const chatMutation = useMutation({
    mutationFn: (message: string) =>
      api.aiChat({
        account_id: activeAccountId || undefined,
        region: activeRegion || undefined,
        message,
        llm_mode: llmMode,
        llm_provider: llmMode === 'ollama' ? 'ollama' : provider,
        llm_model: llmMode === 'ollama' ? ollamaModel.trim() : externalModel.trim(),
        llm_api_key: llmMode === 'api_key' ? apiKey.trim() : undefined,
        ollama_base_url: llmMode === 'ollama' ? ollamaUrl.trim() : undefined,
      }),
    onSuccess: (res) => {
      setTurns((prev) => [
        ...prev,
        { role: 'assistant', text: res.reply, meta: res },
      ]);
    },
  });

  if (!aiDrawerOpen) return null;

  const handleProviderChange = (nextProvider: string) => {
    setProvider(nextProvider);
    const found = EXTERNAL_PROVIDERS.find((p) => p.id === nextProvider);
    if (found) setExternalModel(found.defaultModel);
  };

  const send = (text: string) => {
    const trimmed = text.trim();
    if (!trimmed || chatMutation.isPending) return;
    setTurns((prev) => [...prev, { role: 'user', text: trimmed }]);
    setInput('');
    setAiPrefillPrompt(null);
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
              {llmMode === 'ollama' ? `Ollama · ${ollamaModel}` : `${provider} · ${externalModel}`}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={() => setSettingsOpen(!settingsOpen)}
            title="Configure AI Provider"
            className={`ui-press rounded p-1.5 ${
              settingsOpen
                ? 'bg-[#162032] text-[#FF9900]'
                : 'text-slate-400 hover:bg-[#162032] hover:text-slate-200'
            }`}
          >
            <Settings2 className="h-4 w-4" />
          </button>
          <button
            type="button"
            onClick={() => setAiDrawerOpen(false)}
            aria-label="Close AI Engineer"
            className="ui-press rounded p-1.5 text-slate-400 hover:bg-[#162032] hover:text-slate-200"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </div>

      {/* AI Provider & Mode Selector */}
      {settingsOpen && (
        <div className="space-y-2.5 border-b border-[#1E2D42] bg-[#0B111B]/70 px-4 py-3 text-xs">
          <div className="grid grid-cols-2 gap-1.5 rounded-md border border-[#24344D] bg-[#131C2B] p-1">
            <button
              type="button"
              onClick={() => setLlmMode('ollama')}
              className={`ui-press flex h-7 items-center justify-center gap-1.5 rounded text-[11px] font-medium ${
                llmMode === 'ollama'
                  ? 'bg-[#1E2D42] text-white'
                  : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              <Cpu className="h-3.5 w-3.5 text-[#38BDF8]" />
              Ollama (Local)
            </button>
            <button
              type="button"
              onClick={() => setLlmMode('api_key')}
              className={`ui-press flex h-7 items-center justify-center gap-1.5 rounded text-[11px] font-medium ${
                llmMode === 'api_key'
                  ? 'bg-[#1E2D42] text-white'
                  : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              <KeyRound className="h-3.5 w-3.5 text-[#FF9900]" />
              External API Key
            </button>
          </div>

          {llmMode === 'ollama' ? (
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="mb-1 block text-[11px] text-slate-400">Model</label>
                <input
                  value={ollamaModel}
                  onChange={(e) => setOllamaModel(e.target.value)}
                  placeholder="ollama_chat/qwen3:8b"
                  className="h-7 w-full rounded border border-[#24344D] bg-[#131C2B] px-2 font-mono text-[11px] text-slate-100 outline-none focus:border-[#FF9900]"
                />
              </div>
              <div>
                <label className="mb-1 block text-[11px] text-slate-400">Ollama URL</label>
                <input
                  value={ollamaUrl}
                  onChange={(e) => setOllamaUrl(e.target.value)}
                  placeholder="http://localhost:11434"
                  className="h-7 w-full rounded border border-[#24344D] bg-[#131C2B] px-2 font-mono text-[11px] text-slate-100 outline-none focus:border-[#FF9900]"
                />
              </div>
            </div>
          ) : (
            <div className="space-y-2">
              <div className="grid grid-cols-2 gap-2">
                <div>
                  <label className="mb-1 block text-[11px] text-slate-400">Provider</label>
                  <select
                    value={provider}
                    onChange={(e) => handleProviderChange(e.target.value)}
                    className="h-7 w-full rounded border border-[#24344D] bg-[#131C2B] px-2 text-[11px] text-slate-100 outline-none focus:border-[#FF9900]"
                  >
                    {EXTERNAL_PROVIDERS.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.label}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="mb-1 block text-[11px] text-slate-400">Model ID</label>
                  <input
                    value={externalModel}
                    onChange={(e) => setExternalModel(e.target.value)}
                    placeholder="gemini/gemini-2.5-flash"
                    className="h-7 w-full rounded border border-[#24344D] bg-[#131C2B] px-2 font-mono text-[11px] text-slate-100 outline-none focus:border-[#FF9900]"
                  />
                </div>
              </div>
              <div>
                <label className="mb-1 block text-[11px] text-slate-400">
                  API Key <span className="text-slate-500">(memory-only, never stored)</span>
                </label>
                <div className="relative">
                  <input
                    type={showKey ? 'text' : 'password'}
                    value={apiKey}
                    onChange={(e) => setApiKey(e.target.value)}
                    placeholder="Paste Gemini / OpenRouter / OpenAI / Groq key..."
                    className="h-7 w-full rounded border border-[#24344D] bg-[#131C2B] pl-2.5 pr-8 font-mono text-[11px] text-slate-100 placeholder:text-slate-500 outline-none focus:border-[#FF9900]"
                  />
                  <button
                    type="button"
                    onClick={() => setShowKey(!showKey)}
                    aria-label={showKey ? 'Hide API key' : 'Show API key'}
                    className="absolute right-1.5 top-1 rounded p-0.5 text-slate-400 hover:text-slate-200"
                  >
                    {showKey ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
                  </button>
                </div>
              </div>
            </div>
          )}
        </div>
      )}

      <div className="flex-1 space-y-3 overflow-y-auto p-4 text-xs">
        {turns.length === 0 && (
          <div className="space-y-2">
            <p className="text-slate-400">
              Ask me to explain your discovered topology, audit security, find unused
              resources, or draft a new stack:
            </p>
            <div className="flex flex-wrap gap-1.5">
              {QUICK_PROMPTS.map((p) => (
                <button
                  key={p}
                  onClick={() => send(p)}
                  className="ui-press ui-hover-surface rounded-md border border-[#24344D] bg-[#162032] px-2.5 py-1.5 text-left text-[11px] text-slate-300 hover:text-white"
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
                ? 'ml-8 border-sky-800/60 bg-sky-950/30 text-slate-100'
                : 'mr-4 border-[#24344D] bg-[#162032] text-slate-200'
            }`}
          >
            {t.meta && (
              <div className="mb-1.5 flex items-center justify-between gap-2 text-[11px] font-medium">
                <span className="flex items-center gap-1.5 text-[#38BDF8]">
                  <Sparkles className="h-3 w-3" />
                  <span>{t.meta.agent}</span>
                </span>
                <span
                  className={`rounded px-1.5 py-0.5 font-mono text-[10px] ${
                    t.meta.used_llm
                      ? 'bg-emerald-950/60 text-emerald-300 ring-1 ring-emerald-700/50'
                      : 'bg-slate-800 text-slate-400'
                  }`}
                >
                  {t.meta.used_llm ? 'LLM' : 'Fallback'}
                </span>
              </div>
            )}
            <div className="whitespace-pre-wrap leading-relaxed">{t.text}</div>

            {(t.meta?.findings || []).length > 0 && (
              <div className="mt-2.5 space-y-1.5 border-t border-[#1E2D42] pt-2">
                {t.meta!.findings.map((f, i) => (
                  <div
                    key={i}
                    className="rounded border border-[#24344D] bg-[#0B111B] p-2 text-[11px]"
                  >
                    <div className="font-semibold text-[#FF9900]">
                      [{f.severity.toUpperCase()}] {f.title}
                    </div>
                    <div className="mt-0.5 text-slate-400">{f.recommendation}</div>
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
          <div className="flex items-center gap-2 text-slate-400">
            <Loader2 className="h-3.5 w-3.5 animate-spin text-[#FF9900]" />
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
          send(effectiveInput);
        }}
        className="flex gap-2 border-t border-[#1E2D42] p-3"
      >
        <input
          value={effectiveInput}
          onChange={(e) => {
            if (aiPrefillPrompt !== null) setAiPrefillPrompt(null);
            setInput(e.target.value);
          }}
          placeholder="Ask AI Cloud Engineer..."
          className="h-9 flex-1 rounded-md border border-[#24344D] bg-[#131C2B] px-3 text-xs text-slate-100 placeholder:text-slate-500 outline-none focus:border-[#FF9900]"
        />
        <button
          type="submit"
          disabled={!effectiveInput.trim() || chatMutation.isPending}
          className="ui-press flex h-9 w-9 items-center justify-center rounded-md bg-[#FF9900] text-slate-950 hover:bg-[#FFB033] disabled:opacity-50"
        >
          <Send className="h-3.5 w-3.5" />
        </button>
      </form>
    </aside>
  );
}
