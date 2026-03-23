import axios from 'axios';
import { API_URL } from '../../../config';
import { useAuthStore } from '../../auth/store/authStore';
import { Session, SessionPresence } from '../types';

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

export const dashboardService = {
  createSession: (name: string, description: string, isPublic = true) =>
    client.post<Session>('/sessions', { name, description, is_public: isPublic }),

  listSessions: () =>
    client.get<Session[]>('/sessions'),

  listSessionPresence: () =>
    client.get<Record<string, SessionPresence>>('/sessions/presence'),

  deleteSession: (id: string) =>
    client.delete(`/sessions/${id}`),
};
