import axios from 'axios';
import { API_URL } from '../../../config';
import { useAuthStore } from '../../auth/store/authStore';
import { File } from '../types';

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

export const filesService = {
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
};
