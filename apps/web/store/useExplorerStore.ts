import { create } from 'zustand';
import type { InfraSpec } from '@/lib/types';

interface ExplorerState {
  mode: 'explorer' | 'builder';
  activeAccountId: string;
  activeRegion: string;
  serviceFilter: string;
  searchQuery: string;
  selectedResourceId: string | null;
  connectModalOpen: boolean;
  aiDrawerOpen: boolean;
  pendingBuilderSpec: InfraSpec | null;
  wsConnected: boolean;

  setMode: (mode: 'explorer' | 'builder') => void;
  setActiveAccountId: (id: string) => void;
  setActiveRegion: (region: string) => void;
  setServiceFilter: (service: string) => void;
  setSearchQuery: (q: string) => void;
  setSelectedResourceId: (id: string | null) => void;
  setConnectModalOpen: (open: boolean) => void;
  setAiDrawerOpen: (open: boolean) => void;
  setPendingBuilderSpec: (spec: InfraSpec | null) => void;
  setWsConnected: (connected: boolean) => void;
}

export const useExplorerStore = create<ExplorerState>((set) => ({
  mode: 'explorer',
  activeAccountId: '',
  activeRegion: '',
  serviceFilter: 'all',
  searchQuery: '',
  selectedResourceId: null,
  connectModalOpen: false,
  aiDrawerOpen: false,
  pendingBuilderSpec: null,
  wsConnected: false,

  setMode: (mode) => set({ mode }),
  setActiveAccountId: (activeAccountId) => set({ activeAccountId }),
  setActiveRegion: (activeRegion) => set({ activeRegion }),
  setServiceFilter: (serviceFilter) => set({ serviceFilter }),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
  setSelectedResourceId: (selectedResourceId) => set({ selectedResourceId }),
  setConnectModalOpen: (connectModalOpen) => set({ connectModalOpen }),
  setAiDrawerOpen: (aiDrawerOpen) => set({ aiDrawerOpen }),
  setPendingBuilderSpec: (pendingBuilderSpec) => set({ pendingBuilderSpec }),
  setWsConnected: (wsConnected) => set({ wsConnected }),
}));
