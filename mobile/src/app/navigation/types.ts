import { NativeStackScreenProps } from '@react-navigation/native-stack';

/** Root navigation parameter list — the single source of truth for routes. */
export type RootStackParamList = {
  Splash: undefined;
  Home: undefined;
  NewGame: undefined;
  Game: { gameId?: string };
  History: undefined;
  Statistics: undefined;
  Settings: undefined;
  About: undefined;
};

export type ScreenProps<T extends keyof RootStackParamList> = NativeStackScreenProps<
  RootStackParamList,
  T
>;
