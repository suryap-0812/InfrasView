import { create } from 'zustand';
import type { InfraSpec } from '@/lib/types';

export type AppMode = 'explorer' | 'builder' | 'intelligence';

interface ExplorerState {
  mode: AppMode;
  activeAccountId: string;
  activeRegion: string;
  serviceFilter: string;
  searchQuery: string;
  groupedView: boolean;
  selectedResourceId: string | null;
  connectModalOpen: boolean;
  aiDrawerOpen: boolean;
  aiPrefillPrompt: string | null;
  pendingBuilderSpec: InfraSpec | null;
  wsConnected: boolean;

  setMode: (mode: AppMode) => void;
  setActiveAccountId: (id: string) => void;
  setActiveRegion: (region: string) => void;
  setServiceFilter: (service: string) => void;
  setSearchQuery: (q: string) => void;
  setGroupedView: (grouped: boolean) => void;
  setSelectedResourceId: (id: string | null) => void;
  setConnectModalOpen: (open: boolean) => void;
  setAiDrawerOpen: (open: boolean) => void;
  setAiPrefillPrompt: (prompt: string | null) => void;
  openAiWithPrompt: (prompt: string) => void;
  setPendingBuilderSpec: (spec: InfraSpec | null) => void;
  setWsConnected: (connected: boolean) => void;
}

export const useExplorerStore = create<ExplorerState>((set) => ({
  mode: 'explorer',
  activeAccountId: '',
  activeRegion: '',
  serviceFilter: 'all',
  searchQuery: '',
  groupedView: true,
  selectedResourceId: null,
  connectModalOpen: false,
  aiDrawerOpen: false,
  aiPrefillPrompt: null,
  pendingBuilderSpec: null,
  wsConnected: false,

  setMode: (mode) => set({ mode }),
  setActiveAccountId: (activeAccountId) => set({ activeAccountId }),
  setActiveRegion: (activeRegion) => set({ activeRegion }),
  setServiceFilter: (serviceFilter) => set({ serviceFilter }),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
  setGroupedView: (groupedView) => set({ groupedView }),
  setSelectedResourceId: (selectedResourceId) =>
    set((state) => ({
      selectedResourceId,
      aiDrawerOpen: selectedResourceId ? false : state.aiDrawerOpen,
    })),
  setConnectModalOpen: (connectModalOpen) => set({ connectModalOpen }),
  setAiDrawerOpen: (aiDrawerOpen) =>
    set((state) => ({
      aiDrawerOpen,
      selectedResourceId: aiDrawerOpen ? null : state.selectedResourceId,
    })),
  setAiPrefillPrompt: (aiPrefillPrompt) => set({ aiPrefillPrompt }),
  openAiWithPrompt: (prompt) =>
    set({ aiPrefillPrompt: prompt, aiDrawerOpen: true, selectedResourceId: null }),
  setPendingBuilderSpec: (pendingBuilderSpec) => set({ pendingBuilderSpec }),
  setWsConnected: (wsConnected) => set({ wsConnected }),
}));
