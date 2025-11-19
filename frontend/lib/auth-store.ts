import { create } from 'zustand';
import { User, AuthResponse, LoginRequest, RegisterRequest } from '@/types/auth';
import api, { setTokens, clearTokens } from '@/lib/api';
import { jwtDecode } from 'jwt-decode';

interface AuthState {
  user: User | null;
  loading: boolean;
  error: string | null;
  isAuthenticated: boolean;
  login: (credentials: LoginRequest) => Promise<void>;
  register: (data: RegisterRequest) => Promise<void>;
  logout: () => void;
  checkAuth: () => void;
  clearError: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  loading: false,
  error: null,
  isAuthenticated: false,

  login: async (credentials: LoginRequest) => {
    set({ loading: true, error: null });
    try {
      const response = await api.post<AuthResponse>('/auth/login', credentials);
      const { user, access_token, refresh_token } = response.data;

      setTokens(access_token, refresh_token);
      localStorage.setItem('user', JSON.stringify(user));

      set({
        user,
        isAuthenticated: true,
        loading: false,
        error: null,
      });
    } catch (error: any) {
      const errorMessage = error.response?.data?.message || 'Login failed';
      set({
        error: errorMessage,
        loading: false,
        isAuthenticated: false,
      });
      throw error;
    }
  },

  register: async (data: RegisterRequest) => {
    set({ loading: true, error: null });
    try {
      const response = await api.post<AuthResponse>('/auth/register', data);
      const { user, access_token, refresh_token } = response.data;

      setTokens(access_token, refresh_token);
      localStorage.setItem('user', JSON.stringify(user));

      set({
        user,
        isAuthenticated: true,
        loading: false,
        error: null,
      });
    } catch (error: any) {
      const errorMessage = error.response?.data?.message || 'Registration failed';
      set({
        error: errorMessage,
        loading: false,
        isAuthenticated: false,
      });
      throw error;
    }
  },

  logout: () => {
    clearTokens();
    set({
      user: null,
      isAuthenticated: false,
      error: null,
    });
  },

  checkAuth: () => {
    if (typeof window === 'undefined') return;

    const userStr = localStorage.getItem('user');
    const accessToken = localStorage.getItem('access_token');

    if (userStr && accessToken) {
      try {
        // Check if token is expired
        const decoded: any = jwtDecode(accessToken);
        const currentTime = Date.now() / 1000;

        if (decoded.exp < currentTime) {
          // Token expired, logout
          clearTokens();
          set({ user: null, isAuthenticated: false });
          return;
        }

        const user = JSON.parse(userStr);
        set({ user, isAuthenticated: true });
      } catch (error) {
        clearTokens();
        set({ user: null, isAuthenticated: false });
      }
    }
  },

  clearError: () => set({ error: null }),
}));
