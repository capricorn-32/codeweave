import axios from 'axios';
import { API_URL, WS_BASE_URL } from '../../../config';
import { useAuthStore } from '../../auth/store/authStore';
import { File, Collaborator, Session, SessionPresence, CompileResponse } from '../types';
import { normalizeAuthToken } from '../../../shared/utils/authToken';

export type { File, Collaborator, Session, SessionPresence, CompileResponse };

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

export const editorService = {
  // Sessions 
  getSession: (id: string) =>
    client.get<Session>(`/sessions/${id}`),

  listSessionPresence: () =>
    client.get<Record<string, SessionPresence>>('/sessions/presence'),

  getSessionPresence: (id: string) =>
    client.get<SessionPresence>(`/sessions/${id}/presence`),

  updateSession: (id: string, title: string, description: string) =>
    client.put(`/sessions/${id}`, { name: title, description }),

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
