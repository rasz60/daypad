import React, { useState } from 'react';
import { View } from 'react-native';

import * as api from '@/api/endpoints';
import { Camper, Scene } from '@/components/Pixel';
import { Button, Field, Loading, Message, Panel, Row, Screen, T, Tag } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import { useLoad } from '@/hooks/useLoad';
import { EventRow } from '@/features/EventRow';
import { personColor, space, useTheme } from '@/theme';
import type { Friend } from '@/types';

// 공유: 캠프 멤버(친구) 신청 · 수락 · 내 일정 공개, 받은 초대 응답
const Share = () => {
  const t = useTheme();
  const { user } = useAuth();
  const friends = useLoad(() => api.listFriends(), []);
  const invites = useLoad(() => api.listInvitations(), []);
  const [email, setEmail] = useState<string>('');
  const [msg, setMsg] = useState<{ text: string; tone: 'error' | 'ok' }>({ text: '', tone: 'ok' });

  const run = async (fn: () => Promise<void>, done = ''): Promise<void> => {
    setMsg({ text: '', tone: 'ok' });
    try {
      await fn();
      if (done) setMsg({ text: done, tone: 'ok' });
      await friends.reload();
    } catch (err) {
      setMsg({ text: err instanceof Error ? err.message : '처리하지 못했어요.', tone: 'error' });
    }
  };

  const list = friends.data ?? [];
  const group = (state: Friend['state']): Friend[] => list.filter((f) => f.state === state);

  const header = (
    <Scene height={110}>
      <View style={{ position: 'absolute', left: space(4), top: space(3) }}>
        <T variant="label" color="#ffe27a">CAMPERS</T>
        <T variant="head" color="#ffffff" style={{ textShadowColor: 'rgba(0,0,0,.6)', textShadowOffset: { width: 2, height: 2 }, textShadowRadius: 0 }}>
          함께 캠프하는 사람들
        </T>
      </View>
    </Scene>
  );

  const person = (f: Friend, actions: React.ReactNode, note?: string): React.ReactNode => (
    <Panel key={f.id}>
      <View style={{ gap: space(2) }}>
        <Row>
          <Camper color={personColor(t, f.user.id, user?.id ?? '')} cell={4} />
          <View style={{ flex: 1 }}>
            <T variant="bold">{f.user.display_name}</T>
            {note ? <T variant="caption">{note}</T> : null}
          </View>
        </Row>
        <Row>{actions}</Row>
      </View>
    </Panel>
  );

  return (
    <Screen header={header}>
      {(invites.data ?? []).length > 0 ? (
        <View style={{ gap: space(2) }}>
          <T variant="head">도착한 초대</T>
          {(invites.data ?? []).map((e) => (
            <EventRow key={e.id} event={e} myId={user?.id ?? ''} onChanged={() => void invites.reload()} />
          ))}
        </View>
      ) : null}

      <Panel>
        <View style={{ gap: space(3) }}>
          <T variant="bold">친구 신청</T>
          <T variant="caption">ae:p 에 가입한 친구의 이메일로 신청해요. 상대가 수락하면 친구가 돼요.</T>
          <Field label="친구 이메일" value={email} onChangeText={setEmail} keyboardType="email-address" autoCapitalize="none" />
          <Message text={msg.text} tone={msg.tone} />
          <Button
            title="신청 보내기"
            disabled={!email.includes('@')}
            onPress={() => void run(async () => { await api.requestFriend(email); setEmail(''); }, '신청을 보냈어요.')}
          />
        </View>
      </Panel>

      {friends.loading && !friends.data ? <Loading /> : null}
      <Message text={friends.error} />

      {group('incoming').length > 0 ? (
        <View style={{ gap: space(2) }}>
          <T variant="head">받은 신청</T>
          {group('incoming').map((f) =>
            person(f, <>
              <Button small title="수락" onPress={() => void run(() => api.acceptFriend(f.id), '친구가 되었어요.')} />
              <Button small kind="plain" title="거절" onPress={() => void run(() => api.removeFriend(f.id))} />
            </>),
          )}
        </View>
      ) : null}

      <View style={{ gap: space(2) }}>
        <T variant="head">캠프 멤버</T>
        {group('accepted').length === 0 ? (
          <Panel>
            <T variant="caption">아직 친구가 없어요. 위에서 이메일로 신청해 보세요.</T>
          </Panel>
        ) : null}
        {group('accepted').map((f) =>
          person(
            f,
            <>
              <Button
                small
                selected={f.share_mine}
                kind="plain"
                title={f.share_mine ? '내 캘린더 공개 중' : '내 캘린더 공개하기'}
                onPress={() => void run(() => api.shareCalendar(f.id, !f.share_mine))}
              />
              <Button small kind="danger" title="친구 끊기" onPress={() => void run(() => api.removeFriend(f.id))} />
            </>,
            f.share_theirs ? `${f.user.display_name}님이 내게 캘린더를 공개해요` : undefined,
          ),
        )}
      </View>

      {group('outgoing').length > 0 ? (
        <View style={{ gap: space(2) }}>
          <T variant="head">보낸 신청</T>
          {group('outgoing').map((f) =>
            person(f, <Button small kind="plain" title="신청 취소" onPress={() => void run(() => api.removeFriend(f.id))} />, '수락을 기다리는 중'),
          )}
        </View>
      ) : null}
    </Screen>
  );
};

export default Share;
