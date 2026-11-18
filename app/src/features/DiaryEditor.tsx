import React, { useEffect, useState } from 'react';
import { View } from 'react-native';

import * as api from '@/api/endpoints';
import { Flames } from '@/components/Pixel';
import { Button, Field, Message, Panel, Row, T } from '@/components/ui';
import { HttpError } from '@/api/client';
import { longDate } from '@/lib/date';
import { space } from '@/theme';
import type { Entry } from '@/types';

const MOODS: { mood: 1 | 2 | 3; label: string }[] = [
  { mood: 3, label: '활활' },
  { mood: 2, label: '보통' },
  { mood: 1, label: '잔불' },
];

interface Props {
  date: string;
  /** 저장 · 삭제 뒤 */
  onChanged?: () => void;
  /** 일기장 화면에서는 제목칸도 보여 준다 */
  withTitle?: boolean;
}

/** 하루치 모닥불 일지 쓰기. 있으면 불러와 고치고, 없으면 새로 쓴다 */
export const DiaryEditor = ({ date, onChanged, withTitle = false }: Props) => {
  const [loaded, setLoaded] = useState<Entry | null>(null);
  const [title, setTitle] = useState<string>('');
  const [body, setBody] = useState<string>('');
  const [mood, setMood] = useState<1 | 2 | 3>(2);
  const [busy, setBusy] = useState<boolean>(false);
  const [msg, setMsg] = useState<{ text: string; tone: 'error' | 'ok' }>({ text: '', tone: 'ok' });

  useEffect(() => {
    let alive = true;
    setMsg({ text: '', tone: 'ok' });
    api
      .getEntry(date)
      .then((e) => {
        if (!alive) return;
        setLoaded(e);
        setTitle(e.title);
        setBody(e.body);
        setMood(e.mood);
      })
      .catch((err: unknown) => {
        if (!alive) return;
        setLoaded(null);
        setTitle('');
        setBody('');
        setMood(2);
        if (!(err instanceof HttpError && err.status === 404)) setMsg({ text: err instanceof Error ? err.message : '불러오지 못했어요.', tone: 'error' });
      });
    return () => {
      alive = false;
    };
  }, [date]);

  const save = async (): Promise<void> => {
    setBusy(true);
    setMsg({ text: '', tone: 'ok' });
    try {
      const saved = await api.saveEntry(date, { title, body, mood });
      setLoaded(saved);
      setMsg({ text: '일지를 남겼어요.', tone: 'ok' });
      onChanged?.();
    } catch (err) {
      setMsg({ text: err instanceof Error ? err.message : '저장하지 못했어요.', tone: 'error' });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (): Promise<void> => {
    setBusy(true);
    try {
      await api.deleteEntry(date);
      setLoaded(null);
      setTitle('');
      setBody('');
      setMood(2);
      onChanged?.();
    } catch (err) {
      setMsg({ text: err instanceof Error ? err.message : '지우지 못했어요.', tone: 'error' });
    } finally {
      setBusy(false);
    }
  };

  return (
    <Panel>
      <View style={{ gap: space(3) }}>
        <T variant="bold">{longDate(date)} 모닥불 일지</T>
        {withTitle ? <Field label="제목" value={title} onChangeText={setTitle} maxLength={100} /> : null}
        <Field label="오늘 하루는 어땠나요?" value={body} onChangeText={setBody} multiline maxLength={5000} />
        <T variant="caption">불꽃 크기로 기분을 남겨요</T>
        <Row>
          {MOODS.map((m) => (
            <Button key={m.mood} small title={m.label} selected={mood === m.mood} onPress={() => setMood(m.mood)} icon={<Flames mood={m.mood} cell={2} />} />
          ))}
        </Row>
        <Message text={msg.text} tone={msg.tone} />
        <Row>
          <Button title={busy ? '남기는 중…' : loaded ? '일지 고치기' : '일지 남기기'} onPress={() => void save()} disabled={busy} />
          {loaded ? <Button title="지우기" kind="plain" onPress={() => void remove()} disabled={busy} /> : null}
        </Row>
      </View>
    </Panel>
  );
};
