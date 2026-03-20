import axios from 'axios';
import { useAuthStore } from '../store/auth';

const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api/v1';
const WS_BASE_URL = process.env.REACT_APP_WS_URL || 'http://localhost:8080';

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

const client = axios.create({
  baseURL: API_URL,
});

client.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken || localStorage.getItem('accessToken');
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
  websocketUrl: (sessionId: string, token: string, username?: string) => {
    const base = WS_BASE_URL.replace(/^http/, 'ws');
    const encodedName = encodeURIComponent(username || 'anonymous');
    return `${base}/ws/${sessionId}?token=${encodeURIComponent(token)}&username=${encodedName}`;
  },
};

export const getApiErrorMessage = (error: any, fallback: string): string => {
  return error?.response?.data?.error || fallback;
};
