import { LinearGradient } from 'expo-linear-gradient';
import React from 'react';
import { ActivityIndicator, Pressable, StyleSheet, Text, View, ViewStyle } from 'react-native';
import Animated, { useAnimatedStyle, useSharedValue, withSpring } from 'react-native-reanimated';

import { useTheme } from '@/theme/ThemeProvider';
import { haptics } from '@/utils/haptics';

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';

interface ButtonProps {
  label: string;
  onPress: () => void;
  variant?: Variant;
  loading?: boolean;
  disabled?: boolean;
  icon?: React.ReactNode;
  style?: ViewStyle;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/** Premium button with gradient fill, press spring animation and haptics. */
export function Button({
  label,
  onPress,
  variant = 'primary',
  loading = false,
  disabled = false,
  icon,
  style,
}: ButtonProps) {
  const theme = useTheme();
  const scale = useSharedValue(1);

  const animatedStyle = useAnimatedStyle(() => ({
    transform: [{ scale: scale.value }],
  }));

  const isDisabled = disabled || loading;

  const handlePressIn = () => {
    scale.value = withSpring(0.96, { damping: 15, stiffness: 300 });
  };
  const handlePressOut = () => {
    scale.value = withSpring(1, { damping: 15, stiffness: 300 });
  };
  const handlePress = () => {
    if (isDisabled) return;
    haptics.light();
    onPress();
  };

  const content = (
    <View style={styles.content}>
      {loading ? (
        <ActivityIndicator color={textColor(theme, variant)} />
      ) : (
        <>
          {icon}
          <Text
            style={[styles.label, { color: textColor(theme, variant), marginLeft: icon ? 8 : 0 }]}
          >
            {label}
          </Text>
        </>
      )}
    </View>
  );

  return (
    <AnimatedPressable
      onPress={handlePress}
      onPressIn={handlePressIn}
      onPressOut={handlePressOut}
      disabled={isDisabled}
      style={[
        animatedStyle,
        styles.base,
        { borderRadius: theme.radius.lg, opacity: isDisabled ? 0.55 : 1 },
        theme.shadow.md,
        style,
      ]}
    >
      {variant === 'primary' ? (
        <LinearGradient
          colors={theme.colors.gradient}
          start={{ x: 0, y: 0 }}
          end={{ x: 1, y: 1 }}
          style={[styles.fill, { borderRadius: theme.radius.lg }]}
        >
          {content}
        </LinearGradient>
      ) : (
        <View
          style={[
            styles.fill,
            { borderRadius: theme.radius.lg, backgroundColor: bgColor(theme, variant) },
            variant === 'ghost' && { borderWidth: 1, borderColor: theme.colors.border },
          ]}
        >
          {content}
        </View>
      )}
    </AnimatedPressable>
  );
}

function bgColor(theme: ReturnType<typeof useTheme>, variant: Variant): string {
  switch (variant) {
    case 'secondary':
      return theme.colors.surfaceAlt;
    case 'danger':
      return theme.colors.danger;
    case 'ghost':
      return 'transparent';
    default:
      return theme.colors.primary;
  }
}

function textColor(theme: ReturnType<typeof useTheme>, variant: Variant): string {
  if (variant === 'primary' || variant === 'danger') return '#FFFFFF';
  if (variant === 'secondary' || variant === 'ghost') return theme.colors.text;
  return '#FFFFFF';
}

const styles = StyleSheet.create({
  base: { overflow: 'hidden' },
  fill: { paddingVertical: 15, paddingHorizontal: 20 },
  content: { flexDirection: 'row', alignItems: 'center', justifyContent: 'center' },
  label: { fontSize: 16, fontWeight: '700' },
});
