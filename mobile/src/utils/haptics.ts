import * as Haptics from 'expo-haptics';

import { useSettingsStore } from '@/store/useSettingsStore';

/**
 * Thin haptics wrapper that respects the user's haptics preference. All calls
 * are best-effort and safe to invoke on platforms without haptic hardware.
 */
function enabled(): boolean {
  return useSettingsStore.getState().hapticsEnabled;
}

export const haptics = {
  light() {
    if (enabled()) void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light);
  },
  medium() {
    if (enabled()) void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Medium);
  },
  heavy() {
    if (enabled()) void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Heavy);
  },
  success() {
    if (enabled()) void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success);
  },
  warning() {
    if (enabled()) void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Warning);
  },
  error() {
    if (enabled()) void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Error);
  },
};
