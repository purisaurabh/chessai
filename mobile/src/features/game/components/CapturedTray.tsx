import React from 'react';
import { StyleSheet, Text, View } from 'react-native';

import { PieceType } from '@/features/game/lib/chessEngine';
import { useTheme } from '@/theme/ThemeProvider';

import { PieceGlyph } from './PieceGlyph';

const VALUE: Record<string, number> = { q: 9, r: 5, b: 3, n: 3, p: 1, k: 0 };

interface CapturedTrayProps {
  /** Piece type letters captured by this side. */
  captured: string[];
  /** Color of the pieces shown (the opponent's pieces this side took). */
  pieceColor: 'w' | 'b';
  /** Material advantage to display (positive only). */
  advantage?: number;
}

export function CapturedTray({ captured, pieceColor, advantage }: CapturedTrayProps) {
  const theme = useTheme();
  const sorted = [...captured].sort((a, b) => (VALUE[b] ?? 0) - (VALUE[a] ?? 0));

  return (
    <View style={styles.row}>
      {sorted.map((p, i) => (
        <View key={`${p}-${i}`} style={styles.piece}>
          <PieceGlyph type={p as PieceType} color={pieceColor} size={18} />
        </View>
      ))}
      {advantage && advantage > 0 ? (
        <Text style={[styles.adv, { color: theme.colors.textMuted }]}>+{advantage}</Text>
      ) : null}
    </View>
  );
}

export function materialAdvantage(captured: string[]): number {
  return captured.reduce((sum, p) => sum + (VALUE[p] ?? 0), 0);
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', alignItems: 'center', flexWrap: 'wrap', minHeight: 22 },
  piece: { marginRight: -4 },
  adv: { marginLeft: 8, fontSize: 12, fontWeight: '700' },
});
