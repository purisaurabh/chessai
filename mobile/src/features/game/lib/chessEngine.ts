import { Chess, Square } from 'chess.js';

import { Color } from '@/services/api/types';

export type PieceType = 'p' | 'n' | 'b' | 'r' | 'q' | 'k';

export interface BoardPiece {
  square: Square;
  type: PieceType;
  color: 'w' | 'b';
}

export const FILES = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'] as const;
export const RANKS = ['8', '7', '6', '5', '4', '3', '2', '1'] as const;

/**
 * The client mirrors the authoritative server rules with chess.js purely for
 * instant UI feedback (legal-move highlights, promotion detection). The server
 * remains the single source of truth and re-validates every move.
 */

export function piecesFromFen(fen: string): BoardPiece[] {
  const chess = new Chess(fen);
  const out: BoardPiece[] = [];
  for (const row of chess.board()) {
    for (const cell of row) {
      if (cell) {
        out.push({ square: cell.square, type: cell.type as PieceType, color: cell.color });
      }
    }
  }
  return out;
}

export function legalTargets(fen: string, from: Square): Square[] {
  try {
    const chess = new Chess(fen);
    return chess.moves({ square: from, verbose: true }).map((m) => m.to as Square);
  } catch {
    return [];
  }
}

export function isPromotion(fen: string, from: Square, to: Square): boolean {
  try {
    const chess = new Chess(fen);
    return chess.moves({ square: from, verbose: true }).some((m) => m.to === to && m.promotion);
  } catch {
    return false;
  }
}

export function toUci(from: Square, to: Square, promotion?: string): string {
  return `${from}${to}${promotion ?? ''}`;
}

export function turnFromFen(fen: string): Color {
  const parts = fen.split(' ');
  return parts[1] === 'b' ? 'black' : 'white';
}

/** Builds the list of squares in display order for the given orientation. */
export function orderedSquares(orientation: Color): Square[] {
  const ranks = orientation === 'white' ? RANKS : [...RANKS].reverse();
  const files = orientation === 'white' ? FILES : [...FILES].reverse();
  const squares: Square[] = [];
  for (const rank of ranks) {
    for (const file of files) {
      squares.push(`${file}${rank}` as Square);
    }
  }
  return squares;
}

export function isLightSquare(square: Square): boolean {
  const file = FILES.indexOf(square[0] as (typeof FILES)[number]);
  const rank = Number(square[1]);
  return (file + rank) % 2 === 0;
}
