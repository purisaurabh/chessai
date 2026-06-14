import React, { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, FlatList, StyleSheet, Text, View } from 'react-native';

import { ScreenProps } from '@/app/navigation/types';
import { Button } from '@/components/Button';
import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { gameApi } from '@/services/api/gameApi';
import { Game } from '@/services/api/types';
import { useGameStore } from '@/store/useGameStore';
import { useTheme } from '@/theme/ThemeProvider';

export function HistoryScreen({ navigation }: ScreenProps<'History'>) {
  const theme = useTheme();
  const loadGame = useGameStore((s) => s.loadGame);

  const [games, setGames] = useState<Game[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchGames = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await gameApi.list({ limit: 50 });
      setGames(data);
    } catch {
      setError('Could not load match history.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void fetchGames();
  }, [fetchGames]);

  const open = async (game: Game) => {
    await loadGame(game.id);
    navigation.navigate('Game', { gameId: game.id });
  };

  if (loading) {
    return (
      <Screen>
        <View style={styles.center}>
          {[0, 1, 2, 3].map((i) => (
            <View key={i} style={[styles.skeleton, { backgroundColor: theme.colors.surfaceAlt }]} />
          ))}
          <ActivityIndicator color={theme.colors.primary} style={{ marginTop: 16 }} />
        </View>
      </Screen>
    );
  }

  if (error) {
    return (
      <Screen>
        <View style={styles.center}>
          <Text style={[styles.emptyTitle, { color: theme.colors.text }]}>Unable to load</Text>
          <Text style={[styles.emptyBody, { color: theme.colors.textMuted }]}>{error}</Text>
          <Button label="Retry" variant="secondary" onPress={fetchGames} />
        </View>
      </Screen>
    );
  }

  if (games.length === 0) {
    return (
      <Screen>
        <View style={styles.center}>
          <Text style={styles.emptyGlyph}>♟</Text>
          <Text style={[styles.emptyTitle, { color: theme.colors.text }]}>No games yet</Text>
          <Text style={[styles.emptyBody, { color: theme.colors.textMuted }]}>
            Play your first match to see it here.
          </Text>
          <Button label="New Game" onPress={() => navigation.navigate('NewGame')} />
        </View>
      </Screen>
    );
  }

  return (
    <Screen padded={false}>
      <FlatList
        data={games}
        keyExtractor={(g) => g.id}
        contentContainerStyle={{ padding: theme.spacing(4) }}
        renderItem={({ item }) => (
          <Card onPress={() => open(item)} style={{ marginBottom: 12 }}>
            <View style={styles.row}>
              <View style={styles.flex}>
                <Text style={[styles.title, { color: theme.colors.text }]}>
                  vs Stockfish · {cap(item.difficulty)}
                </Text>
                <Text style={[styles.sub, { color: theme.colors.textMuted }]}>
                  {item.moveCount} moves · {formatDate(item.createdAt)}
                </Text>
              </View>
              <ResultBadge game={item} />
            </View>
          </Card>
        )}
      />
    </Screen>
  );
}

function ResultBadge({ game }: { game: Game }) {
  const theme = useTheme();
  let label = 'Ongoing';
  let color = theme.colors.warning;

  if (game.status !== 'active') {
    const youWin =
      (game.humanColor === 'white' && game.result === 'white_wins') ||
      (game.humanColor === 'black' && game.result === 'black_wins');
    if (game.result === 'draw') {
      label = 'Draw';
      color = theme.colors.warning;
    } else if (youWin) {
      label = 'Win';
      color = theme.colors.success;
    } else {
      label = 'Loss';
      color = theme.colors.danger;
    }
  }

  return (
    <View style={[styles.badge, { backgroundColor: color + '22' }]}>
      <Text style={[styles.badgeText, { color }]}>{label}</Text>
    </View>
  );
}

function cap(s: string) {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

function formatDate(iso: string): string {
  const d = new Date(iso);
  return d.toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  center: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: 10 },
  skeleton: { width: '100%', height: 64, borderRadius: 14, marginBottom: 10 },
  emptyGlyph: { fontSize: 56, marginBottom: 6 },
  emptyTitle: { fontSize: 20, fontWeight: '700' },
  emptyBody: { fontSize: 14, textAlign: 'center', marginBottom: 12 },
  row: { flexDirection: 'row', alignItems: 'center' },
  title: { fontSize: 16, fontWeight: '700' },
  sub: { fontSize: 13, marginTop: 3 },
  badge: { paddingHorizontal: 12, paddingVertical: 6, borderRadius: 999 },
  badgeText: { fontSize: 13, fontWeight: '800' },
});
