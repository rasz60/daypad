const pad = (n: number): string => String(n).padStart(2, '0');

export const ymd = (d: Date): string => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
export const today = (): string => ymd(new Date());
export const parse = (s: string): Date => {
  const [y, m, d] = s.split('-').map(Number);
  return new Date(y ?? 1970, (m ?? 1) - 1, d ?? 1);
};
export const addDays = (s: string, n: number): string => {
  const d = parse(s);
  d.setDate(d.getDate() + n);
  return ymd(d);
};
export const yearAgo = (s: string): string => {
  const d = parse(s);
  d.setFullYear(d.getFullYear() - 1);
  return ymd(d);
};
const WEEK = ['일', '월', '화', '수', '목', '금', '토'];
export const weekday = (s: string): string => WEEK[parse(s).getDay()] ?? '';
export const longDate = (s: string): string => {
  const d = parse(s);
  return `${d.getMonth() + 1}월 ${d.getDate()}일 ${weekday(s)}요일`;
};
export const monthLabel = (y: number, m: number): string => `${y}년 ${m + 1}월`;
/** 그 달의 칸 목록: 앞쪽 빈칸(null) + 1일~말일 */
export const monthCells = (y: number, m: number): (string | null)[] => {
  const first = new Date(y, m, 1).getDay();
  const last = new Date(y, m + 1, 0).getDate();
  const cells: (string | null)[] = Array.from({ length: first }, () => null);
  for (let d = 1; d <= last; d++) cells.push(ymd(new Date(y, m, d)));
  return cells;
};
export const monthRange = (y: number, m: number): [string, string] => [ymd(new Date(y, m, 1)), ymd(new Date(y, m + 1, 0))];
export const shortTime = (e: { start?: string; end?: string }): string => (e.start ? e.start : '종일');
