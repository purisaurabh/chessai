import React from 'react';
import { StyleSheet, Text } from 'react-native';

import { PieceType } from '@/features/game/lib/chessEngine';

const GLYPHS: Record<PieceType, string> = {
  k: '♚',
  q: '♛',
  r: '♜',
  b: '♝',
  n: '♞',
  p: '♟',
};

interface PieceGlyphProps {
  type: PieceType;
  color: 'w' | 'b';
  size: number;
}

/**
 * Renders a chess piece using Unicode glyphs. White and black share the solid
 * glyph set and are differentiated by fill color plus a subtle outline so both
 * read clearly on light and dark squares.
 */
export function PieceGlyph({ type, color, size }: PieceGlyphProps) {
  const isWhite = color === 'w';
  return (
    <Text
      allowFontScaling={false}
      style={[
        styles.glyph,
        {
          fontSize: size,
          lineHeight: size * 1.08,
          color: isWhite ? '#FAFAFA' : '#1A1A1A',
          textShadowColor: isWhite ? 'rgba(0,0,0,0.55)' : 'rgba(255,255,255,0.35)',
        },
      ]}
    >
      {GLYPHS[type]}
    </Text>
  );
}

const styles = StyleSheet.create({
  glyph: {
    textAlign: 'center',
    textShadowOffset: { width: 0, height: 1 },
    textShadowRadius: 2,
  },
});
