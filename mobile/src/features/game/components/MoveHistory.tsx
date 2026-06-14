import React from 'react';
import { ScrollView, StyleSheet, Text, View } from 'react-native';

import { Move } from '@/services/api/types';
import { useTheme } from '@/theme/ThemeProvider';

interface MoveHistoryProps {
  moves: Move[];
}

/** Compact, horizontally paired move list (1. e4 e5  2. Nf3 ...). */
export function MoveHistory({ moves }: MoveHistoryProps) {
  const theme = useTheme();

  const rows: { num: number; white?: string; black?: string }[] = [];
  moves.forEach((m, i) => {
    const rowIndex = Math.floor(i / 2);
    let row = rows[rowIndex];
    if (!row) {
      row = { num: rowIndex + 1 };
      rows[rowIndex] = row;
    }
    if (i % 2 === 0) row.white = m.san;
    else row.black = m.san;
  });

  if (moves.length === 0) {
    return (
      <Text style={[styles.empty, { color: theme.colors.textMuted }]}>
        No moves yet — make your first move.
      </Text>
    );
  }

  return (
    <ScrollView style={styles.container} showsVerticalScrollIndicator={false}>
      <View style={styles.grid}>
        {rows.map((row) => (
          <View key={row.num} style={styles.row}>
            <Text style={[styles.num, { color: theme.colors.textMuted }]}>{row.num}.</Text>
            <Text style={[styles.san, { color: theme.colors.text }]}>{row.white ?? ''}</Text>
            <Text style={[styles.san, { color: theme.colors.text }]}>{row.black ?? ''}</Text>
          </View>
        ))}
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { maxHeight: 130 },
  grid: { flexDirection: 'row', flexWrap: 'wrap' },
  row: { flexDirection: 'row', width: '50%', paddingVertical: 3, alignItems: 'center' },
  num: { width: 28, fontSize: 13, fontWeight: '600' },
  san: { flex: 1, fontSize: 14, fontWeight: '600' },
  empty: { fontSize: 13, fontStyle: 'italic', paddingVertical: 8 },
});
