import { Square } from 'chess.js';
import React, { useMemo, useState } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import Animated, { FadeIn } from 'react-native-reanimated';

import {
  isLightSquare,
  isPromotion,
  orderedSquares,
  piecesFromFen,
  toUci,
  turnFromFen,
} from '@/features/game/lib/chessEngine';
import { Color } from '@/services/api/types';
import { useSettingsStore } from '@/store/useSettingsStore';
import { useTheme } from '@/theme/ThemeProvider';
import { haptics } from '@/utils/haptics';

import { PieceGlyph } from './PieceGlyph';
import { PromotionPicker } from './PromotionPicker';

interface BoardProps {
  fen: string;
  orientation: Color;
  legalMoves: string[];
  humanColor: Color;
  lastMove: { from: string; to: string } | null;
  hint: { from: string; to: string } | null;
  inCheck: boolean;
  interactable: boolean;
  size: number;
  onMove: (uci: string) => void;
}

export function Board({
  fen,
  orientation,
  legalMoves,
  humanColor,
  lastMove,
  hint,
  inCheck,
  interactable,
  size,
  onMove,
}: BoardProps) {
  const theme = useTheme();
  const showHints = useSettingsStore((s) => s.showMoveHints);

  const [selected, setSelected] = useState<Square | null>(null);
  const [pendingPromotion, setPendingPromotion] = useState<{ from: Square; to: Square } | null>(
    null,
  );

  const cell = size / 8;
  const squares = useMemo(() => orderedSquares(orientation), [orientation]);
  const pieces = useMemo(() => piecesFromFen(fen), [fen]);
  const pieceBySquare = useMemo(() => {
    const map = new Map<string, (typeof pieces)[number]>();
    pieces.forEach((p) => map.set(p.square, p));
    return map;
  }, [pieces]);

  const turn = turnFromFen(fen);

  // Destination squares reachable from the currently selected square.
  const targets = useMemo(() => {
    if (!selected) return new Set<string>();
    const set = new Set<string>();
    legalMoves.forEach((m) => {
      if (m.slice(0, 2) === selected) set.add(m.slice(2, 4));
    });
    return set;
  }, [legalMoves, selected]);

  const kingInCheckSquare = useMemo(() => {
    if (!inCheck) return null;
    const kingColor = turn === 'white' ? 'w' : 'b';
    const king = pieces.find((p) => p.type === 'k' && p.color === kingColor);
    return king?.square ?? null;
  }, [inCheck, pieces, turn]);

  const canSelect = (square: Square): boolean => {
    const piece = pieceBySquare.get(square);
    if (!piece) return false;
    const pieceColor: Color = piece.color === 'w' ? 'white' : 'black';
    return pieceColor === humanColor && turn === humanColor;
  };

  const handlePress = (square: Square) => {
    if (!interactable) return;

    if (selected && targets.has(square)) {
      if (isPromotion(fen, selected, square)) {
        setPendingPromotion({ from: selected, to: square });
        return;
      }
      haptics.medium();
      onMove(toUci(selected, square));
      setSelected(null);
      return;
    }

    if (canSelect(square)) {
      haptics.light();
      setSelected(square);
    } else {
      setSelected(null);
    }
  };

  const resolvePromotion = (piece: string) => {
    if (!pendingPromotion) return;
    haptics.medium();
    onMove(toUci(pendingPromotion.from, pendingPromotion.to, piece));
    setPendingPromotion(null);
    setSelected(null);
  };

  return (
    <View style={[styles.board, { width: size, height: size, borderRadius: theme.radius.md }]}>
      {squares.map((square) => {
        const light = isLightSquare(square);
        const piece = pieceBySquare.get(square);
        const isTarget = targets.has(square);
        const isSelected = selected === square;
        const isLast = lastMove?.from === square || lastMove?.to === square;
        const isHint = hint?.from === square || hint?.to === square;
        const isCheckSq = kingInCheckSquare === square;

        return (
          <Pressable
            key={square}
            onPress={() => handlePress(square)}
            style={[
              styles.cell,
              {
                width: cell,
                height: cell,
                backgroundColor: light ? theme.colors.board.light : theme.colors.board.dark,
              },
            ]}
          >
            {isLast && (
              <View
                style={[StyleSheet.absoluteFill, { backgroundColor: theme.colors.board.lastMove }]}
              />
            )}
            {isSelected && (
              <View
                style={[StyleSheet.absoluteFill, { backgroundColor: theme.colors.board.selected }]}
              />
            )}
            {isHint && (
              <View
                style={[
                  StyleSheet.absoluteFill,
                  styles.hintSquare,
                  { borderColor: theme.colors.primary },
                ]}
              />
            )}
            {isCheckSq && (
              <View
                style={[
                  StyleSheet.absoluteFill,
                  styles.checkRing,
                  { borderColor: theme.colors.board.check },
                ]}
              />
            )}

            {piece && (
              <Animated.View entering={FadeIn.duration(150)}>
                <PieceGlyph type={piece.type} color={piece.color} size={cell * 0.78} />
              </Animated.View>
            )}

            {showHints && isTarget && !piece && (
              <View
                style={[
                  styles.hintDot,
                  {
                    width: cell * 0.3,
                    height: cell * 0.3,
                    borderRadius: cell * 0.15,
                    backgroundColor: theme.colors.board.moveHint,
                  },
                ]}
              />
            )}
            {showHints && isTarget && piece && (
              <View
                style={[
                  StyleSheet.absoluteFill,
                  styles.captureRing,
                  { borderColor: theme.colors.board.moveHint },
                ]}
              />
            )}
          </Pressable>
        );
      })}

      {pendingPromotion && (
        <PromotionPicker
          color={humanColor === 'white' ? 'w' : 'b'}
          onSelect={resolvePromotion}
          onCancel={() => setPendingPromotion(null)}
        />
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  board: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    overflow: 'hidden',
  },
  cell: { alignItems: 'center', justifyContent: 'center' },
  hintDot: { position: 'absolute' },
  hintSquare: { borderWidth: 3, borderRadius: 4 },
  checkRing: { borderWidth: 3, borderRadius: 4 },
  captureRing: { borderWidth: 4, borderRadius: 100, margin: 3 },
});
