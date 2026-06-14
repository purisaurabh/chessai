import { request } from './client';
import { Color, Difficulty, Game, GameView, Hint } from './types';

/** gameApi centralizes every game-related backend call. */
export const gameApi = {
  create(color: Color, difficulty: Difficulty): Promise<GameView> {
    return request<GameView>('post', '/games', { color, difficulty });
  },

  get(id: string): Promise<GameView> {
    return request<GameView>('get', `/games/${id}`);
  },

  list(params?: { limit?: number; offset?: number }): Promise<Game[]> {
    const query = new URLSearchParams();
    if (params?.limit) query.set('limit', String(params.limit));
    if (params?.offset) query.set('offset', String(params.offset));
    const qs = query.toString();
    return request<Game[]>('get', `/games${qs ? `?${qs}` : ''}`);
  },

  move(id: string, uci: string): Promise<GameView> {
    return request<GameView>('post', `/games/${id}/moves`, { move: uci });
  },

  hint(id: string): Promise<Hint> {
    return request<Hint>('get', `/games/${id}/hint`);
  },

  resign(id: string): Promise<GameView> {
    return request<GameView>('post', `/games/${id}/resign`);
  },

  changeDifficulty(id: string, difficulty: Difficulty): Promise<GameView> {
    return request<GameView>('patch', `/games/${id}/difficulty`, { difficulty });
  },
};
