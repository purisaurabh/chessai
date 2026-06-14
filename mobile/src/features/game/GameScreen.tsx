import React, { useCallback, useEffect, useRef } from 'react';
import {
  ActivityIndicator,
  Alert,
  StyleSheet,
  Text,
  useWindowDimensions,
  View,
} from 'react-native';
import Animated, { FadeInUp } from 'react-native-reanimated';

import { ScreenProps } from '@/app/navigation/types';
import { Button } from '@/components/Button';
import { Card } from '@/components/Card';
import { Screen } from '@/components/Screen';
import { Game, GameStatus } from '@/services/api/types';
import { useGameStore } from '@/store/useGameStore';
import { useTheme } from '@/theme/ThemeProvider';
import { haptics } from '@/utils/haptics';
import { playSound, soundForMove } from '@/utils/sound';

import { Board } from './components/Board';
import { CapturedTray, materialAdvantage } from './components/CapturedTray';
import { MoveHistory } from './components/MoveHistory';

export function GameScreen({ navigation }: ScreenProps<'Game'>) {
  const theme = useTheme();
  const { width } = useWindowDimensions();
  const { view, thinking, hinting, error, lastMove, hint, submitMove, requestHint, resign } =
    useGameStore();

  const prevPlyRef = useRef(0);

  const boardSize = Math.min(width - theme.spacing(8), 460);

  // Sound + haptic feedback whenever a new move appears.
  useEffect(() => {
    if (!view) return;
    const moves = view.moves;
    if (moves.length > prevPlyRef.current) {
      const last = moves[moves.length - 1];
      if (last) {
        const isCastle = last.san === 'O-O' || last.san === 'O-O-O';
        void playSound(
          soundForMove({
            isCapture: last.isCapture,
            isCheck: last.isCheck,
            isCastle,
            isPromotion: last.uci.length === 5,
          }),
        );
        if (last.isCheck) haptics.warning();
      }
    }
    prevPlyRef.current = moves.length;
  }, [view]);

  // Terminal-state feedback.
  useEffect(() => {
    if (view && view.game.status !== 'active') {
      void playSound('gameEnd');
      haptics.success();
    }
  }, [view]);

  const onMove = useCallback(
    (uci: string) => {
      void submitMove(uci);
    },
    [submitMove],
  );

  const onHint = useCallback(() => {
    haptics.light();
    void requestHint();
  }, [requestHint]);

  const confirmResign = () => {
    Alert.alert('Resign game?', 'This will count as a loss.', [
      { text: 'Cancel', style: 'cancel' },
      { text: 'Resign', style: 'destructive', onPress: () => void resign() },
    ]);
  };

  if (!view) {
    return (
      <Screen>
        <View style={styles.centered}>
          {error ? (
            <>
              <Text style={[styles.errorTitle, { color: theme.colors.text }]}>
                Game unavailable
              </Text>
              <Text style={[styles.errorBody, { color: theme.colors.textMuted }]}>{error}</Text>
              <Button
                label="Back to Home"
                variant="secondary"
                onPress={() => navigation.replace('Home')}
              />
            </>
          ) : (
            <ActivityIndicator color={theme.colors.primary} size="large" />
          )}
        </View>
      </Screen>
    );
  }

  const { game, moves, legalMoves } = view;
  const isOver = game.status !== 'active';
  const humanTurn = game.turnColor === game.humanColor && !isOver;

  return (
    <Screen scroll>
      <PlayerBar
        name="Stockfish AI"
        meta={capitalize(game.difficulty)}
        captured={game.capturedByAi}
        capturedColor={game.humanColor === 'white' ? 'w' : 'b'}
        advantage={materialAdvantage(game.capturedByAi) - materialAdvantage(game.capturedByYou)}
        active={!humanTurn && !isOver}
        thinking={thinking}
        isAi
      />

      <View style={styles.boardWrap}>
        <Board
          fen={game.fen}
          orientation={game.humanColor}
          legalMoves={legalMoves}
          humanColor={game.humanColor}
          lastMove={lastMove}
          hint={hint ? { from: hint.from, to: hint.to } : null}
          inCheck={game.inCheck}
          interactable={humanTurn && !thinking}
          size={boardSize}
          onMove={onMove}
        />
      </View>

      <PlayerBar
        name="You"
        meta={capitalize(game.humanColor)}
        captured={game.capturedByYou}
        capturedColor={game.humanColor === 'white' ? 'b' : 'w'}
        advantage={materialAdvantage(game.capturedByYou) - materialAdvantage(game.capturedByAi)}
        active={humanTurn}
        thinking={false}
      />

      <StatusBanner game={game} />

      {error && !isOver && (
        <Text style={[styles.inlineError, { color: theme.colors.danger }]}>{error}</Text>
      )}

      {hint && !isOver && (
        <Animated.View entering={FadeInUp.duration(200)} style={styles.hintWrap}>
          <Card style={{ borderColor: theme.colors.primary, borderWidth: 1.5 }}>
            <Text style={[styles.hintTitle, { color: theme.colors.primary }]}>
              💡 Suggested: {hint.san || `${hint.from}→${hint.to}`}
            </Text>
            <Text style={[styles.hintMeta, { color: theme.colors.textMuted }]}>
              {formatEval(hint.scoreCp, hint.mateIn, game.turnColor === 'white')} · depth{' '}
              {hint.depth}
            </Text>
          </Card>
        </Animated.View>
      )}

      <Card style={{ marginTop: 14 }}>
        <Text style={[styles.sectionTitle, { color: theme.colors.textMuted }]}>MOVES</Text>
        <MoveHistory moves={moves} />
      </Card>

      <View style={styles.controls}>
        {isOver ? (
          <>
            <Button
              label="New Game"
              onPress={() => navigation.replace('NewGame')}
              style={styles.flex}
            />
            <Button
              label="Home"
              variant="secondary"
              onPress={() => navigation.replace('Home')}
              style={styles.flex}
            />
          </>
        ) : (
          <>
            <Button
              label="Hint"
              variant="secondary"
              onPress={onHint}
              loading={hinting}
              disabled={!humanTurn || thinking}
              style={styles.flex}
            />
            <Button label="Resign" variant="danger" onPress={confirmResign} style={styles.flex} />
          </>
        )}
      </View>
    </Screen>
  );
}

interface PlayerBarProps {
  name: string;
  meta: string;
  captured: string[];
  capturedColor: 'w' | 'b';
  advantage: number;
  active: boolean;
  thinking: boolean;
  isAi?: boolean;
}

function PlayerBar({
  name,
  meta,
  captured,
  capturedColor,
  advantage,
  active,
  thinking,
  isAi,
}: PlayerBarProps) {
  const theme = useTheme();
  return (
    <View
      style={[
        styles.playerBar,
        {
          backgroundColor: theme.colors.card,
          borderColor: active ? theme.colors.primary : theme.colors.border,
          borderWidth: active ? 2 : StyleSheet.hairlineWidth,
        },
      ]}
    >
      <View style={[styles.avatar, { backgroundColor: theme.colors.surfaceAlt }]}>
        <Text style={styles.avatarGlyph}>{isAi ? '🤖' : '♟'}</Text>
      </View>
      <View style={styles.flex}>
        <View style={styles.playerHeader}>
          <Text style={[styles.playerName, { color: theme.colors.text }]}>{name}</Text>
          <Text style={[styles.playerMeta, { color: theme.colors.textMuted }]}>{meta}</Text>
        </View>
        <CapturedTray
          captured={captured}
          pieceColor={capturedColor}
          advantage={advantage > 0 ? advantage : undefined}
        />
      </View>
      {thinking && <ActivityIndicator color={theme.colors.primary} />}
      {active && !thinking && (
        <View style={[styles.turnDot, { backgroundColor: theme.colors.success }]} />
      )}
    </View>
  );
}

function StatusBanner({ game }: { game: Game }) {
  const theme = useTheme();
  const { text, color } = statusLabel(game, theme.colors.text);

  return (
    <Animated.View entering={FadeInUp.duration(250)} style={styles.statusWrap}>
      <Text style={[styles.statusText, { color }]}>{text}</Text>
    </Animated.View>
  );
}

function statusLabel(game: Game, defaultColor: string): { text: string; color: string } {
  if (game.status === ('active' as GameStatus)) {
    if (game.inCheck) return { text: 'Check!', color: '#E74C6F' };
    return {
      text: game.turnColor === game.humanColor ? 'Your move' : 'AI is thinking…',
      color: defaultColor,
    };
  }
  const youWin =
    (game.humanColor === 'white' && game.result === 'white_wins') ||
    (game.humanColor === 'black' && game.result === 'black_wins');

  switch (game.status) {
    case 'checkmate':
      return youWin
        ? { text: 'Checkmate — You win! 🏆', color: '#2ECC71' }
        : { text: 'Checkmate — You lose', color: '#E74C6F' };
    case 'stalemate':
      return { text: 'Stalemate — Draw', color: '#F39C12' };
    case 'draw':
      return { text: 'Draw', color: '#F39C12' };
    case 'resigned':
      return youWin
        ? { text: 'Opponent resigned — You win!', color: '#2ECC71' }
        : { text: 'You resigned', color: '#E74C6F' };
    default:
      return { text: 'Game over', color: defaultColor };
  }
}

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

/**
 * Formats an engine evaluation for display. The engine reports the score from
 * the side-to-move's perspective; we convert to the conventional
 * white-positive scale so "+1.5" always means white is better.
 */
function formatEval(scoreCp: number, mateIn: number, whiteToMove: boolean): string {
  const sign = whiteToMove ? 1 : -1;
  if (mateIn !== 0) {
    const m = Math.abs(mateIn) * (mateIn > 0 ? sign : -sign);
    return `Mate in ${Math.abs(m)}`;
  }
  const pawns = ((scoreCp * sign) / 100).toFixed(1);
  const prefix = Number(pawns) > 0 ? '+' : '';
  return `Eval ${prefix}${pawns}`;
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  centered: { flex: 1, alignItems: 'center', justifyContent: 'center', gap: 12 },
  errorTitle: { fontSize: 20, fontWeight: '700' },
  errorBody: { fontSize: 14, textAlign: 'center', marginBottom: 12 },
  boardWrap: { alignItems: 'center', marginVertical: 12 },
  playerBar: {
    flexDirection: 'row',
    alignItems: 'center',
    borderRadius: 16,
    padding: 10,
    gap: 12,
  },
  avatar: {
    width: 42,
    height: 42,
    borderRadius: 12,
    alignItems: 'center',
    justifyContent: 'center',
  },
  avatarGlyph: { fontSize: 22 },
  playerHeader: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' },
  playerName: { fontSize: 15, fontWeight: '700' },
  playerMeta: { fontSize: 12, fontWeight: '600' },
  turnDot: { width: 12, height: 12, borderRadius: 6 },
  statusWrap: { alignItems: 'center', marginTop: 14 },
  statusText: { fontSize: 18, fontWeight: '800' },
  inlineError: { textAlign: 'center', marginTop: 8, fontSize: 13 },
  hintWrap: { marginTop: 12 },
  hintTitle: { fontSize: 15, fontWeight: '800' },
  hintMeta: { fontSize: 12, marginTop: 3 },
  sectionTitle: { fontSize: 12, fontWeight: '700', letterSpacing: 1.2, marginBottom: 8 },
  controls: { flexDirection: 'row', gap: 12, marginTop: 16, marginBottom: 24 },
});
