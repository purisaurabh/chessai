import React, { useEffect, useMemo, useState } from 'react';
import { ActivityIndicator, StyleSheet, Text, View } from 'react-native';
import Animated, { FadeInDown } from 'react-native-reanimated';

import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { gameApi } from '@/services/api/gameApi';
import { Game } from '@/services/api/types';
import { useTheme } from '@/theme/ThemeProvider';

interface Derived {
  played: number;
  wins: number;
  losses: number;
  draws: number;
  winPct: number;
  byDifficulty: Record<string, number>;
}

export function StatisticsScreen() {
  const theme = useTheme();
  const [games, setGames] = useState<Game[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    gameApi
      .list({ limit: 200 })
      .then(setGames)
      .catch(() => setError('Could not load statistics.'));
  }, []);

  const stats = useMemo<Derived | null>(() => {
    if (!games) return null;
    const finished = games.filter((g) => g.status !== 'active');
    let wins = 0;
    let losses = 0;
    let draws = 0;
    const byDifficulty: Record<string, number> = {};
    finished.forEach((g) => {
      byDifficulty[g.difficulty] = (byDifficulty[g.difficulty] ?? 0) + 1;
      const youWin =
        (g.humanColor === 'white' && g.result === 'white_wins') ||
        (g.humanColor === 'black' && g.result === 'black_wins');
      if (g.result === 'draw') draws += 1;
      else if (youWin) wins += 1;
      else losses += 1;
    });
    const played = finished.length;
    return {
      played,
      wins,
      losses,
      draws,
      winPct: played ? Math.round((wins / played) * 100) : 0,
      byDifficulty,
    };
  }, [games]);

  if (error) {
    return (
      <Screen>
        <View style={styles.center}>
          <Text style={[styles.muted, { color: theme.colors.textMuted }]}>{error}</Text>
        </View>
      </Screen>
    );
  }

  if (!stats) {
    return (
      <Screen>
        <View style={styles.center}>
          <ActivityIndicator color={theme.colors.primary} size="large" />
        </View>
      </Screen>
    );
  }

  return (
    <Screen scroll>
      <Animated.View entering={FadeInDown}>
        <Card style={styles.heroCard}>
          <Text style={[styles.heroValue, { color: theme.colors.primary }]}>{stats.winPct}%</Text>
          <Text style={[styles.heroLabel, { color: theme.colors.textMuted }]}>Win rate</Text>
          <WinBar wins={stats.wins} draws={stats.draws} losses={stats.losses} />
        </Card>
      </Animated.View>

      <View style={styles.statGrid}>
        <StatTile label="Games" value={stats.played} delay={80} />
        <StatTile label="Wins" value={stats.wins} color={theme.colors.success} delay={120} />
        <StatTile label="Losses" value={stats.losses} color={theme.colors.danger} delay={160} />
        <StatTile label="Draws" value={stats.draws} color={theme.colors.warning} delay={200} />
      </View>

      <Text style={[styles.section, { color: theme.colors.textMuted }]}>BY DIFFICULTY</Text>
      <Card>
        {Object.keys(stats.byDifficulty).length === 0 ? (
          <Text style={[styles.muted, { color: theme.colors.textMuted }]}>
            Finish a few games to unlock insights.
          </Text>
        ) : (
          Object.entries(stats.byDifficulty).map(([diff, count]) => (
            <View key={diff} style={styles.diffRow}>
              <Text style={[styles.diffLabel, { color: theme.colors.text }]}>
                {diff.charAt(0).toUpperCase() + diff.slice(1)}
              </Text>
              <Text style={[styles.diffCount, { color: theme.colors.textMuted }]}>{count}</Text>
            </View>
          ))
        )}
      </Card>
    </Screen>
  );
}

function WinBar({ wins, draws, losses }: { wins: number; draws: number; losses: number }) {
  const theme = useTheme();
  const total = Math.max(wins + draws + losses, 1);
  return (
    <View style={styles.bar}>
      <View style={{ flex: wins / total, backgroundColor: theme.colors.success }} />
      <View style={{ flex: draws / total, backgroundColor: theme.colors.warning }} />
      <View style={{ flex: losses / total, backgroundColor: theme.colors.danger }} />
    </View>
  );
}

function StatTile({
  label,
  value,
  color,
  delay,
}: {
  label: string;
  value: number;
  color?: string;
  delay: number;
}) {
  const theme = useTheme();
  return (
    <Animated.View entering={FadeInDown.delay(delay)} style={styles.tileWrap}>
      <Card style={styles.tile}>
        <Text style={[styles.tileValue, { color: color ?? theme.colors.text }]}>{value}</Text>
        <Text style={[styles.tileLabel, { color: theme.colors.textMuted }]}>{label}</Text>
      </Card>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  muted: { fontSize: 14 },
  heroCard: { alignItems: 'center', paddingVertical: 24 },
  heroValue: { fontSize: 52, fontWeight: '800' },
  heroLabel: { fontSize: 14, marginTop: 2, marginBottom: 16 },
  bar: { flexDirection: 'row', height: 12, width: '100%', borderRadius: 6, overflow: 'hidden' },
  statGrid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    justifyContent: 'space-between',
    marginTop: 16,
  },
  tileWrap: { width: '48%', marginBottom: 14 },
  tile: { alignItems: 'center', paddingVertical: 20 },
  tileValue: { fontSize: 30, fontWeight: '800' },
  tileLabel: { fontSize: 13, marginTop: 4 },
  section: { fontSize: 12, fontWeight: '700', letterSpacing: 1.4, marginTop: 8, marginBottom: 10 },
  diffRow: { flexDirection: 'row', justifyContent: 'space-between', paddingVertical: 8 },
  diffLabel: { fontSize: 15, fontWeight: '600' },
  diffCount: { fontSize: 15, fontWeight: '700' },
});
