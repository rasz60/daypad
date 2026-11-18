import React, { useMemo, useState } from 'react';
import { Pressable, View } from 'react-native';

import * as api from '@/api/endpoints';
import { Campfire, Scene, Tent, Tree } from '@/components/Pixel';
import { Button, Field, Loading, Message, Panel, Row, Screen, T } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import { useLoad } from '@/hooks/useLoad';
import { EventRow } from '@/features/EventRow';
import { longDate, monthCells, monthLabel, monthRange, today } from '@/lib/date';
import { personColor, space, useTheme } from '@/theme';
import type { DayEvent } from '@/types';

const WEEK = ['일', '월', '화', '수', '목', '금', '토'];

// 캘린더: 숲길 지도. 나무 = 빈 날, 텐트 = 일정 있는 날, 모닥불 = 일지 쓴 날
const Calendar = () => {
  const t = useTheme();
  const { user } = useAuth();
  const now = new Date();
  const [y, setY] = useState<number>(now.getFullYear());
  const [m, setM] = useState<number>(now.getMonth());
  const [sel, setSel] = useState<string>(today());
  const [from, to] = monthRange(y, m);

  const events = useLoad(() => api.listEvents(from, to), [from, to]);
  const entries = useLoad(() => api.listEntries(from, to), [from, to]);
  const friends = useLoad(() => api.listFriends(), []);

  const byDay = useMemo(() => {
    const map = new Map<string, DayEvent[]>();
    (events.data ?? []).forEach((e) => map.set(e.date, [...(map.get(e.date) ?? []), e]));
    return map;
  }, [events.data]);
  const written = useMemo(() => new Set((entries.data ?? []).map((e) => e.date)), [entries.data]);
  const cells = monthCells(y, m);

  const move = (delta: number): void => {
    const d = new Date(y, m + delta, 1);
    setY(d.getFullYear());
    setM(d.getMonth());
  };

  const header = (
    <Scene height={110}>
      <View style={{ position: 'absolute', left: space(4), top: space(3) }}>
        <T variant="label" color="#ffe27a">TRAIL MAP</T>
        <T variant="head" color="#ffffff" style={{ textShadowColor: 'rgba(0,0,0,.6)', textShadowOffset: { width: 2, height: 2 }, textShadowRadius: 0 }}>
          {monthLabel(y, m)}
        </T>
      </View>
    </Scene>
  );

  const dayEvents = byDay.get(sel) ?? [];

  return (
    <Screen header={header}>
      <Row style={{ justifyContent: 'space-between' }}>
        <Button small title="◀ 이전 달" kind="plain" onPress={() => move(-1)} />
        <Button small title="오늘" kind="plain" onPress={() => { setY(now.getFullYear()); setM(now.getMonth()); setSel(today()); }} />
        <Button small title="다음 달 ▶" kind="plain" onPress={() => move(1)} />
      </Row>

      <View style={{ backgroundColor: t.ground, borderWidth: 4, borderColor: t.edge, padding: 4, gap: 3 }}>
        <View style={{ flexDirection: 'row', gap: 3 }}>
          {WEEK.map((w) => (
            <View key={w} style={{ flex: 1, alignItems: 'center' }}>
              <T variant="label" color="#ffffff">{w}</T>
            </View>
          ))}
        </View>
        {Array.from({ length: Math.ceil(cells.length / 7) }, (_, row) => (
          <View key={row} style={{ flexDirection: 'row', gap: 3 }}>
            {Array.from({ length: 7 }, (_, col) => {
              const date = cells[row * 7 + col] ?? null;
              if (!date) return <View key={col} style={{ flex: 1, height: 58 }} />;
              const evs = byDay.get(date) ?? [];
              const isSel = date === sel;
              const isToday = date === today();
              return (
                <Pressable
                  key={col}
                  accessibilityRole="button"
                  accessibilityLabel={`${longDate(date)} 일정 ${evs.length}개${written.has(date) ? ', 일지 있음' : ''}`}
                  onPress={() => setSel(date)}
                  style={{ flex: 1, height: 58, backgroundColor: t.ground2, borderWidth: isSel ? 3 : isToday ? 3 : 0, borderColor: isSel ? '#ffffff' : '#ffe27a', alignItems: 'center', justifyContent: 'center' }}
                >
                  <View style={{ position: 'absolute', left: 3, top: 1 }}>
                    <T variant="label" color="#ffffff">{Number(date.slice(8))}</T>
                  </View>
                  <View style={{ marginTop: 8 }}>
                    {written.has(date) ? <Campfire cell={2} /> : evs.length > 0 ? <Tent cell={2} size={6} /> : <Tree cell={2} />}
                  </View>
                  <View style={{ position: 'absolute', bottom: 2, flexDirection: 'row', gap: 2 }}>
                    {evs.slice(0, 4).map((e) => (
                      <View key={e.id} style={{ width: 6, height: 6, backgroundColor: personColor(t, e.owner_id, user?.id ?? ''), borderWidth: 1, borderColor: t.edge }} />
                    ))}
                  </View>
                </Pressable>
              );
            })}
          </View>
        ))}
      </View>
      <T variant="caption">모닥불 = 일지 쓴 날 · 텐트 = 일정 있는 날 · 점 색 = 사람</T>
      <Message text={events.error || entries.error} />
      {events.loading && !events.data ? <Loading /> : null}

      <View style={{ gap: space(2) }}>
        <T variant="head">{longDate(sel)}</T>
        {dayEvents.length === 0 ? (
          <Panel>
            <T variant="caption">이 날은 일정이 없어요.</T>
          </Panel>
        ) : null}
        {dayEvents.map((e) => (
          <EventRow key={e.id} event={e} myId={user?.id ?? ''} friends={friends.data} manage onChanged={() => void events.reload()} />
        ))}
      </View>

      <EventForm date={sel} onSaved={() => void events.reload()} />
    </Screen>
  );
};

const EventForm = ({ date, onSaved }: { date: string; onSaved: () => void }) => {
  const [title, setTitle] = useState<string>('');
  const [start, setStart] = useState<string>('');
  const [end, setEnd] = useState<string>('');
  const [place, setPlace] = useState<string>('');
  const [busy, setBusy] = useState<boolean>(false);
  const [error, setError] = useState<string>('');

  const save = async (): Promise<void> => {
    setBusy(true);
    setError('');
    try {
      await api.createEvent({ title, date, start, end, place, note: '' });
      setTitle('');
      setStart('');
      setEnd('');
      setPlace('');
      onSaved();
    } catch (err) {
      setError(err instanceof Error ? err.message : '저장하지 못했어요.');
    } finally {
      setBusy(false);
    }
  };

  return (
    <Panel>
      <View style={{ gap: space(3) }}>
        <T variant="bold">{longDate(date)}에 일정 붙이기</T>
        <Field label="제목" value={title} onChangeText={setTitle} maxLength={100} />
        <Row>
          <Field label="시작 (예: 19:30)" value={start} onChangeText={setStart} maxLength={5} style={{ flex: 1, minWidth: 120 }} />
          <Field label="끝 (선택)" value={end} onChangeText={setEnd} maxLength={5} style={{ flex: 1, minWidth: 120 }} />
        </Row>
        <Field label="장소 (선택)" value={place} onChangeText={setPlace} maxLength={100} />
        <Message text={error} />
        <Button title={busy ? '붙이는 중…' : '일정 붙이기'} onPress={() => void save()} disabled={busy || !title.trim()} />
      </View>
    </Panel>
  );
};

export default Calendar;
