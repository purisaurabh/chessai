import { brand, boardColors } from './palette';

export type ThemeMode = 'light' | 'dark';

export interface Theme {
  mode: ThemeMode;
  colors: {
    background: string;
    surface: string;
    surfaceAlt: string;
    card: string;
    primary: string;
    primaryDark: string;
    accent: string;
    text: string;
    textMuted: string;
    border: string;
    success: string;
    danger: string;
    warning: string;
    overlay: string;
    gradient: [string, string];
    board: typeof boardColors;
  };
  spacing: (n: number) => number;
  radius: { sm: number; md: number; lg: number; xl: number; pill: number };
  typography: {
    h1: number;
    h2: number;
    h3: number;
    body: number;
    caption: number;
    weights: { regular: '400'; medium: '500'; semibold: '600'; bold: '700' };
  };
  shadow: {
    sm: object;
    md: object;
    lg: object;
  };
}

const baseSpacing = (n: number) => n * 4;

const radius = { sm: 8, md: 12, lg: 18, xl: 28, pill: 999 };

const typography: Theme['typography'] = {
  h1: 32,
  h2: 24,
  h3: 19,
  body: 15,
  caption: 12,
  weights: { regular: '400', medium: '500', semibold: '600', bold: '700' },
};

export const lightTheme: Theme = {
  mode: 'light',
  colors: {
    background: '#F4F5FB',
    surface: '#FFFFFF',
    surfaceAlt: '#EEF0F8',
    card: '#FFFFFF',
    primary: brand.indigo,
    primaryDark: brand.indigoDark,
    accent: brand.gold,
    text: '#161A2B',
    textMuted: '#6B7280',
    border: '#E2E5F0',
    success: brand.emerald,
    danger: brand.ruby,
    warning: brand.amber,
    overlay: 'rgba(16, 17, 21, 0.45)',
    gradient: [brand.indigo, brand.violet],
    board: boardColors,
  },
  spacing: baseSpacing,
  radius,
  typography,
  shadow: {
    sm: {
      shadowColor: '#1B1F3B',
      shadowOpacity: 0.08,
      shadowRadius: 6,
      shadowOffset: { width: 0, height: 2 },
      elevation: 2,
    },
    md: {
      shadowColor: '#1B1F3B',
      shadowOpacity: 0.12,
      shadowRadius: 14,
      shadowOffset: { width: 0, height: 6 },
      elevation: 5,
    },
    lg: {
      shadowColor: '#1B1F3B',
      shadowOpacity: 0.18,
      shadowRadius: 24,
      shadowOffset: { width: 0, height: 12 },
      elevation: 10,
    },
  },
};

export const darkTheme: Theme = {
  ...lightTheme,
  mode: 'dark',
  colors: {
    background: '#0F1115',
    surface: '#171A21',
    surfaceAlt: '#1E222B',
    card: '#1A1E27',
    primary: brand.violet,
    primaryDark: brand.indigo,
    accent: brand.gold,
    text: '#F2F4FB',
    textMuted: '#9AA3B2',
    border: '#272C38',
    success: brand.emerald,
    danger: brand.ruby,
    warning: brand.amber,
    overlay: 'rgba(0, 0, 0, 0.6)',
    gradient: [brand.indigoDark, brand.violet],
    board: boardColors,
  },
  shadow: {
    sm: {
      shadowColor: '#000000',
      shadowOpacity: 0.4,
      shadowRadius: 6,
      shadowOffset: { width: 0, height: 2 },
      elevation: 2,
    },
    md: {
      shadowColor: '#000000',
      shadowOpacity: 0.5,
      shadowRadius: 14,
      shadowOffset: { width: 0, height: 6 },
      elevation: 5,
    },
    lg: {
      shadowColor: '#000000',
      shadowOpacity: 0.6,
      shadowRadius: 24,
      shadowOffset: { width: 0, height: 12 },
      elevation: 10,
    },
  },
};
