import React, { useEffect, useState } from 'react';
import { Linking, Platform, Text, View } from 'react-native';
import { router, useLocalSearchParams } from 'expo-router';

import * as api from '@/api/endpoints';
import { Button, Callout, confirmAsk, Field, Message, Panel, Row, Screen, Src, T, useWide } from '@/components/ui';
import { connLamp, tossLamp } from '@/features/cards';
import { useAuth } from '@/hooks/useAuth';
import { since } from '@/lib/format';
import { rememberKey } from '@/lib/keys';
import { fonts, space, useTheme } from '@/theme';
import type { Connection, Provider, TossApp } from '@/types';

const PROVIDER_NAME: Record<Provider, string> = { youtube: 'YouTube', instagram: 'Instagram' };

const dateText = (iso: string): string => {
  const d = new Date(iso);
  return `${d.getMonth() + 1}월 ${d.getDate()}일`;
};

const Line = ({ children, last }: { children: React.ReactNode; last?: boolean }) => {
  const t = useTheme();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(3), paddingVertical: space(3), borderBottomWidth: last ? 0 : 2, borderStyle: 'dotted', borderColor: t.grid, flexWrap: 'wrap' }}>
      {children}
    </View>
  );
};

const connHint = (c: Connection): string => {
  const parts = [`${PROVIDER_NAME[c.provider]} · ${dateText(c.created_at)} 연결 · ${since(c.last_synced_at)} 수집`];
  if (c.status === 'reauth') parts.push(`${PROVIDER_NAME[c.provider]} 로그인이 만료됐어요. 다시 연결하면 빠진 날짜를 채워 받아요.`);
  else if (c.provider === 'youtube') parts.push(c.monetized ? '수익 지표 받는 중' : '파트너 프로그램 가입 전이라 수익 대신 조건 진행률을 보여요');
  return parts.join(' · ');
};

/** 막 발급한 수집 키: 이번 한 번만 보인다 */
const NewKey = ({ app, keyText, onClose }: { app: TossApp; keyText: string; onClose: () => void }) => {
  const t = useTheme();
  return (
    <View style={{ borderWidth: 3, borderColor: t.edge, backgroundColor: t.bg, padding: space(3), gap: space(2), marginTop: space(2) }} accessibilityRole="alert">
      <T variant="bold">{app.name} 수집 키</T>
      <Text selectable style={{ fontFamily: fonts.mono, fontSize: 13, color: t.ink }}>{keyText}</Text>
      <T variant="caption">이 키는 지금 한 번만 보여요. 미니앱 코드에 넣어 두세요. 잃어버리면 다시 발급하면 되고, 이전 키는 바로 막혀요.</T>
      <Row>
        <Button title="미니앱 코드 보기" onPress={() => router.navigate({ pathname: '/toss', params: { id: app.id } })} />
        <Button title="닫기" kind="ghost" onPress={onClose} />
      </Row>
    </View>
  );
};

const ConnectPage = () => {
  const wide = useWide();
  const { me, refreshMe } = useAuth();
  const params = useLocalSearchParams<{ ok?: string; error?: string }>();
  const [msg, setMsg] = useState<{ text: string; tone: 'ok' | 'error' } | null>(null);
  const [busy, setBusy] = useState<string>('');
  const [appName, setAppName] = useState<string>('');
  const [issued, setIssued] = useState<{ app: TossApp; key: string } | null>(null);

  // 공급자 동의 화면에서 돌아왔을 때 (?ok=youtube 또는 ?error=…)
  useEffect(() => {
    if (params.ok) {
      setMsg({ text: `${PROVIDER_NAME[params.ok as Provider] ?? params.ok} 연결을 마쳤어요. 지난 90일 지표를 받아 왔어요.`, tone: 'ok' });
      void refreshMe();
    } else if (params.error) {
      setMsg({ text: params.error === 'cancelled' ? '연결을 취소했어요.' : params.error, tone: 'error' });
    }
  }, [params.ok, params.error, refreshMe]);

  const run = async (tag: string, fn: () => Promise<void>): Promise<void> => {
    setBusy(tag);
    setMsg(null);
    try {
      await fn();
    } catch (err) {
      setMsg({ text: err instanceof Error ? err.message : '처리하지 못했어요.', tone: 'error' });
    } finally {
      setBusy('');
    }
  };

  const connect = (p: Provider) =>
    run(`connect-${p}`, async () => {
      const { url } = await api.startConnect(p);
      if (Platform.OS === 'web') window.location.assign(url);
      else await Linking.openURL(url);
    });

  const remove = (c: Connection) =>
    run(`del-${c.id}`, async () => {
      if (!(await confirmAsk(`${c.name} 연결을 해제할까요? 받아 둔 지표도 함께 지워져요.`))) return;
      await api.disconnect(c.id);
      await refreshMe();
      setMsg({ text: `${c.name} 연결을 해제했어요.`, tone: 'ok' });
    });

  const createApp = () =>
    run('create', async () => {
      const res = await api.createTossApp(appName);
      rememberKey(res.app.id, res.key);
      setIssued(res);
      setAppName('');
      await refreshMe();
    });

  const rotate = (a: TossApp) =>
    run(`rot-${a.id}`, async () => {
      if (!(await confirmAsk(`${a.name} 수집 키를 다시 발급할까요? 지금 키는 바로 막혀서 미니앱 코드도 바꿔야 해요.`))) return;
      const { key } = await api.rotateTossKey(a.id);
      rememberKey(a.id, key);
      setIssued({ app: a, key });
      await refreshMe();
    });

  const removeApp = (a: TossApp) =>
    run(`delapp-${a.id}`, async () => {
      if (!(await confirmAsk(`${a.name}을(를) 삭제할까요? 모은 이벤트도 함께 지워져요.`))) return;
      await api.deleteTossApp(a.id);
      if (issued?.app.id === a.id) setIssued(null);
      await refreshMe();
      setMsg({ text: `${a.name}을(를) 삭제했어요.`, tone: 'ok' });
    });

  const conns = me?.connections ?? [];
  const apps = me?.toss_apps ?? [];
  const enabled = (p: Provider): boolean => !!me?.providers?.[p];

  return (
    <Screen>
      {msg ? <Message text={msg.text} tone={msg.tone} /> : null}
      <View style={{ flexDirection: wide ? 'row' : 'column', gap: space(4), alignItems: 'flex-start' }}>
        <View style={{ flex: wide ? 1 : undefined, width: wide ? undefined : '100%', minWidth: 0 }}>
          <Panel>
            <T variant="bold" role="header">채널 계정</T>
            {conns.length === 0 ? <T variant="caption" style={{ marginTop: space(2) }}>아직 연결한 계정이 없어요.</T> : null}
            {conns.map((c, i) => (
              <Line key={c.id} last={i === conns.length - 1}>
                <View style={{ flex: 1, minWidth: 200, gap: 2 }}>
                  <Row style={{ gap: space(2) }}>
                    <Src source={c.provider} name={c.name} />
                    {connLamp(c)}
                  </Row>
                  <T variant="small">{connHint(c)}</T>
                </View>
                {c.status === 'reauth' ? (
                  <Button title="다시 연결" onPress={() => void connect(c.provider)} disabled={!!busy || !enabled(c.provider)} />
                ) : (
                  <Button title="연결 해제" kind="ghost" onPress={() => void remove(c)} disabled={!!busy} />
                )}
              </Line>
            ))}
            <Row style={{ marginTop: space(3) }}>
              {(['youtube', 'instagram'] as const).map((p) => (
                <Button
                  key={p}
                  title={busy === `connect-${p}` ? '이동하는 중…' : p === 'youtube' ? 'YouTube 채널 연결' : 'Instagram 계정 연결'}
                  onPress={() => void connect(p)}
                  disabled={!!busy || !enabled(p)}
                />
              ))}
            </Row>
            {(['youtube', 'instagram'] as const).filter((p) => !enabled(p)).map((p) => (
              <T key={p} variant="small" style={{ marginTop: space(1.5) }}>{PROVIDER_NAME[p]} 연결은 서버 설정을 마치면 켜져요.</T>
            ))}
            <Callout>
              YouTube 연결은 ae:p 로그인과 따로 Google 동의 화면을 한 번 거쳐요. 채널을 가진 Google 계정을 고르세요. Instagram은 비즈니스 · 크리에이터 계정만 연결돼요.
            </Callout>
          </Panel>
        </View>
        <View style={{ flex: wide ? 1 : undefined, width: wide ? undefined : '100%', minWidth: 0 }}>
          <Panel>
            <T variant="bold" role="header">앱인토스 미니앱</T>
            {apps.length === 0 ? <T variant="caption" style={{ marginTop: space(2) }}>아직 등록한 미니앱이 없어요.</T> : null}
            {apps.map((a, i) => (
              <Line key={a.id} last={i === apps.length - 1}>
                <View style={{ flex: 1, minWidth: 180, gap: 2 }}>
                  <Row style={{ gap: space(2) }}>
                    <Src source="toss" name={a.name} />
                    {tossLamp(a)}
                  </Row>
                  <T variant="small">수집 키 끝자리 {a.key_hint} · {dateText(a.created_at)} 등록{a.last_event_at ? ` · 마지막 이벤트 ${since(a.last_event_at)}` : ''}</T>
                </View>
                <Row style={{ gap: space(2) }}>
                  <Button title="키 다시 발급" kind="ghost" small onPress={() => void rotate(a)} disabled={!!busy} />
                  <Button title="삭제" kind="ghost" small onPress={() => void removeApp(a)} disabled={!!busy} />
                </Row>
              </Line>
            ))}
            {issued ? <NewKey app={issued.app} keyText={issued.key} onClose={() => setIssued(null)} /> : null}
            <View style={{ flexDirection: 'row', alignItems: 'flex-end', gap: space(2), marginTop: space(3), flexWrap: 'wrap' }}>
              <Field label="미니앱 이름" value={appName} onChangeText={setAppName} placeholder="예: 오늘 뭐 먹지…" maxLength={40} autoComplete="off" style={{ flex: 1, minWidth: 180 }} onSubmitEditing={() => void createApp()} />
              <View style={{ alignSelf: 'flex-end' }}>
                <Button title={busy === 'create' ? '등록하는 중…' : '미니앱 등록'} onPress={() => void createApp()} disabled={!!busy || !appName.trim()} />
              </View>
            </View>
            <T variant="small" style={{ marginTop: space(2) }}>
              앱인토스 콘솔 통계는 API로 받을 수 없어요. 등록하면 미니앱 코드에 넣을 수집 키를 드려요.
            </T>
          </Panel>
        </View>
      </View>
    </Screen>
  );
};

export default ConnectPage;
