import create from 'zustand';
import { authService, setupAuthInterceptor } from '../services/auth';
import { User } from '../../../shared/types';
import { normalizeAuthToken } from '../../../shared/utils/authToken';

interface AuthStore {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
  initializing: boolean;
  signup: (email: string, password: string, username: string) => Promise<void>;
  signin: (email: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  loadUser: () => Promise<void>;
}

export const useAuthStore = create<AuthStore>((set, get) => {
  // Setup auth interceptor once during store creation
  setupAuthInterceptor(() => get().accessToken);

  return {
    user: null,
    accessToken: normalizeAuthToken(localStorage.getItem('accessToken')),
    refreshToken: normalizeAuthToken(localStorage.getItem('refreshToken')),
    initializing: true,

    signup: async (email: string, password: string, username: string) => {
      const response = await authService.signup(email, username, password);
      set({
        user: response.data.user,
        accessToken: response.data.access_token,
        refreshToken: response.data.refresh_token,
        initializing: false,
      });
      localStorage.setItem('accessToken', response.data.access_token);
      localStorage.setItem('refreshToken', response.data.refresh_token);
    },

    signin: async (email: string, password: string) => {
      const response = await authService.signin(email, password);
      set({
        user: response.data.user,
        accessToken: response.data.access_token,
        refreshToken: response.data.refresh_token,
        initializing: false,
      });
      localStorage.setItem('accessToken', response.data.access_token);
      localStorage.setItem('refreshToken', response.data.refresh_token);
    },

    logout: async () => {
      set({ user: null, accessToken: null, refreshToken: null, initializing: false });
      localStorage.removeItem('accessToken');
      localStorage.removeItem('refreshToken');
    },

    loadUser: async () => {
      const token = normalizeAuthToken(localStorage.getItem('accessToken'));
      if (token) {
        localStorage.setItem('accessToken', token);
        set({ accessToken: token });
        try {
          const meResponse = await authService.me();
          set({ user: meResponse.data, initializing: false });
          return;
        } catch {
          localStorage.removeItem('accessToken');
          localStorage.removeItem('refreshToken');
        }
      }

      set({ user: null, accessToken: null, refreshToken: null, initializing: false });
    },
  };
});
