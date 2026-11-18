import React from 'react';
import { View } from 'react-native';

import * as api from '@/api/endpoints';
import { Scene } from '@/components/Pixel';
import { Loading, Message, Panel, Screen, T } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import { useLoad } from '@/hooks/useLoad';
import { DiaryEditor } from '@/features/DiaryEditor';
import { EventRow } from '@/features/EventRow';
import { longDate, today, yearAgo } from '@/lib/date';
import { space } from '@/theme';

// 오늘: 캠프 풍경 + 오늘의 일과(팻말) + 모닥불 일지 + 지난 캠프
const Today = () => {
  const { user } = useAuth();
  const day = today();
  const events = useLoad(() => api.listEvents(day, day), [day]);
  const invites = useLoad(() => api.listInvitations(), []);
  const past = useLoad(() => api.getEntry(yearAgo(day)).catch(() => null), [day]);
  const friends = useLoad(() => api.listFriends(), []);

  const reload = (): void => {
    void events.reload();
    void invites.reload();
  };

  const header = (
    <Scene height={140}>
      <View style={{ position: 'absolute', left: space(4), top: space(3) }}>
        <T variant="label" color="#ffe27a">TODAY</T>
        <T variant="head" color="#ffffff" style={{ textShadowColor: 'rgba(0,0,0,.6)', textShadowOffset: { width: 2, height: 2 }, textShadowRadius: 0 }}>
          {longDate(day)}
        </T>
        <T variant="caption" color="#ffffff">{user ? `${user.display_name}님의 캠프` : ''}</T>
      </View>
    </Scene>
  );

  return (
    <Screen header={header}>
      {(invites.data ?? []).length > 0 ? (
        <View style={{ gap: space(2) }}>
          <T variant="bold">도착한 초대 {(invites.data ?? []).length}통</T>
          {(invites.data ?? []).map((e) => (
            <EventRow key={e.id} event={e} myId={user?.id ?? ''} onChanged={reload} />
          ))}
        </View>
      ) : null}

      <View style={{ gap: space(2) }}>
        <T variant="head">오늘의 일과</T>
        {events.loading && !events.data ? <Loading /> : null}
        <Message text={events.error} />
        {events.data && events.data.length === 0 ? (
          <Panel>
            <T variant="caption">오늘 일정이 없어요. 캘린더 탭에서 일정을 붙여 보세요.</T>
          </Panel>
        ) : null}
        {(events.data ?? []).map((e) => (
          <EventRow key={e.id} event={e} myId={user?.id ?? ''} friends={friends.data} onChanged={reload} />
        ))}
      </View>

      <DiaryEditor date={day} />

      {past.data ? (
        <Panel>
          <T variant="bold">지난 캠프 · 1년 전 오늘</T>
          <T variant="caption">{past.data.title || past.data.body.slice(0, 80)}</T>
        </Panel>
      ) : null}
    </Screen>
  );
};

export default Today;
