import React, { useState } from 'react';
import { Pressable, View } from 'react-native';

import * as api from '@/api/endpoints';
import { Flames, Scene } from '@/components/Pixel';
import { Loading, Message, Panel, Screen, T, Tag } from '@/components/ui';
import { useLoad } from '@/hooks/useLoad';
import { DiaryEditor } from '@/features/DiaryEditor';
import { addDays, longDate, today } from '@/lib/date';
import { space, useTheme } from '@/theme';

// 일기: 모닥불 일지 목록(불꽃 크기 = 기분) + 고른 날 쓰기 · 고치기
const Diary = () => {
  const t = useTheme();
  const [sel, setSel] = useState<string>(today());
  const list = useLoad(() => api.listEntries(addDays(today(), -365), today()), []);
  const entries = list.data ?? [];

  const header = (
    <Scene height={110}>
      <View style={{ position: 'absolute', left: space(4), top: space(3) }}>
        <T variant="label" color="#ffe27a">CAMP LOG</T>
        <T variant="head" color="#ffffff" style={{ textShadowColor: 'rgba(0,0,0,.6)', textShadowOffset: { width: 2, height: 2 }, textShadowRadius: 0 }}>
          내 일기
        </T>
        <T variant="caption" color="#ffffff">최근 1년 {entries.length}편</T>
      </View>
    </Scene>
  );

  return (
    <Screen header={header}>
      <DiaryEditor date={sel} withTitle onChanged={() => void list.reload()} />
      <Message text={list.error} />
      {list.loading && !list.data ? <Loading /> : null}
      {!list.loading && entries.length === 0 ? (
        <Panel>
          <T variant="caption">아직 쓴 일지가 없어요. 위에서 오늘 하루를 남겨 보세요.</T>
        </Panel>
      ) : null}
      {entries.map((e) => (
        <Pressable key={e.id} accessibilityRole="button" accessibilityLabel={`${longDate(e.date)} 일지 열기`} onPress={() => setSel(e.date)}>
          <Panel fill={e.date === sel ? t.hi : undefined}>
            <View style={{ flexDirection: 'row', gap: space(3), alignItems: 'center' }}>
              <View style={{ width: 56, height: 56, backgroundColor: t.sky[1], borderWidth: 4, borderColor: t.edge, alignItems: 'center', justifyContent: 'flex-end', paddingBottom: 6 }}>
                <Flames mood={e.mood} cell={3} />
              </View>
              <View style={{ flex: 1, gap: 2 }}>
                <T variant="bold" numberOfLines={1}>{e.title || longDate(e.date)}</T>
                <T variant="caption" numberOfLines={2}>{e.body}</T>
                <Tag text={e.date.slice(5).replace('-', '.')} />
              </View>
            </View>
          </Panel>
        </Pressable>
      ))}
    </Screen>
  );
};

export default Diary;
