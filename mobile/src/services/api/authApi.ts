import { request } from './client';
import { AuthResult, Statistics, User } from './types';

/** authApi centralizes authentication and profile calls. */
export const authApi = {
  register(email: string, password: string, displayName: string): Promise<AuthResult> {
    return request<AuthResult>('post', '/auth/register', { email, password, displayName });
  },

  login(email: string, password: string): Promise<AuthResult> {
    return request<AuthResult>('post', '/auth/login', { email, password });
  },

  me(): Promise<User> {
    return request<User>('get', '/me');
  },

  updateProfile(patch: Partial<User>): Promise<User> {
    return request<User>('patch', '/me', patch);
  },

  statistics(): Promise<Statistics> {
    return request<Statistics>('get', '/me/statistics');
  },
};
