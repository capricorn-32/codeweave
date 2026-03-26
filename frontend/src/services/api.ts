import axios from 'axios';
import { useAuthStore } from '../store/auth';
import { normalizeAuthToken } from '../shared/utils/authToken';

const API_URL_FALLBACK = 'http://localhost:8080/api/v1';
const WS_URL_FALLBACK = 'http://localhost:8080';

const resolveHostAwareUrl = (rawUrl: string): string => {
  if (typeof window === 'undefined') {
    return rawUrl;
  }

  try {
    const parsed = new URL(rawUrl);
    const isLocalAlias = parsed.hostname === 'localhost' || parsed.hostname === '127.0.0.1';
    if (!isLocalAlias) {
      return parsed.toString();
    }

    const pageHost = window.location.hostname;
    if (!pageHost || pageHost === 'localhost' || pageHost === '127.0.0.1') {
      return parsed.toString();
    }

    parsed.hostname = pageHost;
    return parsed.toString();
  } catch {
    return rawUrl;
  }
};

const API_URL = resolveHostAwareUrl(process.env.REACT_APP_API_URL || API_URL_FALLBACK);
const WS_BASE_URL = resolveHostAwareUrl(process.env.REACT_APP_WS_URL || WS_URL_FALLBACK);

export interface Collaborator {
  id: string;
  user_id: string;
  username: string;
  email: string;
  avatar_url?: string;
  role: 'owner' | 'editor' | 'viewer';
  joined_at: string;
}

export interface ApiErrorResponse {
  error?: string;
}

export interface User {
  id: string;
  email: string;
  username: string;
  avatar_url?: string;
  created_at: string;
  updated_at: string;
}

export interface AuthResponse {
  user: User;
  access_token: string;
  refresh_token: string;
}

export interface Session {
  id: string;
  name: string;
  owner_id: string;
  description: string;
  is_public: boolean;
  created_at: string;
  updated_at: string;
}

export interface File {
  id: string;
  session_id: string;
  name: string;
  language: string;
  content: string;
  created_at: string;
  updated_at: string;
}

export interface CompileResponse {
  success: boolean;
  output: string;
  error?: string;
  time: number;
}

export interface PresenceUser {
  user_id: string;
  username: string;
}

export interface SessionPresence {
  connected_count: number;
  users: PresenceUser[];
}

const client = axios.create({
  baseURL: API_URL,
});

client.interceptors.request.use((config) => {
  const token = normalizeAuthToken(useAuthStore.getState().accessToken || localStorage.getItem('accessToken'));
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const apiService = {
  auth: {
    signup: (email: string, username: string, password: string) =>
      client.post<AuthResponse>('/auth/signup', { email, username, password }),

    signin: (email: string, password: string) =>
      client.post<AuthResponse>('/auth/signin', { email, password }),

    me: () => client.get<User>('/auth/me'),
  },

  // Sessions
  createSession: (name: string, description: string, isPublic = true) =>
    client.post<Session>('/sessions', { name, description, is_public: isPublic }),
  
  listSessions: () =>
    client.get<Session[]>('/sessions'),
  
  getSession: (id: string) =>
    client.get<Session>(`/sessions/${id}`),

  listSessionPresence: () =>
    client.get<Record<string, SessionPresence>>('/sessions/presence'),

  getSessionPresence: (id: string) =>
    client.get<SessionPresence>(`/sessions/${id}/presence`),
  
  updateSession: (id: string, title: string, description: string) =>
    client.put(`/sessions/${id}`, { name: title, description }),
  
  deleteSession: (id: string) =>
    client.delete(`/sessions/${id}`),
  
  addCollaborator: (id: string, userId: string, role: 'owner' | 'editor' | 'viewer' = 'editor') =>
    client.post(`/sessions/${id}/collaborators`, { user_id: userId, role }),

  getCollaborators: (id: string) =>
    client.get<Collaborator[]>(`/sessions/${id}/collaborators`),

  // Files
  createFile: (sessionId: string, name: string, language: 'cpp' | 'python') =>
    client.post<File>(`/sessions/${sessionId}/files`, { name, language }),
  
  listFiles: (sessionId: string) =>
    client.get<File[]>(`/sessions/${sessionId}/files`),
  
  getFile: (sessionId: string, fileId: string) =>
    client.get<File>(`/sessions/${sessionId}/files/${fileId}`),
  
  updateFile: (sessionId: string, fileId: string, content: string) =>
    client.put(`/sessions/${sessionId}/files/${fileId}`, { content }),
  
  deleteFile: (sessionId: string, fileId: string) =>
    client.delete(`/sessions/${sessionId}/files/${fileId}`),

  listFileVersions: (sessionId: string, fileId: string) =>
    client.get(`/sessions/${sessionId}/files/${fileId}/versions`),

  // Compilation & Execution
  compile: (sessionId: string, language: 'cpp' | 'python', code: string, input = '') =>
    client.post<CompileResponse>(`/sessions/${sessionId}/compile/${language}`, { language, code, input }),

  // WebSocket URL builder for collaboration
  websocketUrl: (sessionId: string, token: string, username?: string, clientId?: string) => {
    const base = WS_BASE_URL.replace(/^http/, 'ws').replace(/\/+$/, '');
    const encodedName = encodeURIComponent(username || 'anonymous');
    const encodedClientId = encodeURIComponent(clientId || 'anonymous-client');
    const normalizedToken = normalizeAuthToken(token) || '';
    return `${base}/ws/${sessionId}?token=${encodeURIComponent(normalizedToken)}&username=${encodedName}&client_id=${encodedClientId}`;
  },
};

export const getApiErrorMessage = (error: any, fallback: string): string => {
  return error?.response?.data?.error || fallback;
};
