/**
 * Brand color palette. The app uses a premium "royal indigo + gold" identity
 * that stays consistent across light and dark modes.
 */

export const brand = {
  indigo: '#6C5CE7',
  indigoDark: '#5A4BD1',
  violet: '#8B7CF6',
  gold: '#F2C14E',
  goldDeep: '#E0A93B',
  emerald: '#2ECC71',
  ruby: '#E74C6F',
  amber: '#F39C12',
} as const;

export const boardColors = {
  light: '#EBECD0',
  dark: '#739552',
  selected: 'rgba(242, 193, 78, 0.55)',
  lastMove: 'rgba(108, 92, 231, 0.35)',
  moveHint: 'rgba(20, 20, 20, 0.22)',
  check: 'rgba(231, 76, 111, 0.75)',
} as const;

export type Palette = typeof brand;
