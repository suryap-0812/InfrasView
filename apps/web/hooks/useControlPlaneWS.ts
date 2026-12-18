'use client';

import { useEffect } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { api, API_BASE } from '@/lib/api';
import { useExplorerStore } from '@/store/useExplorerStore';

export function useControlPlaneWS() {
  const queryClient = useQueryClient();
  const setWsConnected = useExplorerStore((s) => s.setWsConnected);

  useEffect(() => {
    const wsUrl = API_BASE.replace(/^http/, 'ws') + '/api/v1/ws';
    let ws: WebSocket | null = null;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    let unmounted = false;

    const connect = async () => {
      if (unmounted) return;
      let targetUrl = wsUrl;
      try {
        const { ticket } = await api.getWSTicket();
        if (ticket) {
          targetUrl += `?ticket=${encodeURIComponent(ticket)}`;
        }
      } catch {
        // Fall back to plain /api/v1/ws (succeeds in AUTH_MODE=local; retries on close in jwt mode)
      }
      if (unmounted) return;
      const socket = new WebSocket(targetUrl);
      ws = socket;

      socket.onopen = () => {
        if (unmounted) {
          socket.close();
          return;
        }
        setWsConnected(true);
      };
      socket.onclose = () => {
        if (unmounted) return;
        setWsConnected(false);
        reconnectTimer = setTimeout(connect, 3000);
      };
      socket.onerror = () => {
        if (!unmounted && socket.readyState === WebSocket.OPEN) {
          socket.close();
        }
      };
      socket.onmessage = (ev) => {
        if (unmounted) return;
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

    // Short delay prevents React StrictMode double-mount from closing an unestablished WS
    const initialTimer = setTimeout(() => {
      void connect();
    }, 50);
    return () => {
      unmounted = true;
      clearTimeout(initialTimer);
      if (reconnectTimer) clearTimeout(reconnectTimer);
      if (ws) {
        if (ws.readyState === WebSocket.OPEN) {
          ws.close();
        }
        // If CONNECTING, onopen will close it cleanly once established
      }
    };
  }, [queryClient, setWsConnected]);
}
