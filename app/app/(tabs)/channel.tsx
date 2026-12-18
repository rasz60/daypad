import React, { useState } from 'react';
import { Linking, Pressable, View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';

import * as api from '@/api/endpoints';
import { Chart, SeriesTable } from '@/components/Chart';
import { Button, Chips, DeltaText, Est, Loading, Message, Panel, Row, Screen, Spacer, Src, T, useWide } from '@/components/ui';
import { connLamp, YppGoals } from '@/features/cards';
import { useAuth } from '@/hooks/useAuth';
import { useLoad } from '@/hooks/useLoad';
import { delta, hours, num, num1, pct, signed, won } from '@/lib/format';
import { PERIODS, type Days } from '@/lib/period';
import { igEngagement, igEngagementSeries, ytNetSubs, ytRPM } from '@/lib/metrics';
import { sourceColor, space, useTheme } from '@/theme';
import type { ChannelSummary } from '@/types';

interface MetricDef {
  key: string;
  label: string;
  values: (c: ChannelSummary) => number[];
  format: (v: number) => string;
  axis?: (v: number) => string;
  disabled?: (c: ChannelSummary) => boolean;
}

const zeros = (c: ChannelSummary): number[] => new Array<number>(c.period.dates.length).fill(0);
const s = (k: string) => (c: ChannelSummary): number[] => c.series[k] ?? zeros(c);

const YT_METRICS: MetricDef[] = [
  { key: 'watch', label: '시청 시간', values: (c) => s('watch_minutes')(c).map((m) => m / 60), format: (v) => `${num1(v)}시간` },
  { key: 'views', label: '조회수', values: s('views'), format: num },
  { key: 'subs', label: '구독자 순증', values: (c) => s('subs_gained')(c).map((g, i) => g - (c.series.subs_lost?.[i] ?? 0)), format: signed },
  { key: 'revenue', label: '예상 수익', values: s('revenue'), format: won, disabled: (c) => !c.connection.monetized },
];
const IG_METRICS: MetricDef[] = [
  { key: 'er', label: '참여율', values: (c) => igEngagementSeries(c.series, c.period.dates.length), format: pct, axis: pct },
  { key: 'reach', label: '도달', values: s('reach'), format: num },
  { key: 'views', label: '조회', values: s('views'), format: num },
  { key: 'follows', label: '팔로워 순증', values: s('follows'), format: signed },
];

const Tile = ({ label, value, d, est }: { label: string; value: string; d: ReturnType<typeof delta>; est?: string }) => (
  <Panel style={{ flex: 1 }} pad={3}>
    <Row style={{ gap: space(2) }}>
      <T variant="small">{label}</T>
      {est ? <Est text={est} /> : null}
    </Row>
    <T variant="head" style={{ fontVariant: ['tabular-nums'] }}>{value}</T>
    <DeltaText d={d} />
  </Panel>
);

const Tiles = ({ c }: { c: ChannelSummary }) => {
  const wide = useWide();
  const m = c.totals;
  const p = c.prev_totals;
  let tiles: React.ReactNode;
  if (c.connection.provider === 'instagram') {
    const er = igEngagement(m);
    const per = igEngagement(p);
    tiles = (
      <>
        <Tile label="참여율" value={pct(er)} d={er != null && per != null ? delta(er, per, 'points') : null} est="계산값" />
        <Tile label="팔로워 순증" value={signed(m.follows ?? 0)} d={delta(m.follows ?? 0, p.follows ?? 0)} />
        <Tile label="도달" value={num(m.reach)} d={delta(m.reach ?? 0, p.reach ?? 0)} />
      </>
    );
  } else if (c.connection.monetized) {
    tiles = (
      <>
        <Tile label="예상 수익" value={won(m.revenue)} d={delta(m.revenue ?? 0, p.revenue ?? 0)} est="추정치" />
        <Tile label="RPM (조회 1,000회당)" value={won(ytRPM(m))} d={delta(ytRPM(m) ?? 0, ytRPM(p) ?? 0)} est="계산값" />
        <Tile label="CPM (광고 1,000회당)" value={won(m.cpm)} d={delta(m.cpm ?? 0, p.cpm ?? 0)} />
      </>
    );
  } else {
    tiles = (
      <>
        <Tile label="구독자 순증" value={signed(ytNetSubs(m))} d={delta(ytNetSubs(m), ytNetSubs(p))} />
        <Tile label="시청 시간" value={hours(m.watch_minutes)} d={delta(m.watch_minutes ?? 0, p.watch_minutes ?? 0)} />
        <Tile label="조회수" value={num(m.views)} d={delta(m.views ?? 0, p.views ?? 0)} />
      </>
    );
  }
  return <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(3) }}>{tiles}</View>;
};

const Trend = ({ c }: { c: ChannelSummary }) => {
  const t = useTheme();
  const defs = c.connection.provider === 'youtube' ? YT_METRICS : IG_METRICS;
  const [key, setKey] = useState<string>(defs[0]!.key);
  const [table, setTable] = useState<boolean>(false);
  const def = defs.find((d) => d.key === key) ?? defs[0]!;
  const values = def.values(c);
  return (
    <Panel>
      <Row>
        <T variant="bold">일별 추이</T>
        <Spacer />
        <Chips label="지표" options={defs.map((d) => ({ key: d.key, label: d.label, disabled: d.disabled?.(c) }))} value={def.key} onChange={setKey} />
        <Button title={table ? '차트로 보기' : '표로 보기'} kind="ghost" small onPress={() => setTable((v) => !v)} />
      </Row>
      <View style={{ marginTop: space(2) }}>
        {table ? (
          <SeriesTable dates={c.period.dates} values={values} format={def.format} valueLabel={def.label} />
        ) : (
          <Chart kind="line" dates={c.period.dates} values={values} color={sourceColor(t, c.connection.provider)} format={def.format} axis={def.axis} label={`${c.connection.name} 일별 ${def.label} 선 그래프`} height={240} />
        )}
      </View>
    </Panel>
  );
};

const ContentTable = ({ c }: { c: ChannelSummary }) => {
  const t = useTheme();
  const yt = c.connection.provider === 'youtube';
  const extraLabel = yt ? (c.connection.monetized ? '예상 수익' : '시청 시간') : '도달';
  const extra = (m: Record<string, number>): string => (yt ? (c.connection.monetized ? won(m.revenue) : hours(m.watch_minutes)) : num(m.reach));
  const cell = { paddingVertical: 6, borderBottomWidth: 2, borderStyle: 'dotted' as const, borderColor: t.grid };
  return (
    <Panel>
      <T variant="bold">{yt ? `영상별 (최근 28일 조회 순)` : '게시물별 (최근 25개)'}</T>
      <View style={[cell, { flexDirection: 'row', gap: space(2), marginTop: space(2), borderStyle: 'solid' }]}>
        <T variant="small" style={{ flex: 1 }}>{yt ? '영상' : '게시물'}</T>
        <T variant="small" style={{ width: 64, textAlign: 'right' }}>조회</T>
        <T variant="small" style={{ width: 80, textAlign: 'right' }}>{extraLabel}</T>
      </View>
      {c.contents.length === 0 ? <T variant="caption" style={{ paddingVertical: space(3) }}>아직 받은 콘텐츠가 없어요.</T> : null}
      {c.contents.slice(0, 20).map((x) => (
        <Pressable
          key={x.content_id}
          accessibilityRole="link"
          accessibilityLabel={`${x.title || '제목 없음'} 열기`}
          onPress={() => x.url && void Linking.openURL(x.url)}
          style={[cell, { flexDirection: 'row', gap: space(2), alignItems: 'center' }]}
        >
          <T variant="caption" color={t.ink} numberOfLines={1} style={{ flex: 1 }}>{x.title || '제목 없음'}</T>
          <T variant="caption" color={t.ink} style={{ width: 64, textAlign: 'right' }}>{num(x.metrics.views)}</T>
          <T variant="caption" color={t.ink} style={{ width: 80, textAlign: 'right' }}>{extra(x.metrics)}</T>
        </Pressable>
      ))}
    </Panel>
  );
};

const ChannelPage = () => {
  const wide = useWide();
  const { me } = useAuth();
  const params = useLocalSearchParams<{ id?: string }>();
  const conns = me?.connections ?? [];
  const id = params.id && conns.some((c) => c.id === params.id) ? params.id : conns[0]?.id;
  const [days, setDays] = useState<Days>('28');
  const { data, loading, error } = useLoad(() => (id ? api.fetchChannel(id, Number(days)) : Promise.resolve(undefined)), [id, days]);

  if (!conns.length) {
    return (
      <Screen>
        <Panel>
          <View style={{ gap: space(3), alignItems: 'flex-start' }}>
            <T variant="title">연결한 채널이 없어요</T>
            <T variant="caption">YouTube 채널이나 Instagram 계정을 연결하면 채널별 추이와 콘텐츠 성과를 볼 수 있어요.</T>
            <Button title="연결하러 가기" onPress={() => router.navigate('/connect')} />
          </View>
        </Panel>
      </Screen>
    );
  }

  return (
    <Screen>
      {conns.length > 1 ? (
        <Chips
          label="채널"
          options={conns.map((c) => ({ key: c.id, label: `${c.name} (${c.provider === 'youtube' ? 'YouTube' : 'Instagram'})` }))}
          value={id ?? ''}
          onChange={(v) => router.setParams({ id: v })}
        />
      ) : null}
      {data ? (
        <Row>
          <Src source={data.connection.provider} />
          <T variant="title" role="header">{data.connection.name}</T>
          {connLamp(data.connection)}
          <Spacer />
          <Chips label="기간" options={PERIODS} value={days} onChange={setDays} />
        </Row>
      ) : null}
      <Message text={error} />
      {loading && !data ? <Loading /> : null}
      {data ? (
        <>
          <Tiles c={data} />
          <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(4), alignItems: 'flex-start' }}>
            <View style={{ flex: wide ? 2 : undefined, width: wide ? undefined : '100%', gap: space(4), minWidth: 0 }}>
              <Trend key={data.connection.id} c={data} />
              {data.connection.provider === 'youtube' && !data.connection.monetized ? (
                <Panel>
                  <YppGoals c={data} />
                </Panel>
              ) : null}
            </View>
            <View style={{ flex: wide ? 1 : undefined, width: wide ? undefined : '100%', minWidth: 0 }}>
              <ContentTable c={data} />
            </View>
          </View>
        </>
      ) : null}
    </Screen>
  );
};

export default ChannelPage;
