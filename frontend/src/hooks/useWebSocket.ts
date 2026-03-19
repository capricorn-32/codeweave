import { useEffect, useState } from 'react';
import { apiService } from '../services/api';

const isJwtExpired = (token: string): boolean => {
  try {
    const payload = JSON.parse(atob(token.split('.')[1]));
    if (!payload?.exp) return false;
    return Date.now() >= payload.exp * 1000;
  } catch {
    return true;
  }
};

const toBrowserCompatibleWsUrl = (url: string): string => {
  try {
    const parsed = new URL(url);
    if (window.location.protocol === 'https:' && parsed.protocol === 'ws:') {
      parsed.protocol = 'wss:';
    }
    return parsed.toString();
  } catch {
    return url;
  }
};

export const useWebSocket = (sessionId: string, token: string | null, username?: string) => {
  const [socket, setSocket] = useState<WebSocket | null>(null);
  const [messages, setMessages] = useState<any[]>([]);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    if (!sessionId || !token) return;
    if (isJwtExpired(token)) {
      setConnected(false);
      return;
    }

    let isActive = true;
    let ws: WebSocket | null = null;

    // Delay connection so React StrictMode's transient first mount can clean up
    // before the socket is opened, avoiding interrupted-load noise in dev.
    const connectTimer = window.setTimeout(() => {
      if (!isActive) return;

      const wsUrl = toBrowserCompatibleWsUrl(apiService.websocketUrl(sessionId, token, username));
      ws = new WebSocket(wsUrl);

      ws.onopen = () => {
        if (!isActive) return;
        setConnected(true);
      };

      ws.onmessage = (event) => {
        if (!isActive) return;
        try {
          const message = JSON.parse(event.data);
          setMessages((prev) => [...prev, message]);
        } catch (e) {
          console.error('Failed to parse message:', e);
        }
      };

      ws.onclose = () => {
        if (!isActive) return;
        setConnected(false);
      };

      ws.onerror = () => {
        if (!isActive) return;
        setConnected(false);
      };

      setSocket(ws);
    }, 50);

    return () => {
      isActive = false;
      window.clearTimeout(connectTimer);
      setConnected(false);
      if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
        ws.close();
      }
    };
  }, [sessionId, token, username]);

  const send = (message: any) => {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify(message));
    }
  };

  return { socket, messages, connected, send };
};
