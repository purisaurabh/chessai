import { LinearGradient } from 'expo-linear-gradient';
import React from 'react';
import { StyleSheet, Text, View } from 'react-native';

import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { brand } from '@/theme/palette';
import { useTheme } from '@/theme/ThemeProvider';

const FEATURES = [
  {
    glyph: '♞',
    title: 'Stockfish Engine',
    body: 'Powered by the open-source Stockfish engine — no paid APIs.',
  },
  {
    glyph: '♜',
    title: 'Four Difficulties',
    body: 'From forgiving beginner to ruthless expert-level depth.',
  },
  {
    glyph: '♛',
    title: 'Full Rules',
    body: 'Castling, en passant, promotion, draws — all validated server-side.',
  },
  {
    glyph: '♝',
    title: 'Offline-friendly',
    body: 'Clean architecture ready for offline play and multiplayer.',
  },
];

export function AboutScreen() {
  const theme = useTheme();
  return (
    <Screen scroll>
      <LinearGradient
        colors={theme.colors.gradient}
        start={{ x: 0, y: 0 }}
        end={{ x: 1, y: 1 }}
        style={styles.hero}
      >
        <Text style={styles.heroGlyph}>♞</Text>
        <Text style={styles.heroTitle}>ChessAI</Text>
        <Text style={styles.heroSub}>Play chess against a world-class engine, for free.</Text>
      </LinearGradient>

      {FEATURES.map((f) => (
        <Card key={f.title} style={{ marginBottom: 12 }}>
          <View style={styles.row}>
            <View style={[styles.badge, { backgroundColor: theme.colors.surfaceAlt }]}>
              <Text style={[styles.badgeGlyph, { color: brand.indigo }]}>{f.glyph}</Text>
            </View>
            <View style={styles.flex}>
              <Text style={[styles.title, { color: theme.colors.text }]}>{f.title}</Text>
              <Text style={[styles.body, { color: theme.colors.textMuted }]}>{f.body}</Text>
            </View>
          </View>
        </Card>
      ))}

      <Text style={[styles.footer, { color: theme.colors.textMuted }]}>
        Built with React Native, Go and Stockfish.{'\n'}Portfolio-ready · v1.0.0
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  hero: { borderRadius: 24, padding: 28, alignItems: 'center', marginBottom: 20 },
  heroGlyph: { fontSize: 56, color: '#FFFFFF' },
  heroTitle: { fontSize: 30, fontWeight: '800', color: '#FFFFFF', marginTop: 8 },
  heroSub: { fontSize: 14, color: 'rgba(255,255,255,0.85)', textAlign: 'center', marginTop: 6 },
  row: { flexDirection: 'row', alignItems: 'center' },
  badge: {
    width: 46,
    height: 46,
    borderRadius: 12,
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: 14,
  },
  badgeGlyph: { fontSize: 26 },
  title: { fontSize: 16, fontWeight: '700' },
  body: { fontSize: 13, marginTop: 3, lineHeight: 18 },
  footer: { textAlign: 'center', marginTop: 12, marginBottom: 24, fontSize: 12, lineHeight: 18 },
});
