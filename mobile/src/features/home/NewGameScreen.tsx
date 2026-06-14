import React, { useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';

import { ScreenProps } from '@/app/navigation/types';
import { Button } from '@/components/Button';
import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { Color, Difficulty } from '@/services/api/types';
import { useGameStore } from '@/store/useGameStore';
import { useSettingsStore } from '@/store/useSettingsStore';
import { useTheme } from '@/theme/ThemeProvider';
import { haptics } from '@/utils/haptics';

type ColorChoice = Color | 'random';

const DIFFICULTIES: { value: Difficulty; label: string; desc: string }[] = [
  { value: 'beginner', label: 'Beginner', desc: 'Shallow search · forgiving' },
  { value: 'intermediate', label: 'Intermediate', desc: 'Balanced challenge' },
  { value: 'advanced', label: 'Advanced', desc: 'Strong tactical play' },
  { value: 'expert', label: 'Expert', desc: 'Deep search · ruthless' },
];

export function NewGameScreen({ navigation }: ScreenProps<'NewGame'>) {
  const theme = useTheme();
  const { defaultDifficulty, preferredColor } = useSettingsStore();
  const newGame = useGameStore((s) => s.newGame);

  const [color, setColor] = useState<ColorChoice>(preferredColor);
  const [difficulty, setDifficulty] = useState<Difficulty>(defaultDifficulty);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const start = async () => {
    setSubmitting(true);
    setError(null);
    const resolved: Color = color === 'random' ? (Math.random() < 0.5 ? 'white' : 'black') : color;
    try {
      await newGame(resolved, difficulty);
      haptics.success();
      navigation.replace('Game', {});
    } catch {
      setError('Could not start the game. Is the backend running?');
      haptics.error();
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Screen scroll>
      <Text style={[styles.section, { color: theme.colors.textMuted }]}>CHOOSE YOUR SIDE</Text>
      <View style={styles.colorRow}>
        {(['white', 'black', 'random'] as ColorChoice[]).map((c) => {
          const active = color === c;
          return (
            <Pressable
              key={c}
              onPress={() => {
                haptics.light();
                setColor(c);
              }}
              style={[
                styles.colorCard,
                {
                  backgroundColor: active ? theme.colors.primary : theme.colors.card,
                  borderColor: active ? theme.colors.primary : theme.colors.border,
                },
              ]}
            >
              <Text style={styles.colorGlyph}>
                {c === 'white' ? '♔' : c === 'black' ? '♚' : '⚄'}
              </Text>
              <Text style={[styles.colorLabel, { color: active ? '#FFFFFF' : theme.colors.text }]}>
                {c.charAt(0).toUpperCase() + c.slice(1)}
              </Text>
            </Pressable>
          );
        })}
      </View>

      <Text style={[styles.section, { color: theme.colors.textMuted, marginTop: 24 }]}>
        DIFFICULTY
      </Text>
      {DIFFICULTIES.map((d) => {
        const active = difficulty === d.value;
        return (
          <Card
            key={d.value}
            onPress={() => setDifficulty(d.value)}
            style={StyleSheet.flatten([
              styles.diffCard,
              active && { borderColor: theme.colors.primary, borderWidth: 2 },
            ])}
          >
            <View style={styles.diffRow}>
              <View style={styles.flex}>
                <Text style={[styles.diffLabel, { color: theme.colors.text }]}>{d.label}</Text>
                <Text style={[styles.diffDesc, { color: theme.colors.textMuted }]}>{d.desc}</Text>
              </View>
              <View
                style={[
                  styles.radio,
                  {
                    borderColor: active ? theme.colors.primary : theme.colors.border,
                    backgroundColor: active ? theme.colors.primary : 'transparent',
                  },
                ]}
              >
                {active && <Text style={styles.radioCheck}>✓</Text>}
              </View>
            </View>
          </Card>
        );
      })}

      {error && <Text style={[styles.error, { color: theme.colors.danger }]}>{error}</Text>}

      <Button label="Start Game" onPress={start} loading={submitting} style={{ marginTop: 24 }} />
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  section: { fontSize: 12, fontWeight: '700', letterSpacing: 1.5, marginBottom: 12 },
  colorRow: { flexDirection: 'row', gap: 12 },
  colorCard: {
    flex: 1,
    borderRadius: 16,
    borderWidth: 1.5,
    paddingVertical: 18,
    alignItems: 'center',
  },
  colorGlyph: { fontSize: 34, marginBottom: 6 },
  colorLabel: { fontSize: 14, fontWeight: '600' },
  diffCard: { marginBottom: 12 },
  diffRow: { flexDirection: 'row', alignItems: 'center' },
  diffLabel: { fontSize: 16, fontWeight: '700' },
  diffDesc: { fontSize: 13, marginTop: 2 },
  radio: {
    width: 26,
    height: 26,
    borderRadius: 13,
    borderWidth: 2,
    alignItems: 'center',
    justifyContent: 'center',
  },
  radioCheck: { color: '#FFFFFF', fontSize: 14, fontWeight: '800' },
  error: { marginTop: 16, fontSize: 14, textAlign: 'center' },
});
