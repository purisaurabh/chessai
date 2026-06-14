import { Audio } from 'expo-av';

import { useSettingsStore } from '@/store/useSettingsStore';

export type SoundEvent =
  | 'move'
  | 'capture'
  | 'check'
  | 'castle'
  | 'promote'
  | 'gameStart'
  | 'gameEnd';

/**
 * Sound manager. Audio files are intentionally not bundled by default to keep
 * the repo lightweight; drop .mp3 files into `src/assets/sounds` and register
 * them in `SOUND_SOURCES` to enable audio. Until then this no-ops gracefully so
 * the rest of the app remains fully functional.
 *
 * Example:
 *   const SOUND_SOURCES = { move: require('@/assets/sounds/move.mp3'), ... }
 */
const SOUND_SOURCES: Partial<Record<SoundEvent, number>> = {};

const cache = new Map<SoundEvent, Audio.Sound>();
let configured = false;

async function ensureConfigured() {
  if (configured) return;
  configured = true;
  try {
    await Audio.setAudioModeAsync({ playsInSilentModeIOS: true });
  } catch {
    // Non-fatal: audio simply stays disabled.
  }
}

export async function playSound(event: SoundEvent): Promise<void> {
  if (!useSettingsStore.getState().soundEnabled) return;
  const source = SOUND_SOURCES[event];
  if (!source) return;

  await ensureConfigured();
  try {
    let sound = cache.get(event);
    if (!sound) {
      const created = await Audio.Sound.createAsync(source);
      sound = created.sound;
      cache.set(event, sound);
    }
    await sound.replayAsync();
  } catch {
    // Ignore playback errors; sound is a non-critical enhancement.
  }
}

/** Maps a move's properties to the most relevant sound event. */
export function soundForMove(opts: {
  isCapture: boolean;
  isCheck: boolean;
  isCastle: boolean;
  isPromotion: boolean;
}): SoundEvent {
  if (opts.isCheck) return 'check';
  if (opts.isPromotion) return 'promote';
  if (opts.isCastle) return 'castle';
  if (opts.isCapture) return 'capture';
  return 'move';
}
