import { LinearGradient } from 'expo-linear-gradient';
import React, { useEffect } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import Animated, {
  Easing,
  useAnimatedStyle,
  useSharedValue,
  withDelay,
  withSequence,
  withSpring,
  withTiming,
} from 'react-native-reanimated';

import { ScreenProps } from '@/app/navigation/types';
import { brand } from '@/theme/palette';
import { useTheme } from '@/theme/ThemeProvider';

const SPLASH_DURATION = 2200;

export function SplashScreen({ navigation }: ScreenProps<'Splash'>) {
  const theme = useTheme();
  const scale = useSharedValue(0.6);
  const opacity = useSharedValue(0);
  const rotate = useSharedValue(-12);
  const titleOpacity = useSharedValue(0);

  useEffect(() => {
    opacity.value = withTiming(1, { duration: 600, easing: Easing.out(Easing.cubic) });
    scale.value = withSequence(
      withSpring(1.08, { damping: 8, stiffness: 120 }),
      withSpring(1, { damping: 12, stiffness: 140 }),
    );
    rotate.value = withTiming(0, { duration: 800, easing: Easing.out(Easing.back(1.6)) });
    titleOpacity.value = withDelay(500, withTiming(1, { duration: 700 }));

    const timer = setTimeout(() => {
      navigation.replace('Home');
    }, SPLASH_DURATION);
    return () => clearTimeout(timer);
  }, [navigation, opacity, rotate, scale, titleOpacity]);

  const logoStyle = useAnimatedStyle(() => ({
    opacity: opacity.value,
    transform: [{ scale: scale.value }, { rotate: `${rotate.value}deg` }],
  }));

  const titleStyle = useAnimatedStyle(() => ({ opacity: titleOpacity.value }));

  return (
    <LinearGradient colors={['#0F1115', '#1A1432', '#0F1115']} style={styles.container}>
      <Animated.View style={[styles.logoWrap, logoStyle]}>
        <LinearGradient
          colors={[brand.indigo, brand.violet]}
          start={{ x: 0, y: 0 }}
          end={{ x: 1, y: 1 }}
          style={styles.logo}
        >
          <Text style={styles.logoGlyph}>♞</Text>
        </LinearGradient>
      </Animated.View>

      <Animated.View style={titleStyle}>
        <Text style={[styles.title, { color: theme.colors.text }]}>ChessAI</Text>
        <Text style={[styles.subtitle, { color: theme.colors.textMuted }]}>
          Master the board. Powered by Stockfish.
        </Text>
      </Animated.View>

      <View style={styles.footer}>
        <View style={[styles.dot, { backgroundColor: brand.gold }]} />
      </View>
    </LinearGradient>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  logoWrap: { marginBottom: 28 },
  logo: {
    width: 120,
    height: 120,
    borderRadius: 34,
    alignItems: 'center',
    justifyContent: 'center',
    shadowColor: brand.indigo,
    shadowOpacity: 0.6,
    shadowRadius: 30,
    shadowOffset: { width: 0, height: 12 },
    elevation: 16,
  },
  logoGlyph: { fontSize: 68, color: '#FFFFFF' },
  title: { fontSize: 40, fontWeight: '800', textAlign: 'center', letterSpacing: 0.5 },
  subtitle: { fontSize: 14, textAlign: 'center', marginTop: 8 },
  footer: { position: 'absolute', bottom: 64, flexDirection: 'row', gap: 8 },
  dot: { width: 10, height: 10, borderRadius: 5, opacity: 0.9 },
});
