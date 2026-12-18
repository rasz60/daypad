// 기간 칩 (한눈에 · 채널 · 앱인토스 공통)
export type Days = '7' | '28' | '90';
export const PERIODS: { key: Days; label: string }[] = [
  { key: '7', label: '7일' },
  { key: '28', label: '28일' },
  { key: '90', label: '90일' },
];
