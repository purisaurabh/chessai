import React from 'react';
import { Pressable, StyleSheet } from 'react-native';
import Animated, { FadeIn, ZoomIn } from 'react-native-reanimated';

import { PieceType } from '@/features/game/lib/chessEngine';
import { useTheme } from '@/theme/ThemeProvider';

import { PieceGlyph } from './PieceGlyph';

interface PromotionPickerProps {
  color: 'w' | 'b';
  onSelect: (piece: string) => void;
  onCancel: () => void;
}

const OPTIONS: PieceType[] = ['q', 'r', 'b', 'n'];

/** Overlay shown when a pawn reaches the back rank to pick a promotion piece. */
export function PromotionPicker({ color, onSelect, onCancel }: PromotionPickerProps) {
  const theme = useTheme();

  return (
    <Animated.View
      entering={FadeIn.duration(120)}
      style={[StyleSheet.absoluteFill, styles.backdrop, { backgroundColor: theme.colors.overlay }]}
    >
      <Pressable style={StyleSheet.absoluteFill} onPress={onCancel} />
      <Animated.View
        entering={ZoomIn.duration(160)}
        style={[styles.sheet, { backgroundColor: theme.colors.card }, theme.shadow.lg]}
      >
        {OPTIONS.map((p) => (
          <Pressable key={p} style={styles.option} onPress={() => onSelect(p)}>
            <PieceGlyph type={p} color={color} size={44} />
          </Pressable>
        ))}
      </Animated.View>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  backdrop: { alignItems: 'center', justifyContent: 'center' },
  sheet: {
    flexDirection: 'row',
    borderRadius: 18,
    padding: 10,
    gap: 6,
  },
  option: { padding: 8 },
});
