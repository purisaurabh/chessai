import axios, { AxiosError, AxiosInstance } from 'axios';

import { env } from '@/config/env';

import { ApiEnvelope, ApiErrorBody } from './types';

/**
 * ApiError is a normalized error surfaced to the UI layer so screens can show
 * consistent, user-friendly messages regardless of transport failure mode.
 */
export class ApiError extends Error {
  code: string;
  status: number;
  fields?: Record<string, unknown>;

  constructor(message: string, code: string, status: number, fields?: Record<string, unknown>) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.fields = fields;
  }
}

let authToken: string | null = null;

/** setAuthToken sets (or clears) the bearer token used for protected calls. */
export function setAuthToken(token: string | null) {
  authToken = token;
}

const instance: AxiosInstance = axios.create({
  baseURL: env.apiBaseUrl + env.apiPrefix,
  timeout: env.requestTimeoutMs,
  headers: { 'Content-Type': 'application/json' },
});

instance.interceptors.request.use((config) => {
  if (authToken) {
    config.headers.Authorization = `Bearer ${authToken}`;
  }
  return config;
});

function normalizeError(error: unknown): ApiError {
  const axiosErr = error as AxiosError<ApiErrorBody>;

  if (axiosErr.response) {
    const body = axiosErr.response.data;
    if (body?.error) {
      return new ApiError(
        body.error.message,
        body.error.code,
        axiosErr.response.status,
        body.error.fields,
      );
    }
    return new ApiError('Unexpected server error', 'SERVER_ERROR', axiosErr.response.status);
  }

  if (axiosErr.code === 'ECONNABORTED') {
    return new ApiError('The request timed out. Please try again.', 'TIMEOUT', 0);
  }

  return new ApiError('Cannot reach the server. Check your connection.', 'NETWORK_ERROR', 0);
}

/** request performs a typed call and unwraps the standard success envelope. */
export async function request<T>(
  method: 'get' | 'post' | 'patch' | 'put' | 'delete',
  url: string,
  body?: unknown,
): Promise<T> {
  try {
    const res = await instance.request<ApiEnvelope<T>>({ method, url, data: body });
    return res.data.data;
  } catch (err) {
    throw normalizeError(err);
  }
}

export const apiClient = { request, setAuthToken };
