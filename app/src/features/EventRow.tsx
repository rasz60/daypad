import React, { useState } from 'react';
import { Pressable, View } from 'react-native';

import * as api from '@/api/endpoints';
import { Camper } from '@/components/Pixel';
import { Button, Message, Panel, Row, T, Tag } from '@/components/ui';
import { shortTime } from '@/lib/date';
import { personColor, space, useTheme } from '@/theme';
import type { DayEvent, Friend } from '@/types';

interface Props {
  event: DayEvent;
  myId: string;
  friends?: Friend[];
  /** 바뀐 뒤 목록을 다시 불러온다 */
  onChanged: () => void;
  /** 초대 관리까지 보여 줄지 (캘린더의 고른 날) */
  manage?: boolean;
}

const RSVP_LABEL = { invited: '답 안 함', going: '참석', declined: '불참' } as const;

/** 팻말 한 줄: 체크 · 시간 · 제목 · 담당 캠퍼 */
export const EventRow = ({ event, myId, friends = [], onChanged, manage = false }: Props) => {
  const t = useTheme();
  const [open, setOpen] = useState<boolean>(false);
  const [error, setError] = useState<string>('');
  const color = personColor(t, event.owner_id, myId);
  const mine = event.source === 'mine';

  const run = async (fn: () => Promise<void>): Promise<void> => {
    setError('');
    try {
      await fn();
      onChanged();
    } catch (err) {
      setError(err instanceof Error ? err.message : '처리하지 못했어요.');
    }
  };

  const guests = event.guests ?? [];
  const invitable = friends.filter((f) => f.state === 'accepted');

  return (
    <Panel fill={mine && event.done ? t.lo : undefined}>
      <View style={{ gap: space(2) }}>
        <Pressable
          accessibilityRole={mine ? 'checkbox' : 'text'}
          accessibilityState={{ checked: event.done }}
          accessibilityLabel={`${event.title} ${event.done ? '완료' : '미완료'}`}
          onPress={mine ? () => void run(() => api.setEventDone(event.id, !event.done)) : undefined}
          style={{ flexDirection: 'row', alignItems: 'center', gap: space(3), minHeight: 40 }}
        >
          <View style={{ width: 22, height: 22, borderWidth: 3, borderColor: t.edge, backgroundColor: event.done ? t.green : t.hi, alignItems: 'center', justifyContent: 'center' }}>
            {event.done ? <T variant="label" color="#ffffff">✓</T> : null}
          </View>
          <View style={{ flex: 1 }}>
            <T variant="bold" style={event.done ? { textDecorationLine: 'line-through', opacity: 0.7 } : undefined}>
              {shortTime(event)} {event.title}
            </T>
            {event.place ? <T variant="caption">{event.place}</T> : null}
          </View>
          <Camper color={color} cell={3} />
        </Pressable>

        {!mine ? (
          <Row>
            <Tag text={event.source === 'shared' ? `${event.owner_name}님의 초대` : `${event.owner_name}님의 일정`} color={color} />
            {event.source === 'shared' && event.rsvp ? (
              <>
                <Tag text={RSVP_LABEL[event.rsvp]} />
                <Button small title="참석" selected={event.rsvp === 'going'} onPress={() => void run(() => api.respondEvent(event.id, 'going'))} />
                <Button small kind="plain" title="불참" selected={event.rsvp === 'declined'} onPress={() => void run(() => api.respondEvent(event.id, 'declined'))} />
              </>
            ) : null}
          </Row>
        ) : null}

        {mine && guests.length > 0 ? (
          <Row>
            {guests.map((g) => (
              <Tag key={g.user_id} text={`${g.name} ${RSVP_LABEL[g.status]}`} />
            ))}
          </Row>
        ) : null}

        {mine && manage ? (
          <Row>
            <Button small kind="plain" title={open ? '초대 닫기' : '친구 초대'} onPress={() => setOpen((v) => !v)} />
            <Button small kind="danger" title="일정 지우기" onPress={() => void run(() => api.deleteEvent(event.id))} />
          </Row>
        ) : null}

        {mine && manage && open ? (
          <View style={{ gap: space(2) }}>
            {invitable.length === 0 ? <T variant="caption">초대할 친구가 없어요. 공유 탭에서 친구를 먼저 추가해 주세요.</T> : null}
            {invitable.map((f) => {
              const invited = guests.some((g) => g.user_id === f.user.id);
              return (
                <Button
                  key={f.id}
                  small
                  kind="plain"
                  selected={invited}
                  title={`${f.user.display_name} ${invited ? '초대함 (누르면 취소)' : '초대하기'}`}
                  onPress={() => void run(() => (invited ? api.uninviteFriend(event.id, f.user.id) : api.inviteFriend(event.id, f.user.id)))}
                />
              );
            })}
          </View>
        ) : null}
        <Message text={error} />
      </View>
    </Panel>
  );
};
