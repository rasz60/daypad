import React from 'react';
import { View } from 'react-native';

import { Chart } from '@/components/Chart';
import { DeltaText, Est, KV, KVGrid, Lamp, Monitor, Panel, T } from '@/components/ui';
import { delta, hours, num, num1, pct, signed, since, won } from '@/lib/format';
import {
  etaText, igEngagement, igEngagementSeries, sum, TOSS, tossCount, YPP_DAILY_HOURS, yppProgress, ytNetSubs, ytRPM, type GoalProgress,
} from '@/lib/metrics';
import { space, useTheme } from '@/theme';
import type { ChannelSummary, Connection, TossApp, TossSummary } from '@/types';

// 소스(채널 · 미니앱)별 모니터 화면과 추이 차트. 한눈에 · 채널 · 앱인토스 탭이 함께 쓴다.

export const connLamp = (c: Connection, onBezel = false) => {
  if (c.status === 'reauth') return <Lamp tone="warn" text="다시 연결해야 해요" onBezel={onBezel} />;
  if (c.status === 'error') return <Lamp tone="bad" text="수집 실패 · 다음 수집 때 다시 시도" onBezel={onBezel} />;
  if (!c.last_synced_at) return <Lamp tone="idle" text="아직 받지 않았어요" onBezel={onBezel} />;
  return <Lamp tone="good" text="수집 정상" onBezel={onBezel} />;
};

const DAY = 24 * 60 * 60 * 1000;
export const tossLamp = (a: TossApp, onBezel = false) => {
  if (!a.last_event_at) return <Lamp tone="idle" text="아직 이벤트가 없어요" onBezel={onBezel} />;
  const fresh = Date.now() - new Date(a.last_event_at).getTime() < DAY;
  return fresh ? <Lamp tone="good" text="이벤트 수신 중" onBezel={onBezel} /> : <Lamp tone="warn" text="하루 넘게 이벤트가 없어요" onBezel={onBezel} />;
};

// ── YouTube 파트너 조건: 20칸 도트 막대 ──
const BLOCKS = 20;
export const GoalBar = ({ g }: { g: GoalProgress }) => {
  const t = useTheme();
  const ratio = g.cur == null ? 0 : Math.min(1, g.cur / g.target);
  const on = Math.floor(ratio * BLOCKS);
  const done = ratio >= 1;
  return (
    <View
      style={{ marginTop: space(3) }}
      accessibilityRole="progressbar"
      accessibilityLabel={`${g.label} ${num(g.cur)}${g.unit} / ${num(g.target)}${g.unit}`}
      accessibilityValue={{ min: 0, max: g.target, now: g.cur ?? 0 }}
    >
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'baseline', flexWrap: 'wrap', columnGap: space(2) }}>
        <T variant="caption" color={t.ink}>{g.label}</T>
        <T variant="caption">
          <T variant="value">{g.cur == null ? '–' : num(g.cur)}</T> / {num(g.target)}{g.unit} · {g.cur == null ? '–' : `${Math.floor(ratio * 100)}%`}
        </T>
      </View>
      <View style={{ flexDirection: 'row', gap: 2, height: 16, marginTop: 4 }}>
        {Array.from({ length: BLOCKS }, (_, i) => (
          <View
            key={i}
            style={{ flex: 1, backgroundColor: i < on ? (done ? t.good : t.yt) : t.empty, borderWidth: i < on ? 0 : 1, borderColor: t.lo }}
          />
        ))}
      </View>
    </View>
  );
};

const Or = () => {
  const t = useTheme();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(2), marginTop: space(3) }}>
      <View style={{ flex: 1, borderTopWidth: 2, borderStyle: 'dotted', borderColor: t.grid }} />
      <T variant="small">또는</T>
      <View style={{ flex: 1, borderTopWidth: 2, borderStyle: 'dotted', borderColor: t.grid }} />
    </View>
  );
};

export const YppGoals = ({ c }: { c: ChannelSummary }) => {
  const t = useTheme();
  const [subs, watch, shorts] = yppProgress(c);
  return (
    <View>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(2), flexWrap: 'wrap' }}>
        <T variant="bold">파트너 프로그램(광고 수익) 조건</T>
        <Est text="추정치" />
      </View>
      {subs ? <GoalBar g={subs} /> : null}
      {watch ? <GoalBar g={watch} /> : null}
      <Or />
      {shorts ? <GoalBar g={shorts} /> : null}
      <View style={{ marginTop: space(3), backgroundColor: t.bg, paddingVertical: space(2), paddingHorizontal: space(2.5), gap: 2 }}>
        <T variant="caption" color={t.ink}>
          지금 속도라면 구독자는 {etaText(subs?.etaDays ?? null)}, 시청 시간은 {etaText(watch?.etaDays ?? null)} 뒤에 채워져요.
        </T>
        <T variant="small">최근 {c.period.days}일 평균 속도로 계산했어요. 12개월 시청 시간은 오래된 날이 빠지므로 더 걸릴 수 있어요.</T>
      </View>
    </View>
  );
};

const YtRevenue = ({ c }: { c: ChannelSummary }) => (
  <View>
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(2), flexWrap: 'wrap' }}>
      <T variant="caption">예상 수익 ({c.period.days}일)</T>
      <Est text="YouTube 추정 수익" />
    </View>
    <T variant="hero">{won(c.totals.revenue)}</T>
    <DeltaText d={delta(c.totals.revenue ?? 0, c.prev_totals.revenue ?? 0)} />
    <KVGrid>
      <KV label="RPM (조회 1,000회당)" value={won(ytRPM(c.totals))} />
      <KV label="CPM (광고 1,000회당)" value={won(c.totals.cpm)} />
      <KV label="수익 창출 재생" value={num(c.totals.monetized_playbacks)} />
      <KV label="구독자 순증" value={signed(ytNetSubs(c.totals))} />
    </KVGrid>
  </View>
);

const IgScreen = ({ c }: { c: ChannelSummary }) => {
  const er = igEngagement(c.totals);
  const prev = igEngagement(c.prev_totals);
  return (
    <View>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(2), flexWrap: 'wrap' }}>
        <T variant="caption">참여율 ({c.period.days}일)</T>
        <Est text="계산값" />
      </View>
      <T variant="hero">{pct(er)}</T>
      <DeltaText d={er != null && prev != null ? delta(er, prev, 'points') : null} />
      <KVGrid>
        <KV label="팔로워 순증" value={signed(c.totals.follows ?? 0)} />
        <KV label="팔로워" value={num(c.goal?.followers)} />
        <KV label="도달" value={num(c.totals.reach)} />
        <KV label="저장 · 공유" value={num((c.totals.saves ?? 0) + (c.totals.shares ?? 0))} />
      </KVGrid>
      <T variant="small" style={{ marginTop: space(2.5) }}>
        참여율 = (좋아요 + 댓글 + 저장 + 공유) ÷ 도달. 수익 금액은 Instagram API에서 제공하지 않아요.
      </T>
    </View>
  );
};

export const TossScreen = ({ s }: { s: TossSummary }) => (
  <View>
    <T variant="caption">광고 노출 ({s.period.days}일)</T>
    <T variant="hero">{num(tossCount(s.totals, TOSS.ad))}</T>
    <DeltaText d={delta(tossCount(s.totals, TOSS.ad), tossCount(s.prev_totals, TOSS.ad))} />
    <KVGrid>
      <KV label="보상형 광고 완료" value={num(tossCount(s.totals, TOSS.reward))} />
      <KV label="결제 건수" value={num(tossCount(s.totals, TOSS.purchase))} />
      <KV label="결제 금액" value={won(s.totals.amount)} />
      <KV label="고유 사용자" value={num(s.totals.users)} />
    </KVGrid>
    <T variant="small" style={{ marginTop: space(2.5) }}>
      미니앱이 보낸 이벤트로 센 숫자예요. 실제 정산 금액은 앱인토스 콘솔에서 확인하세요.
    </T>
  </View>
);

export const ChannelMonitor = ({ c }: { c: ChannelSummary }) => {
  const yt = c.connection.provider === 'youtube';
  return (
    <Monitor
      source={c.connection.provider}
      name={c.connection.name}
      label={yt ? 'YouTube 수익 창출' : 'Instagram 참여'}
      foot={connLamp(c.connection, true)}
      footRight={since(c.connection.last_synced_at)}
      style={{ flex: 1 }}
    >
      {yt ? (c.connection.monetized ? <YtRevenue c={c} /> : <YppGoals c={c} />) : <IgScreen c={c} />}
    </Monitor>
  );
};

export const TossMonitor = ({ s }: { s: TossSummary }) => (
  <Monitor
    source="toss"
    name={s.app.name}
    label="앱인토스 수익 이벤트"
    foot={tossLamp(s.app, true)}
    footRight={s.app.last_event_at ? since(s.app.last_event_at) : undefined}
    style={{ flex: 1 }}
  >
    <TossScreen s={s} />
  </Monitor>
);

/** 한눈에 화면의 소스별 추이 차트 (모니터 바로 아래) */
export const ChannelTrend = ({ c }: { c: ChannelSummary }) => {
  const t = useTheme();
  const n = c.period.dates.length;
  const uploads = c.contents
    .map((x) => x.published_at?.slice(0, 10))
    .filter((d): d is string => !!d && d >= c.period.from && d <= c.period.to);
  if (c.connection.provider === 'instagram') {
    return (
      <Panel style={{ flex: 1 }}>
        <T variant="bold">Instagram 일별 참여율</T>
        <Chart kind="line" dates={c.period.dates} values={igEngagementSeries(c.series, n)} color={t.ig} format={pct} axis={pct} label="Instagram 일별 참여율 선 그래프" marks={uploads} />
      </Panel>
    );
  }
  if (c.connection.monetized) {
    const rev = c.series.revenue ?? new Array<number>(n).fill(0);
    return (
      <Panel style={{ flex: 1 }}>
        <T variant="bold">YouTube 일별 예상 수익</T>
        <Chart kind="line" dates={c.period.dates} values={rev} color={t.yt} format={won} label={`YouTube 일별 예상 수익, 합계 ${won(sum(rev))}`} marks={uploads} />
      </Panel>
    );
  }
  const watch = (c.series.watch_minutes ?? new Array<number>(n).fill(0)).map((m) => m / 60);
  return (
    <Panel style={{ flex: 1 }}>
      <T variant="bold">YouTube 일별 시청 시간</T>
      <Chart
        kind="line"
        dates={c.period.dates}
        values={watch}
        color={t.yt}
        format={(v) => `${num1(v)}시간`}
        label={`YouTube 일별 시청 시간, 합계 ${hours(c.totals.watch_minutes)}`}
        goal={{ value: YPP_DAILY_HOURS, label: `조건 속도 (하루 ${num1(YPP_DAILY_HOURS)}시간)` }}
        marks={uploads}
      />
      <T variant="small">▼ 영상을 올린 날</T>
    </Panel>
  );
};

export const TossTrend = ({ s, height }: { s: TossSummary; height?: number }) => {
  const t = useTheme();
  const ads = s.series[TOSS.ad] ?? new Array<number>(s.period.dates.length).fill(0);
  return (
    <Panel style={{ flex: 1 }}>
      <T variant="bold">앱인토스 일별 광고 노출</T>
      <Chart kind="bar" dates={s.period.dates} values={ads} color={t.toss} format={(v) => `${num(v)}회`} label={`일별 광고 노출 막대 그래프, 합계 ${num(sum(ads))}회`} height={height} />
    </Panel>
  );
};
