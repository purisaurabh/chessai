import { create } from 'zustand';

import { applyMoveLocal } from '@/features/game/lib/chessEngine';
import { ApiError } from '@/services/api/client';
import { gameApi } from '@/services/api/gameApi';
import { Color, Difficulty, GameView, Hint, Move } from '@/services/api/types';

interface GameState {
  view: GameView | null;
  loading: boolean;
  thinking: boolean;
  hinting: boolean;
  error: string | null;
  lastMove: { from: string; to: string } | null;
  hint: Hint | null;

  newGame: (color: Color, difficulty: Difficulty) => Promise<void>;
  loadGame: (id: string) => Promise<void>;
  submitMove: (uci: string) => Promise<void>;
  requestHint: () => Promise<void>;
  clearHint: () => void;
  resign: () => Promise<void>;
  changeDifficulty: (d: Difficulty) => Promise<void>;
  clear: () => void;
}

function lastMoveFromMoves(moves: Move[]): { from: string; to: string } | null {
  const last = moves[moves.length - 1];
  if (!last) return null;
  return { from: last.uci.slice(0, 2), to: last.uci.slice(2, 4) };
}

function messageFromError(err: unknown): string {
  if (err instanceof ApiError) return err.message;
  return 'Something went wrong. Please try again.';
}

/** Holds the active game and exposes async actions backed by the service layer. */
export const useGameStore = create<GameState>((set, get) => ({
  view: null,
  loading: false,
  thinking: false,
  hinting: false,
  error: null,
  lastMove: null,
  hint: null,

  newGame: async (color, difficulty) => {
    set({ loading: true, error: null, view: null, lastMove: null, hint: null });
    try {
      const view = await gameApi.create(color, difficulty);
      set({ view, lastMove: lastMoveFromMoves(view.moves) });
    } catch (err) {
      set({ error: messageFromError(err) });
      throw err;
    } finally {
      set({ loading: false });
    }
  },

  loadGame: async (id) => {
    set({ loading: true, error: null, hint: null });
    try {
      const view = await gameApi.get(id);
      set({ view, lastMove: lastMoveFromMoves(view.moves) });
    } catch (err) {
      set({ error: messageFromError(err) });
      throw err;
    } finally {
      set({ loading: false });
    }
  },

  submitMove: async (uci) => {
    const current = get().view;
    if (!current) return;

    // Optimistically render the human's own move immediately so the board feels
    // instant while the server validates and the AI "thinks". The authoritative
    // server response replaces this provisional state below.
    try {
      const local = applyMoveLocal(current.game.fen, uci);
      const provisionalMove: Move = {
        id: `optimistic-${Date.now()}`,
        gameId: current.game.id,
        ply: current.game.moveCount + 1,
        color: current.game.turnColor,
        uci,
        san: local.san,
        fenAfter: local.fen,
        isCapture: local.isCapture,
        isCheck: local.isCheck,
        isByEngine: false,
        createdAt: new Date().toISOString(),
      };
      set({
        view: {
          ...current,
          game: {
            ...current.game,
            fen: local.fen,
            turnColor: local.turn,
            moveCount: current.game.moveCount + 1,
            inCheck: local.isCheck,
          },
          moves: [...current.moves, provisionalMove],
          legalMoves: [],
        },
        lastMove: { from: uci.slice(0, 2), to: uci.slice(2, 4) },
      });
    } catch {
      // If the local apply fails for any reason, fall back to a plain request.
    }

    set({ thinking: true, error: null, hint: null });
    try {
      const view = await gameApi.move(current.game.id, uci);
      set({ view, lastMove: lastMoveFromMoves(view.moves) });
    } catch (err) {
      // Revert the optimistic update so the board reflects reality.
      set({ view: current, lastMove: lastMoveFromMoves(current.moves), error: messageFromError(err) });
      throw err;
    } finally {
      set({ thinking: false });
    }
  },

  requestHint: async () => {
    const current = get().view;
    if (!current) return;
    set({ hinting: true, error: null });
    try {
      const hint = await gameApi.hint(current.game.id);
      set({ hint });
    } catch (err) {
      set({ error: messageFromError(err) });
      throw err;
    } finally {
      set({ hinting: false });
    }
  },

  clearHint: () => set({ hint: null }),

  resign: async () => {
    const current = get().view;
    if (!current) return;
    try {
      const view = await gameApi.resign(current.game.id);
      set({ view });
    } catch (err) {
      set({ error: messageFromError(err) });
      throw err;
    }
  },

  changeDifficulty: async (d) => {
    const current = get().view;
    if (!current) return;
    try {
      const view = await gameApi.changeDifficulty(current.game.id, d);
      set({ view });
    } catch (err) {
      set({ error: messageFromError(err) });
      throw err;
    }
  },

  clear: () =>
    set({ view: null, error: null, lastMove: null, thinking: false, hint: null }),
}));
