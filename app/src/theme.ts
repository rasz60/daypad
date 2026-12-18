import { useColorScheme } from 'react-native';

// 스튜디오(P-0006) '방송 조정실': 회청색 패널 + 4px 입체 테두리, 채널마다 모니터 한 대.
// 채널 색(yt · ig · toss)은 dataviz 검증기로 낮 · 밤 표면에서 색각 이상까지 확인한 값이다. 바꾸면 다시 검증한다.
export interface Theme {
  dark: boolean;
  bg: string;
  panel: string;
  hi: string;
  lo: string;
  edge: string;
  ink: string;
  muted: string;
  grid: string;
  empty: string;
  bezel: string;
  bezelHi: string;
  bezelLo: string;
  bezelInk: string;
  bezelMuted: string;
  yt: string;
  ig: string;
  toss: string;
  good: string;
  warn: string;
  bad: string;
  btn: string;
  onBtn: string;
  focus: string;
}

const light: Theme = {
  dark: false, bg: '#cfe0ec', panel: '#f4f8fb', hi: '#ffffff', lo: '#9fb6c8', edge: '#17324a', ink: '#10263a', muted: '#4a6378',
  grid: '#d5e1ea', empty: '#dbe6ee', bezel: '#2b3a4a', bezelHi: '#4a5f74', bezelLo: '#121a23', bezelInk: '#d8e4ee', bezelMuted: '#9fb4c7',
  yt: '#d93a2f', ig: '#b0359a', toss: '#2b6fd6', good: '#2f8a3a', warn: '#b87800', bad: '#c4321f', btn: '#17324a', onBtn: '#ffffff', focus: '#2b6fd6',
};

const dark: Theme = {
  dark: true, bg: '#0f1f30', panel: '#1b2f45', hi: '#2c4a68', lo: '#0a1522', edge: '#050b12', ink: '#e6f0f8', muted: '#9fb4c7',
  grid: '#2a4058', empty: '#24394f', bezel: '#0b141d', bezelHi: '#24364a', bezelLo: '#000000', bezelInk: '#d8e4ee', bezelMuted: '#9fb4c7',
  yt: '#f2584c', ig: '#cf5fc4', toss: '#4b93f2', good: '#5fbf5a', warn: '#ffc23d', bad: '#ff6b5e', btn: '#e6f0f8', onBtn: '#0f1f30', focus: '#4b93f2',
};

export const THEMES = { light, dark } as const;

export const useTheme = (): Theme => (useColorScheme() === 'dark' ? dark : light);

export const space = (n: number): number => n * 4;
export const fonts = { body: 'Galmuri11', bold: 'Galmuri11Bold', head: 'Galmuri14', mono: 'GalmuriMono11' } as const;

export type Source = 'youtube' | 'instagram' | 'toss';
export const sourceColor = (t: Theme, s: Source): string => (s === 'youtube' ? t.yt : s === 'instagram' ? t.ig : t.toss);
export const SOURCE_NAME: Record<Source, string> = { youtube: 'YouTube', instagram: 'Instagram', toss: '앱인토스' };
