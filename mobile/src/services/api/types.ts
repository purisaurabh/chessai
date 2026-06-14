/** Shared API and domain types mirrored from the Go backend contracts. */

export type Color = 'white' | 'black';

export type Difficulty = 'beginner' | 'intermediate' | 'advanced' | 'expert';

export type GameStatus = 'active' | 'checkmate' | 'stalemate' | 'draw' | 'resigned' | 'abandoned';

export type GameResult = 'in_progress' | 'white_wins' | 'black_wins' | 'draw';

export interface Game {
  id: string;
  userId?: string;
  humanColor: Color;
  difficulty: Difficulty;
  status: GameStatus;
  result: GameResult;
  fen: string;
  pgn: string;
  moveCount: number;
  turnColor: Color;
  inCheck: boolean;
  capturedByYou: string[];
  capturedByAi: string[];
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
}

export interface Move {
  id: string;
  gameId: string;
  ply: number;
  color: Color;
  uci: string;
  san: string;
  fenAfter: string;
  isCapture: boolean;
  isCheck: boolean;
  isByEngine: boolean;
  createdAt: string;
}

export interface GameView {
  game: Game;
  moves: Move[];
  legalMoves: string[];
}

export interface Hint {
  uci: string;
  san: string;
  from: string;
  to: string;
  scoreCp: number;
  mateIn: number;
  depth: number;
}

export interface User {
  id: string;
  email: string;
  displayName: string;
  avatarUrl?: string;
  provider: 'email' | 'google';
  preferredColor: Color;
  defaultDifficulty: Difficulty;
  theme: string;
  notificationsOn: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface Statistics {
  userId: string;
  gamesPlayed: number;
  wins: number;
  losses: number;
  draws: number;
  winPercentage: number;
  avgDurationSec: number;
  favoriteOpening: string;
  currentStreak: number;
  updatedAt: string;
}

export interface TokenPair {
  accessToken: string;
  refreshToken: string;
  expiresAt: string;
}

export interface AuthResult {
  user: User;
  tokens: TokenPair;
}

/** Standard success envelope from the backend. */
export interface ApiEnvelope<T> {
  success: boolean;
  data: T;
}

/** Standard error envelope from the backend. */
export interface ApiErrorBody {
  success: false;
  error: {
    code: string;
    message: string;
    fields?: Record<string, unknown>;
  };
}
