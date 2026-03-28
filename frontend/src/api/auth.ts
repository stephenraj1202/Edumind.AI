import { apiClient } from './client';

export interface TokenPair {
  access_token: string;
  refresh_token: string;
}

export const register = (email: string, password: string, role: string, name: string) =>
  apiClient.post<TokenPair>('/auth/register', { email, password, role, name });

export const login = (email: string, password: string) =>
  apiClient.post<TokenPair>('/auth/login', { email, password });

export const refresh = (refreshToken: string) =>
  apiClient.post<TokenPair>('/auth/refresh', { refresh_token: refreshToken });
