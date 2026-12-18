// 수익 창출 핵심 지표 계산. 공급자가 주지 않는 값(참여율 · RPM · 달성 예상)은 여기서 계산하고 화면에 '계산값' · '추정치'를 붙인다.
import type { ChannelSummary, Metrics, TossTotals } from '@/types';

/**
 * YouTube 파트너 프로그램(광고 수익) 조건. 여러 2차 자료가 일치하는 값이며 공식 도움말에서 직접 확인하지 못했다.
 * 조건이 바뀌면 여기만 고친다.
 */
export const YPP = { subscribers: 1000, watchHours12m: 4000, shortsViews90d: 10_000_000 } as const;
/** 12개월에 4,000시간을 채우는 하루 속도 (차트의 목표 속도 선) */
export const YPP_DAILY_HOURS = YPP.watchHours12m / 365;

export const sum = (xs: number[] | undefined): number => (xs ?? []).reduce((a, b) => a + b, 0);
const v = (m: Metrics, k: string): number => m[k] ?? 0;

/** Instagram 참여율 = (좋아요 + 댓글 + 저장 + 공유) ÷ 도달 */
const IG_INTERACTIONS = ['likes', 'comments', 'saves', 'shares'] as const;
export const igEngagement = (m: Metrics): number | null => {
  const reach = v(m, 'reach');
  if (!reach) return null;
  return IG_INTERACTIONS.reduce((a, k) => a + v(m, k), 0) / reach;
};
export const igEngagementSeries = (s: Record<string, number[]>, n: number): number[] =>
  Array.from({ length: n }, (_, i) => {
    const reach = s.reach?.[i] ?? 0;
    if (!reach) return 0;
    return IG_INTERACTIONS.reduce((a, k) => a + (s[k]?.[i] ?? 0), 0) / reach;
  });

export const ytNetSubs = (m: Metrics): number => v(m, 'subs_gained') - v(m, 'subs_lost');
/** 조회 1,000회당 수익 (RPM) */
export const ytRPM = (m: Metrics): number | null => (v(m, 'views') ? (v(m, 'revenue') / v(m, 'views')) * 1000 : null);

export interface GoalProgress {
  key: 'subscribers' | 'watch' | 'shorts';
  label: string;
  unit: string;
  cur: number | null;
  target: number;
  /** 지금 속도로 남은 날 (모르면 null, 이미 채웠으면 0) */
  etaDays: number | null;
}

/** 파트너 조건 진행률과 지금 속도 기준 달성 예상. 속도는 조회 기간의 일 평균이다 (추정치) */
export const yppProgress = (c: ChannelSummary): GoalProgress[] => {
  const days = c.period.days || 1;
  const g = c.goal;
  const eta = (cur: number | null, target: number, perDay: number): number | null => {
    if (cur == null) return null;
    if (cur >= target) return 0;
    if (perDay <= 0) return null;
    return Math.ceil((target - cur) / perDay);
  };
  const subsPerDay = ytNetSubs(c.totals) / days;
  const watchPerDay = v(c.totals, 'watch_minutes') / 60 / days;
  return [
    { key: 'subscribers', label: '구독자', unit: '명', cur: g?.subscribers ?? null, target: YPP.subscribers, etaDays: eta(g?.subscribers ?? null, YPP.subscribers, subsPerDay) },
    // 12개월 누적은 오래된 날이 빠지므로 실제로는 더 걸릴 수 있다. 화면에 '추정치'로 표시한다
    { key: 'watch', label: '공개 영상 시청 시간 (12개월)', unit: '시간', cur: g?.watch_hours_12m ?? null, target: YPP.watchHours12m, etaDays: eta(g?.watch_hours_12m ?? null, YPP.watchHours12m, watchPerDay) },
    { key: 'shorts', label: 'Shorts 조회 (90일)', unit: '회', cur: g?.shorts_views_90d ?? null, target: YPP.shortsViews90d, etaDays: null },
  ];
};

/** 남은 날을 사람 말로 */
export const etaText = (d: number | null): string => {
  if (d == null) return '지금 속도로는 알 수 없어요';
  if (d === 0) return '채웠어요';
  if (d < 14) return `약 ${d}일`;
  if (d < 90) return `약 ${Math.round(d / 7)}주`;
  if (d < 730) return `약 ${Math.round(d / 30)}개월`;
  return '2년 넘게';
};

/** 앱인토스 수익 이벤트 (미니앱과 약속한 이름) */
export const TOSS = { ad: 'ad_impression', reward: 'ad_reward_complete', purchase: 'purchase_complete', open: 'app_open' } as const;
export const tossCount = (t: TossTotals | undefined, name: string): number => t?.events?.[name] ?? 0;
