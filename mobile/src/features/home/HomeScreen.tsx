import { LinearGradient } from 'expo-linear-gradient';
import React from 'react';
import { StyleSheet, Text, View } from 'react-native';
import Animated, { FadeInDown } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { ScreenProps } from '@/app/navigation/types';
import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { brand } from '@/theme/palette';
import { useTheme } from '@/theme/ThemeProvider';

interface MenuItem {
  key: string;
  title: string;
  subtitle: string;
  glyph: string;
  onPress: () => void;
}

export function HomeScreen({ navigation }: ScreenProps<'Home'>) {
  const theme = useTheme();
  const insets = useSafeAreaInsets();

  const items: MenuItem[] = [
    {
      key: 'new',
      title: 'New Game',
      subtitle: 'Challenge the AI',
      glyph: '♟',
      onPress: () => navigation.navigate('NewGame'),
    },
    {
      key: 'history',
      title: 'Match History',
      subtitle: 'Review past games',
      glyph: '♜',
      onPress: () => navigation.navigate('History'),
    },
    {
      key: 'stats',
      title: 'Statistics',
      subtitle: 'Track your progress',
      glyph: '♛',
      onPress: () => navigation.navigate('Statistics'),
    },
    {
      key: 'settings',
      title: 'Settings',
      subtitle: 'Personalize the app',
      glyph: '♝',
      onPress: () => navigation.navigate('Settings'),
    },
    {
      key: 'about',
      title: 'About',
      subtitle: 'How it works',
      glyph: '♞',
      onPress: () => navigation.navigate('About'),
    },
  ];

  return (
    <Screen scroll padded={false}>
      <LinearGradient
        colors={theme.colors.gradient}
        start={{ x: 0, y: 0 }}
        end={{ x: 1, y: 1 }}
        style={[styles.hero, { paddingTop: insets.top + 24 }]}
      >
        <Text style={styles.heroEyebrow}>WELCOME TO</Text>
        <Text style={styles.heroTitle}>ChessAI</Text>
        <Text style={styles.heroSubtitle}>
          Play unlimited games against a world-class engine — completely free.
        </Text>

        <Animated.View entering={FadeInDown.delay(150)} style={styles.heroCta}>
          <Card
            onPress={() => navigation.navigate('NewGame')}
            style={styles.ctaCard}
            elevated={false}
          >
            <View style={styles.ctaRow}>
              <View style={styles.ctaGlyphWrap}>
                <Text style={styles.ctaGlyph}>♚</Text>
              </View>
              <View style={styles.flex}>
                <Text style={[styles.ctaTitle, { color: theme.colors.text }]}>Start Playing</Text>
                <Text style={[styles.ctaSub, { color: theme.colors.textMuted }]}>
                  Pick a side and difficulty
                </Text>
              </View>
              <Text style={[styles.chevron, { color: theme.colors.primary }]}>→</Text>
            </View>
          </Card>
        </Animated.View>
      </LinearGradient>

      <View style={styles.grid}>
        {items.map((item, index) => (
          <Animated.View
            key={item.key}
            entering={FadeInDown.delay(200 + index * 70)}
            style={styles.gridItem}
          >
            <Card onPress={item.onPress} style={styles.menuCard}>
              <View style={[styles.glyphBadge, { backgroundColor: theme.colors.surfaceAlt }]}>
                <Text style={[styles.glyphBadgeText, { color: brand.indigo }]}>{item.glyph}</Text>
              </View>
              <Text style={[styles.menuTitle, { color: theme.colors.text }]}>{item.title}</Text>
              <Text style={[styles.menuSub, { color: theme.colors.textMuted }]}>
                {item.subtitle}
              </Text>
            </Card>
          </Animated.View>
        ))}
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  hero: {
    paddingHorizontal: 20,
    paddingBottom: 28,
    borderBottomLeftRadius: 32,
    borderBottomRightRadius: 32,
  },
  heroEyebrow: {
    color: 'rgba(255,255,255,0.7)',
    fontSize: 12,
    fontWeight: '700',
    letterSpacing: 2,
  },
  heroTitle: { color: '#FFFFFF', fontSize: 40, fontWeight: '800', marginTop: 4 },
  heroSubtitle: { color: 'rgba(255,255,255,0.85)', fontSize: 14, marginTop: 6, lineHeight: 20 },
  heroCta: { marginTop: 22 },
  ctaCard: { backgroundColor: 'rgba(255,255,255,0.96)' },
  ctaRow: { flexDirection: 'row', alignItems: 'center' },
  ctaGlyphWrap: {
    width: 48,
    height: 48,
    borderRadius: 14,
    backgroundColor: 'rgba(108,92,231,0.12)',
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: 14,
  },
  ctaGlyph: { fontSize: 28, color: brand.indigo },
  ctaTitle: { fontSize: 17, fontWeight: '700' },
  ctaSub: { fontSize: 13, marginTop: 2 },
  chevron: { fontSize: 22, fontWeight: '700' },
  grid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    paddingHorizontal: 14,
    paddingTop: 18,
    justifyContent: 'space-between',
  },
  gridItem: { width: '48%', marginBottom: 14 },
  menuCard: { minHeight: 124 },
  glyphBadge: {
    width: 44,
    height: 44,
    borderRadius: 12,
    alignItems: 'center',
    justifyContent: 'center',
    marginBottom: 12,
  },
  glyphBadgeText: { fontSize: 26 },
  menuTitle: { fontSize: 16, fontWeight: '700' },
  menuSub: { fontSize: 12, marginTop: 3 },
});
