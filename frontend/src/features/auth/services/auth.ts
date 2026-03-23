import axios from 'axios';
import { API_URL } from '../../../config';
import { AuthResponse, User } from '../../../shared/types';

const client = axios.create({
  baseURL: API_URL,
});

// Auth interceptor will be added by store during initialization
export const setupAuthInterceptor = (getToken: () => string | null) => {
  client.interceptors.request.use((config) => {
    const token = getToken();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  });
};

export const authService = {
  signup: (email: string, username: string, password: string) =>
    client.post<AuthResponse>('/auth/signup', { email, username, password }),

  signin: (email: string, password: string) =>
    client.post<AuthResponse>('/auth/signin', { email, password }),

  me: () => client.get<User>('/auth/me'),
};
