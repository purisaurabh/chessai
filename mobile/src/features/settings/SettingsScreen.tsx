import React from 'react';
import { Pressable, StyleSheet, Switch, Text, View } from 'react-native';

import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { Difficulty } from '@/services/api/types';
import { ThemePreference, useSettingsStore } from '@/store/useSettingsStore';
import { useTheme } from '@/theme/ThemeProvider';
import { haptics } from '@/utils/haptics';

const THEMES: ThemePreference[] = ['light', 'dark', 'system'];
const DIFFICULTIES: Difficulty[] = ['beginner', 'intermediate', 'advanced', 'expert'];

export function SettingsScreen() {
  const theme = useTheme();
  const s = useSettingsStore();

  return (
    <Screen scroll>
      <SectionLabel>APPEARANCE</SectionLabel>
      <Card>
        <Text style={[styles.rowLabel, { color: theme.colors.text }]}>Theme</Text>
        <View style={styles.segment}>
          {THEMES.map((t) => {
            const active = s.themePreference === t;
            return (
              <Pressable
                key={t}
                onPress={() => {
                  haptics.light();
                  s.setThemePreference(t);
                }}
                style={[
                  styles.segmentItem,
                  {
                    backgroundColor: active ? theme.colors.primary : theme.colors.surfaceAlt,
                  },
                ]}
              >
                <Text
                  style={[styles.segmentText, { color: active ? '#FFFFFF' : theme.colors.text }]}
                >
                  {t.charAt(0).toUpperCase() + t.slice(1)}
                </Text>
              </Pressable>
            );
          })}
        </View>
      </Card>

      <SectionLabel>GAMEPLAY</SectionLabel>
      <Card>
        <ToggleRow label="Sound effects" value={s.soundEnabled} onToggle={s.toggleSound} />
        <Divider />
        <ToggleRow label="Haptic feedback" value={s.hapticsEnabled} onToggle={s.toggleHaptics} />
        <Divider />
        <ToggleRow label="Show move hints" value={s.showMoveHints} onToggle={s.toggleMoveHints} />
      </Card>

      <SectionLabel>DEFAULTS</SectionLabel>
      <Card>
        <Text style={[styles.rowLabel, { color: theme.colors.text }]}>Default difficulty</Text>
        <View style={styles.wrap}>
          {DIFFICULTIES.map((d) => {
            const active = s.defaultDifficulty === d;
            return (
              <Pressable
                key={d}
                onPress={() => {
                  haptics.light();
                  s.setDefaultDifficulty(d);
                }}
                style={[
                  styles.chip,
                  {
                    backgroundColor: active ? theme.colors.primary : theme.colors.surfaceAlt,
                  },
                ]}
              >
                <Text style={[styles.chipText, { color: active ? '#FFFFFF' : theme.colors.text }]}>
                  {d.charAt(0).toUpperCase() + d.slice(1)}
                </Text>
              </Pressable>
            );
          })}
        </View>

        <Text style={[styles.rowLabel, { color: theme.colors.text, marginTop: 16 }]}>
          Preferred color
        </Text>
        <View style={styles.segment}>
          {(['white', 'black'] as const).map((c) => {
            const active = s.preferredColor === c;
            return (
              <Pressable
                key={c}
                onPress={() => {
                  haptics.light();
                  s.setPreferredColor(c);
                }}
                style={[
                  styles.segmentItem,
                  { backgroundColor: active ? theme.colors.primary : theme.colors.surfaceAlt },
                ]}
              >
                <Text
                  style={[styles.segmentText, { color: active ? '#FFFFFF' : theme.colors.text }]}
                >
                  {c.charAt(0).toUpperCase() + c.slice(1)}
                </Text>
              </Pressable>
            );
          })}
        </View>
      </Card>

      <Text style={[styles.version, { color: theme.colors.textMuted }]}>ChessAI v1.0.0</Text>
    </Screen>
  );
}

function SectionLabel({ children }: { children: string }) {
  const theme = useTheme();
  return <Text style={[styles.section, { color: theme.colors.textMuted }]}>{children}</Text>;
}

function ToggleRow({
  label,
  value,
  onToggle,
}: {
  label: string;
  value: boolean;
  onToggle: () => void;
}) {
  const theme = useTheme();
  return (
    <View style={styles.toggleRow}>
      <Text style={[styles.rowLabel, { color: theme.colors.text }]}>{label}</Text>
      <Switch
        value={value}
        onValueChange={() => {
          haptics.light();
          onToggle();
        }}
        trackColor={{ true: theme.colors.primary, false: theme.colors.border }}
      />
    </View>
  );
}

function Divider() {
  const theme = useTheme();
  return <View style={[styles.divider, { backgroundColor: theme.colors.border }]} />;
}

const styles = StyleSheet.create({
  section: { fontSize: 12, fontWeight: '700', letterSpacing: 1.4, marginTop: 20, marginBottom: 10 },
  rowLabel: { fontSize: 15, fontWeight: '600' },
  segment: { flexDirection: 'row', gap: 8, marginTop: 12 },
  segmentItem: { flex: 1, paddingVertical: 10, borderRadius: 10, alignItems: 'center' },
  segmentText: { fontSize: 14, fontWeight: '600' },
  toggleRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingVertical: 6,
  },
  divider: { height: StyleSheet.hairlineWidth, marginVertical: 6 },
  wrap: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: 12 },
  chip: { paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999 },
  chipText: { fontSize: 13, fontWeight: '600' },
  version: { textAlign: 'center', marginTop: 28, marginBottom: 16, fontSize: 12 },
});
