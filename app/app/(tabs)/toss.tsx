import React, { useState } from 'react';
import { Platform, ScrollView, Text, View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';

import * as api from '@/api/endpoints';
import { Chart, SeriesTable } from '@/components/Chart';
import { Button, Chips, DeltaText, Loading, Message, Panel, Row, Screen, Spacer, Src, T, useWide } from '@/components/ui';
import { tossLamp } from '@/features/cards';
import { useAuth } from '@/hooks/useAuth';
import { useLoad } from '@/hooks/useLoad';
import { delta, num, since, won } from '@/lib/format';
import { freshKey } from '@/lib/keys';
import { TOSS, tossCount } from '@/lib/metrics';
import { PERIODS, type Days } from '@/lib/period';
import { fonts, space, useTheme } from '@/theme';
import type { TossSummary } from '@/types';

/** 미니앱에 붙일 코드. 이벤트 이름은 백엔드와 약속한 이름(TOSS)을 그대로 쓴다 */
const snippet = (endpoint: string, key: string): string => `const KEY = '${key}';
const anon = localStorage.anon ??= crypto.randomUUID(); // 토스 사용자 정보는 보내지 않아요
export const track = (name, props) =>
  fetch(\`${endpoint}\${KEY}\`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ events: [{ name, ts: Date.now(), anon_id: anon, props }] }),
  }).catch(() => {});

// 미니앱이 열렸을 때
track('${TOSS.open}');
// 광고가 보였을 때
track('${TOSS.ad}', { placement: 'result_bottom' });
// 보상형 광고를 끝까지 봤을 때
track('${TOSS.reward}');
// 결제가 끝났을 때 (amount: 원)
track('${TOSS.purchase}', { amount: 1900, sku: 'pro' });`;

const Tile = ({ label, value, d }: { label: string; value: string; d: ReturnType<typeof delta> }) => (
  <Panel style={{ flex: 1 }} pad={3}>
    <T variant="small">{label}</T>
    <T variant="head" style={{ fontVariant: ['tabular-nums'] }}>{value}</T>
    <DeltaText d={d} />
  </Panel>
);

const Ranking = ({ s }: { s: TossSummary }) => {
  const t = useTheme();
  const rank = (s.ranking ?? []).slice(0, 10);
  const max = Math.max(1, ...rank.map((r) => r.count));
  return (
    <Panel>
      <T variant="bold">많이 일어난 이벤트</T>
      <View style={{ marginTop: space(2.5), gap: space(1.5) }}>
        {rank.length === 0 ? <T variant="caption">이 기간에 들어온 이벤트가 없어요.</T> : null}
        {rank.map((r) => (
          <View key={r.name} style={{ flexDirection: 'row', alignItems: 'center', gap: space(2) }} accessibilityLabel={`${r.name} ${num(r.count)}회`}>
            <T variant="caption" color={t.ink} numberOfLines={1} style={{ width: 168 }}>
              {r.name}{r.name === TOSS.purchase ? ' ₩' : ''}
            </T>
            <View style={{ flex: 1, height: 12 }}>
              <View style={{ width: `${Math.max(1, (r.count / max) * 100)}%`, height: 12, backgroundColor: t.toss, borderTopRightRadius: 4, borderBottomRightRadius: 4 }} />
            </View>
            <T variant="caption" color={t.ink} style={{ width: 56, textAlign: 'right' }}>{num(r.count)}</T>
          </View>
        ))}
      </View>
      <T variant="small" style={{ marginTop: space(3) }}>
        광고 · 결제 이벤트 이름은 아래 코드의 이름을 그대로 쓰면 대시보드 수익 칸에 자동으로 잡혀요.
      </T>
    </Panel>
  );
};

const CodePanel = ({ s, endpoint }: { s: TossSummary; endpoint: string }) => {
  const t = useTheme();
  const key = freshKey(s.app.id);
  const code = snippet(endpoint, key ?? `여기에_수집_키 (끝자리 ${s.app.key_hint})`);
  const [copied, setCopied] = useState<string>('');
  const copy = async (): Promise<void> => {
    try {
      await navigator.clipboard.writeText(code);
      setCopied('복사했어요.');
    } catch {
      setCopied('복사하지 못했어요. 코드를 직접 선택해 주세요.');
    }
  };
  return (
    <Panel>
      <Row>
        <T variant="bold">미니앱에 붙일 코드</T>
        <Spacer />
        {Platform.OS === 'web' ? <Button title="코드 복사" onPress={() => void copy()} /> : null}
      </Row>
      <T variant="caption" style={{ marginTop: space(1.5) }}>
        {key
          ? '방금 발급한 수집 키가 들어 있어요. 이 화면을 벗어나면 키 원문은 다시 볼 수 없어요.'
          : `수집 키(끝자리 ${s.app.key_hint})는 발급할 때 한 번만 보여요. 잃어버렸다면 연결 탭에서 다시 발급하세요.`}
      </T>
      <View aria-live="polite" accessibilityLiveRegion="polite">{copied ? <T variant="small" color={t.good}>{copied}</T> : null}</View>
      <ScrollView horizontal style={{ backgroundColor: t.edge, marginTop: space(2.5) }} contentContainerStyle={{ padding: space(3) }}>
        <Text selectable style={{ fontFamily: fonts.mono, fontSize: 11, lineHeight: 18, color: '#d8e4ee' }}>{code}</Text>
      </ScrollView>
    </Panel>
  );
};

const TossPage = () => {
  const wide = useWide();
  const t = useTheme();
  const { me } = useAuth();
  const params = useLocalSearchParams<{ id?: string }>();
  const apps = me?.toss_apps ?? [];
  const id = params.id && apps.some((a) => a.id === params.id) ? params.id : apps[0]?.id;
  const [days, setDays] = useState<Days>('28');
  const [table, setTable] = useState<boolean>(false);
  const { data, loading, error } = useLoad(() => (id ? api.fetchTossApp(id, Number(days)) : Promise.resolve(undefined)), [id, days]);

  if (!apps.length) {
    return (
      <Screen>
        <Panel>
          <View style={{ gap: space(3), alignItems: 'flex-start' }}>
            <T variant="title">등록한 미니앱이 없어요</T>
            <T variant="caption">
              앱인토스는 통계 API가 없어서, 미니앱이 이벤트를 직접 보내 주어야 해요. 연결 탭에서 미니앱을 등록하고 수집 키를 받으세요.
            </T>
            <Button title="미니앱 등록하러 가기" onPress={() => router.navigate('/connect')} />
          </View>
        </Panel>
      </Screen>
    );
  }

  const ads = data ? data.series[TOSS.ad] ?? new Array<number>(data.period.dates.length).fill(0) : [];
  return (
    <Screen>
      {apps.length > 1 ? (
        <Chips label="미니앱" options={apps.map((a) => ({ key: a.id, label: a.name }))} value={id ?? ''} onChange={(v) => router.setParams({ id: v })} />
      ) : null}
      {data ? (
        <Row>
          <Src source="toss" />
          <T variant="title" role="header">{data.app.name}</T>
          {tossLamp(data.app)}
          {data.app.last_event_at ? <T variant="small">마지막 {since(data.app.last_event_at)}</T> : null}
          <Spacer />
          <Chips label="기간" options={PERIODS} value={days} onChange={setDays} />
        </Row>
      ) : null}
      <Message text={error} />
      {loading && !data ? <Loading /> : null}
      {data ? (
        <>
          <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(3) }}>
            <Tile label="광고 노출" value={num(tossCount(data.totals, TOSS.ad))} d={delta(tossCount(data.totals, TOSS.ad), tossCount(data.prev_totals, TOSS.ad))} />
            <Tile label={`결제 금액 (${num(tossCount(data.totals, TOSS.purchase))}건)`} value={won(data.totals.amount)} d={delta(data.totals.amount, data.prev_totals.amount)} />
            <Tile label="고유 사용자" value={num(data.totals.users)} d={delta(data.totals.users, data.prev_totals.users)} />
          </View>
          <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(4), alignItems: 'flex-start' }}>
            <View style={{ flex: wide ? 2 : undefined, width: wide ? undefined : '100%', minWidth: 0 }}>
              <Panel>
                <Row>
                  <T variant="bold">일별 광고 노출</T>
                  <Spacer />
                  <Button title={table ? '차트로 보기' : '표로 보기'} kind="ghost" small onPress={() => setTable((v) => !v)} />
                </Row>
                {table ? (
                  <SeriesTable dates={data.period.dates} values={ads} format={(v) => `${num(v)}회`} valueLabel="광고 노출" />
                ) : (
                  <Chart kind="bar" dates={data.period.dates} values={ads} color={t.toss} format={(v) => `${num(v)}회`} label="일별 광고 노출 막대 그래프" height={240} />
                )}
              </Panel>
            </View>
            <View style={{ flex: wide ? 1 : undefined, width: wide ? undefined : '100%', minWidth: 0 }}>
              <Ranking s={data} />
            </View>
          </View>
          <CodePanel s={data} endpoint={me?.ingest_base ?? ''} />
        </>
      ) : null}
    </Screen>
  );
};

export default TossPage;
