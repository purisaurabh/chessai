import React, { createContext, useContext, useMemo } from 'react';
import { useColorScheme } from 'react-native';

import { useSettingsStore } from '@/store/useSettingsStore';

import { darkTheme, lightTheme, Theme } from './theme';

const ThemeContext = createContext<Theme>(darkTheme);

/**
 * ThemeProvider resolves the active theme from the user's preference
 * (light/dark/system) combined with the OS color scheme.
 */
export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const preference = useSettingsStore((s) => s.themePreference);
  const systemScheme = useColorScheme();

  const theme = useMemo<Theme>(() => {
    const resolved = preference === 'system' ? (systemScheme ?? 'dark') : preference;
    return resolved === 'light' ? lightTheme : darkTheme;
  }, [preference, systemScheme]);

  return <ThemeContext.Provider value={theme}>{children}</ThemeContext.Provider>;
}

/** useTheme returns the active theme object. */
export function useTheme(): Theme {
  return useContext(ThemeContext);
}
