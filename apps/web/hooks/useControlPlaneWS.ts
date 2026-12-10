'use client';

import { useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { API_BASE } from '@/lib/api';
import { useExplorerStore } from '@/store/useExplorerStore';

export function useControlPlaneWS() {
  const queryClient = useQueryClient();
  const setWsConnected = useExplorerStore((s) => s.setWsConnected);

  useEffect(() => {
    const wsUrl = API_BASE.replace(/^http/, 'ws') + '/api/v1/ws';
    let ws: WebSocket | null = null;
    let timer: ReturnType<typeof setTimeout> | null = null;
    let unmounted = false;

    const connect = () => {
      if (unmounted) return;
      ws = new WebSocket(wsUrl);

      ws.onopen = () => setWsConnected(true);
      ws.onclose = () => {
        setWsConnected(false);
        if (!unmounted) {
          timer = setTimeout(connect, 3000);
        }
      };
      ws.onerror = () => {
        ws?.close();
      };
      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data);
          if (msg.type === 'discovery.updated') {
            queryClient.invalidateQueries({ queryKey: ['graph'] });
            queryClient.invalidateQueries({ queryKey: ['accounts'] });
            queryClient.invalidateQueries({ queryKey: ['resource'] });
          } else if (msg.type === 'account.connected') {
            queryClient.invalidateQueries({ queryKey: ['accounts'] });
          }
        } catch {
          // ignore malformed messages
        }
      };
    };

    connect();
    return () => {
      unmounted = true;
      if (timer) clearTimeout(timer);
      ws?.close();
    };
  }, [queryClient, setWsConnected]);
}
