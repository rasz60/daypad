import { useColorScheme } from 'react-native';

// 모닥불 캠프(P-0005): 낮 = 맑은 숲, 밤(OS 다크 모드) = 별이 뜬 숲. 나무판 패널 + 4px 입체 테두리.
export interface Theme {
  dark: boolean;
  bg: string;
  panel: string;
  hi: string;
  lo: string;
  edge: string;
  ink: string;
  muted: string;
  accent: string;
  onAccent: string;
  green: string;
  yellow: string;
  ground: string;
  ground2: string;
  /** 사람별 색 (나 · 친구들) */
  people: string[];
  // 풍경
  sky: [string, string, string];
  star: string;
  orb: string;
  hill: string;
  tree: string;
  tree2: string;
  trunk: string;
}

const light: Theme = {
  dark: false, bg: '#bfe0b4', panel: '#d6b27a', hi: '#ebd0a0', lo: '#9d7443', edge: '#3a2412', ink: '#2b1a0c', muted: '#5e4527',
  accent: '#d9480f', onAccent: '#ffffff', green: '#2f8a3a', yellow: '#e3a800', ground: '#5a9a45', ground2: '#7dba5c',
  people: ['#2f8a3a', '#1f6fb0', '#d9650a', '#8a5bd0'],
  sky: ['#7ec8f0', '#a7dcf5', '#d4efc8'], star: '#7ec8f0', orb: '#ffe27a', hill: '#6fb86a', tree: '#2f7a3a', tree2: '#4aa04f', trunk: '#6b4423',
};

const dark: Theme = {
  dark: true, bg: '#0c1712', panel: '#3a2a1a', hi: '#5a4129', lo: '#1b130b', edge: '#050805', ink: '#f3ead8', muted: '#c7b391',
  accent: '#ff7a1a', onAccent: '#2b1200', green: '#5fbf5a', yellow: '#ffc23d', ground: '#0f2a1a', ground2: '#1a4026',
  people: ['#5fbf5a', '#5fb4e8', '#ff9b4d', '#c39bff'],
  sky: ['#0a1230', '#12204a', '#1d3560'], star: '#e8eeff', orb: '#f4f1d0', hill: '#14301f', tree: '#0f3a22', tree2: '#1b5a34', trunk: '#4a3018',
};

export const useTheme = (): Theme => (useColorScheme() === 'dark' ? dark : light);

export const space = (n: number): number => n * 4;
export const fonts = { body: 'Galmuri11', bold: 'Galmuri11Bold', head: 'Galmuri14' } as const;

/** 사람 id 로 색을 고른다. 내 것은 항상 첫 색 */
export const personColor = (theme: Theme, ownerId: string, myId: string): string => {
  if (ownerId === myId) return theme.people[0] ?? theme.green;
  let h = 0;
  for (const c of ownerId) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return theme.people[1 + (h % (theme.people.length - 1))] ?? theme.green;
};
