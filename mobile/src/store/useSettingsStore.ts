import AsyncStorage from '@react-native-async-storage/async-storage';
import { create } from 'zustand';
import { createJSONStorage, persist } from 'zustand/middleware';

import { Color, Difficulty } from '@/services/api/types';

export type ThemePreference = 'light' | 'dark' | 'system';

interface SettingsState {
  themePreference: ThemePreference;
  soundEnabled: boolean;
  hapticsEnabled: boolean;
  showMoveHints: boolean;
  defaultDifficulty: Difficulty;
  preferredColor: Color;

  setThemePreference: (pref: ThemePreference) => void;
  toggleSound: () => void;
  toggleHaptics: () => void;
  toggleMoveHints: () => void;
  setDefaultDifficulty: (d: Difficulty) => void;
  setPreferredColor: (c: Color) => void;
}

/**
 * Global, persisted user preferences. Persisting locally keeps settings (and
 * theme) available instantly on launch and fully offline.
 */
export const useSettingsStore = create<SettingsState>()(
  persist(
    (set) => ({
      themePreference: 'system',
      soundEnabled: true,
      hapticsEnabled: true,
      showMoveHints: true,
      defaultDifficulty: 'intermediate',
      preferredColor: 'white',

      setThemePreference: (themePreference) => set({ themePreference }),
      toggleSound: () => set((s) => ({ soundEnabled: !s.soundEnabled })),
      toggleHaptics: () => set((s) => ({ hapticsEnabled: !s.hapticsEnabled })),
      toggleMoveHints: () => set((s) => ({ showMoveHints: !s.showMoveHints })),
      setDefaultDifficulty: (defaultDifficulty) => set({ defaultDifficulty }),
      setPreferredColor: (preferredColor) => set({ preferredColor }),
    }),
    {
      name: 'chessai-settings',
      storage: createJSONStorage(() => AsyncStorage),
    },
  ),
);
