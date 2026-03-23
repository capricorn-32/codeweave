import { useEffect, useRef, useState } from 'react';
import { editorService } from '../services/editor';

const generateClientId = (): string => {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }

  return `client-${Date.now()}-${Math.random().toString(16).slice(2)}`;
};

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
  const clientIdRef = useRef<string>(generateClientId());
  const reconnectTimerRef = useRef<number | null>(null);
  const reconnectAttemptsRef = useRef(0);
  const closedByEffectRef = useRef(false);

  useEffect(() => {
    if (!sessionId || !token) {
      setConnected(false);
      return;
    }

    if (isJwtExpired(token)) {
      setConnected(false);
      return;
    }

    let isActive = true;
    let ws: WebSocket | null = null;

    const clearReconnectTimer = () => {
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
    };

    const scheduleReconnect = () => {
      if (!isActive || closedByEffectRef.current) {
        return;
      }

      clearReconnectTimer();
      const attempt = reconnectAttemptsRef.current;
      const backoffMs = Math.min(5000, 400 * Math.pow(2, attempt));

      reconnectTimerRef.current = window.setTimeout(() => {
        if (!isActive || closedByEffectRef.current) {
          return;
        }

        reconnectAttemptsRef.current = Math.min(reconnectAttemptsRef.current + 1, 8);
        connect();
      }, backoffMs);
    };

    const connect = () => {
      if (!isActive || closedByEffectRef.current) {
        return;
      }

      const wsUrl = toBrowserCompatibleWsUrl(editorService.websocketUrl(sessionId, token, username, clientIdRef.current));
      ws = new WebSocket(wsUrl);
      setSocket(ws);

      ws.onopen = () => {
        if (!isActive) return;
        reconnectAttemptsRef.current = 0;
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
        scheduleReconnect();
      };

      ws.onerror = () => {
        if (!isActive) return;
        setConnected(false);
      };
    };

    closedByEffectRef.current = false;
    reconnectAttemptsRef.current = 0;

    // Delay first connect to avoid StrictMode mount/unmount noise in dev.
    reconnectTimerRef.current = window.setTimeout(() => {
      connect();
    }, 50);

    return () => {
      isActive = false;
      closedByEffectRef.current = true;
      clearReconnectTimer();
      setConnected(false);
      if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
        ws.close();
      }
      setSocket(null);
    };
  }, [sessionId, token, username]);

  const send = (message: any) => {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify(message));
    }
  };

  return { socket, messages, connected, send, clientId: clientIdRef.current };
};
