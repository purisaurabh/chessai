import Constants from 'expo-constants';

/**
 * Centralized runtime configuration. The API base URL comes from app.json's
 * `extra.apiBaseUrl` and can be overridden per environment.
 *
 * Note for Android emulators: localhost refers to the emulator itself. Use
 * 10.0.2.2 (Android Emulator) or your machine's LAN IP for a physical device.
 */
const extra = (Constants.expoConfig?.extra ?? {}) as { apiBaseUrl?: string };

export const env = {
  apiBaseUrl: extra.apiBaseUrl ?? 'http://localhost:8080',
  apiPrefix: '/api/v1',
  requestTimeoutMs: 20000,
};
