import { create } from 'zustand';

interface AuthState {
  accessToken: string | null;
  role: string | null;
  name: string | null;
  email: string | null;
  setTokens: (access: string, refresh: string, role: string, name?: string, email?: string) => void;
  logout: () => void;
}

export const useAuth = create<AuthState>((set) => ({
  accessToken: localStorage.getItem('access_token'),
  role: localStorage.getItem('role'),
  name: localStorage.getItem('user_name'),
  email: localStorage.getItem('user_email'),

  setTokens: (access, refresh, role, name = '', email = '') => {
    localStorage.setItem('access_token', access);
    localStorage.setItem('refresh_token', refresh);
    localStorage.setItem('role', role);
    if (name) localStorage.setItem('user_name', name);
    if (email) localStorage.setItem('user_email', email);
    set({ accessToken: access, role, name: name || null, email: email || null });
  },

  logout: () => {
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    localStorage.removeItem('role');
    localStorage.removeItem('user_name');
    localStorage.removeItem('user_email');
    set({ accessToken: null, role: null, name: null, email: null });
  },
}));
