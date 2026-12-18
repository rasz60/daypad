import React, { useState } from 'react';
import { Linking, Pressable, View } from 'react-native';
import { router } from 'expo-router';

import * as api from '@/api/endpoints';
import { Sprite } from '@/components/Pixel';
import { Button, Chips, Loading, Message, Panel, Row, Screen, Spacer, Src, T, useWide } from '@/components/ui';
import { ChannelMonitor, ChannelTrend, TossMonitor, TossTrend } from '@/features/cards';
import { useLoad } from '@/hooks/useLoad';
import { dayLabel, hours, num, since, won } from '@/lib/format';
import { PERIODS, type Days } from '@/lib/period';
import { space, useTheme } from '@/theme';
import type { ChannelSummary, Dashboard, TossSummary } from '@/types';


type Item = { kind: 'channel'; c: ChannelSummary; w: number } | { kind: 'toss'; s: TossSummary; w: number };

/** 넓은 화면은 한 줄에 4칸(YouTube 2칸 · 나머지 1칸)씩 채운다. 같은 줄의 모니터와 차트가 같은 폭을 쓴다 */
const rowsOf = (items: Item[], wide: boolean): Item[][] => {
  if (!wide) return items.map((i) => [i]);
  const rows: Item[][] = [];
  let cur: Item[] = [];
  let used = 0;
  for (const it of items) {
    if (used + it.w > 4 && cur.length) {
      rows.push(cur);
      cur = [];
      used = 0;
    }
    cur.push(it);
    used += it.w;
  }
  if (cur.length) rows.push(cur);
  return rows;
};

const lastSynced = (d: Dashboard): string | null =>
  d.channels.map((c) => c.connection.last_synced_at).filter((x): x is string => !!x).sort().at(-1) ?? null;

const Empty = () => {
  const t = useTheme();
  return (
    <Panel>
      <View style={{ alignItems: 'center', gap: space(3), paddingVertical: space(6) }}>
        <Sprite name="noise" color={t.lo} cell={6} />
        <T variant="title">아직 연결한 채널이 없어요</T>
        <T variant="caption" style={{ textAlign: 'center' }}>
          YouTube 채널이나 Instagram 계정을 연결하거나, 앱인토스 미니앱을 등록하면 수익 창출 현황이 여기에 모여요.
        </T>
        <View style={{ alignSelf: 'center' }}>
          <Button title="연결하러 가기" onPress={() => router.navigate('/connect')} />
        </View>
      </View>
    </Panel>
  );
};

const Recent = ({ d, wide }: { d: Dashboard; wide: boolean }) => {
  const t = useTheme();
  const rows = d.channels
    .flatMap((c) => c.contents.map((x) => ({ c, x })))
    .filter((r) => r.x.published_at)
    .sort((a, b) => (b.x.published_at ?? '').localeCompare(a.x.published_at ?? ''))
    .slice(0, 8);
  if (!rows.length) return null;
  const cell = { paddingVertical: 6, borderBottomWidth: 2, borderStyle: 'dotted' as const, borderColor: t.grid };
  return (
    <Panel>
      <T variant="bold">최근 올린 것</T>
      <View style={{ marginTop: space(2) }}>
        <View style={[cell, { flexDirection: 'row', gap: space(2), borderStyle: 'solid' }]}>
          <T variant="small" style={{ width: 64 }}>날짜</T>
          <T variant="small" style={{ flex: 1 }}>콘텐츠</T>
          <T variant="small" style={{ width: 72, textAlign: 'right' }}>조회</T>
          {wide ? <T variant="small" style={{ width: 96, textAlign: 'right' }}>시청 시간 · 수익</T> : null}
        </View>
        {rows.map(({ c, x }) => {
          const yt = c.connection.provider === 'youtube';
          const extra = yt ? (c.connection.monetized && x.metrics.revenue != null ? won(x.metrics.revenue) : hours(x.metrics.watch_minutes)) : `도달 ${num(x.metrics.reach)}`;
          return (
            <Pressable
              key={`${c.connection.id}-${x.content_id}`}
              accessibilityRole="link"
              accessibilityLabel={`${x.title || '제목 없음'} 열기`}
              onPress={() => x.url && void Linking.openURL(x.url)}
              style={[cell, { flexDirection: 'row', gap: space(2), alignItems: 'center' }]}
            >
              <T variant="caption" style={{ width: 64 }}>{dayLabel((x.published_at ?? '').slice(0, 10))}</T>
              <View style={{ flex: 1, flexDirection: 'row', alignItems: 'center', gap: space(2), minWidth: 0 }}>
                <Src source={c.connection.provider} name="" />
                <T variant="caption" color={t.ink} numberOfLines={1} style={{ flexShrink: 1 }}>{x.title || '제목 없음'}</T>
              </View>
              <T variant="caption" color={t.ink} style={{ width: 72, textAlign: 'right' }}>{num(x.metrics.views)}</T>
              {wide ? <T variant="caption" color={t.ink} style={{ width: 96, textAlign: 'right' }}>{extra}</T> : null}
            </Pressable>
          );
        })}
      </View>
    </Panel>
  );
};

const Home = () => {
  const wide = useWide();
  const [days, setDays] = useState<Days>('28');
  const [note, setNote] = useState<{ text: string; tone: 'ok' | 'error' } | null>(null);
  const [busy, setBusy] = useState<boolean>(false);
  const { data, loading, error, reload } = useLoad(() => api.fetchDashboard(Number(days)), [days]);

  const refresh = async (): Promise<void> => {
    if (!data) return;
    setBusy(true);
    setNote(null);
    const results = await Promise.allSettled(data.channels.map((c) => api.syncNow(c.connection.id)));
    const failed = results.filter((r): r is PromiseRejectedResult => r.status === 'rejected');
    await reload();
    setBusy(false);
    if (!data.channels.length) setNote({ text: '새로 받을 채널이 없어요. 앱인토스 이벤트는 들어오는 대로 보여요.', tone: 'ok' });
    else if (failed.length) setNote({ text: String(failed[0]?.reason instanceof Error ? failed[0].reason.message : '새로고침하지 못한 채널이 있어요.'), tone: 'error' });
    else setNote({ text: '방금 받아 왔어요.', tone: 'ok' });
  };

  const items: Item[] = data
    ? [
        ...data.channels.map((c): Item => ({ kind: 'channel', c, w: c.connection.provider === 'youtube' ? 2 : 1 })),
        ...data.toss_apps.map((s): Item => ({ kind: 'toss', s, w: 1 })),
      ]
    : [];
  const synced = data ? lastSynced(data) : null;

  return (
    <Screen>
      <Row>
        <T variant="title" role="header">수익 창출 현황</T>
        {synced ? <T variant="small">{since(synced)}에 받아 왔어요</T> : null}
        <Spacer />
        <Chips label="기간" options={PERIODS} value={days} onChange={setDays} />
        <Button title={busy ? '받아 오는 중…' : '지금 새로고침'} kind="ghost" onPress={() => void refresh()} disabled={busy || !data} />
      </Row>
      {note ? <Message text={note.text} tone={note.tone} /> : null}
      <Message text={error} />
      {loading && !data ? <Loading /> : null}
      {data && !items.length ? <Empty /> : null}
      {rowsOf(items, wide).map((row) => (
        <View key={row.map((i) => (i.kind === 'channel' ? i.c.connection.id : i.s.app.id)).join()} style={{ gap: space(3.5) }}>
          <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(3.5), alignItems: 'stretch' }}>
            {row.map((i) => (
              <View key={i.kind === 'channel' ? i.c.connection.id : i.s.app.id} style={{ flex: wide ? i.w : undefined, minWidth: 0 }}>
                {i.kind === 'channel' ? <ChannelMonitor c={i.c} /> : <TossMonitor s={i.s} />}
              </View>
            ))}
            {wide ? Array.from({ length: Math.max(0, 4 - row.reduce((a, i) => a + i.w, 0)) }, (_, k) => <View key={`pad${k}`} style={{ flex: 1 }} />) : null}
          </View>
          <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(3.5) }}>
            {row.map((i) => (
              <View key={i.kind === 'channel' ? i.c.connection.id : i.s.app.id} style={{ flex: wide ? i.w : undefined, minWidth: 0 }}>
                {i.kind === 'channel' ? <ChannelTrend c={i.c} /> : <TossTrend s={i.s} />}
              </View>
            ))}
            {wide ? Array.from({ length: Math.max(0, 4 - row.reduce((a, i) => a + i.w, 0)) }, (_, k) => <View key={`pad${k}`} style={{ flex: 1 }} />) : null}
          </View>
        </View>
      ))}
      {data ? <Recent d={data} wide={wide} /> : null}
    </Screen>
  );
};

export default Home;
