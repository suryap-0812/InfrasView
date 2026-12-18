'use client';

import { useControlPlaneWS } from '@/hooks/useControlPlaneWS';
import { TopBar } from './TopBar';
import { InfraCanvas } from '@/components/canvas/InfraCanvas';
import { ResourceInspector } from '@/components/inspector/ResourceInspector';
import { ConnectAccountModal } from '@/components/accounts/ConnectAccountModal';
import { BuilderView } from '@/components/builder/BuilderView';
import { IntelligenceView } from '@/components/intelligence/IntelligenceView';
import { AiEngineerDrawer } from '@/components/ai/AiEngineerDrawer';
import { useExplorerStore } from '@/store/useExplorerStore';

export function ExplorerShell() {
  useControlPlaneWS();
  const mode = useExplorerStore((s) => s.mode);

  return (
    <div className="flex h-screen w-screen flex-col overflow-hidden bg-[#0B111B] text-slate-100">
      <TopBar />
      <main className="flex min-h-0 flex-1 overflow-hidden">
        {mode === 'builder' ? (
          <BuilderView />
        ) : mode === 'intelligence' ? (
          <IntelligenceView />
        ) : (
          <>
            <div className="min-w-0 flex-1">
              <InfraCanvas />
            </div>
            <ResourceInspector />
          </>
        )}
        <AiEngineerDrawer />
      </main>
      <ConnectAccountModal />
    </div>
  );
}
