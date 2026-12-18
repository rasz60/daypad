// 숫자 · 날짜 표시. 화면에 보이는 숫자는 모두 여기를 거친다.
const nf = new Intl.NumberFormat('ko-KR', { maximumFractionDigits: 0 });
const nf1 = new Intl.NumberFormat('ko-KR', { maximumFractionDigits: 1 });

export const num = (v: number | null | undefined): string => (v == null || !Number.isFinite(v) ? '–' : nf.format(v));
export const num1 = (v: number | null | undefined): string => (v == null || !Number.isFinite(v) ? '–' : nf1.format(v));
export const won = (v: number | null | undefined): string => (v == null || !Number.isFinite(v) ? '–' : `₩${nf.format(v)}`);
export const pct = (v: number | null | undefined): string => (v == null || !Number.isFinite(v) ? '–' : `${nf1.format(v * 100)}%`);
export const signed = (v: number): string => `${v > 0 ? '+' : ''}${nf.format(v)}`;
export const hours = (minutes: number | null | undefined): string => (minutes == null ? '–' : `${num1(minutes / 60)}시간`);

export interface Delta {
  text: string;
  dir: 'up' | 'down' | 'flat';
}

/** 지난 같은 기간 대비. 이전 값이 0 이면 비교하지 않는다 */
export const delta = (cur: number, prev: number, mode: 'ratio' | 'points' = 'ratio'): Delta | null => {
  if (!Number.isFinite(cur) || !Number.isFinite(prev)) return null;
  if (mode === 'points') {
    const d = (cur - prev) * 100;
    if (Math.abs(d) < 0.05) return { text: '지난 기간과 같아요', dir: 'flat' };
    return { text: `${d > 0 ? '▲' : '▼'} ${nf1.format(Math.abs(d))}%p`, dir: d > 0 ? 'up' : 'down' };
  }
  if (prev === 0) return null;
  const r = (cur - prev) / prev;
  if (Math.abs(r) < 0.005) return { text: '지난 기간과 같아요', dir: 'flat' };
  return { text: `${r > 0 ? '▲' : '▼'} ${nf.format(Math.abs(r) * 100)}%`, dir: r > 0 ? 'up' : 'down' };
};

/** 2026-12-17 → 12월 17일 */
export const dayLabel = (d: string): string => {
  const [, m, day] = d.split('-');
  return `${Number(m)}월 ${Number(day)}일`;
};
/** 2026-12-17 → 12/17 (축 눈금) */
export const shortDay = (d: string): string => {
  const [, m, day] = d.split('-');
  return `${Number(m)}/${Number(day)}`;
};

/** 마지막 수집 시각을 사람 말로: 방금 · 12분 전 · 오늘 06:00 · 12월 15일 */
export const since = (iso: string | null | undefined, now = new Date()): string => {
  if (!iso) return '아직 받지 않았어요';
  const t = new Date(iso);
  const min = Math.round((now.getTime() - t.getTime()) / 60000);
  if (min < 1) return '방금';
  if (min < 60) return `${min}분 전`;
  const sameDay = t.toDateString() === now.toDateString();
  const hm = `${String(t.getHours()).padStart(2, '0')}:${String(t.getMinutes()).padStart(2, '0')}`;
  return sameDay ? `오늘 ${hm}` : `${t.getMonth() + 1}월 ${t.getDate()}일 ${hm}`;
};
