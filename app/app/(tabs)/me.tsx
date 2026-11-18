import React, { useState } from 'react';
import { View } from 'react-native';

import * as api from '@/api/endpoints';
import { Scene } from '@/components/Pixel';
import { Button, Field, Message, Panel, Screen, T } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import { space } from '@/theme';

const Me = () => {
  const { user, signOut, refreshUser } = useAuth();
  const [name, setName] = useState<string>(user?.display_name ?? '');
  const [msg, setMsg] = useState<{ text: string; tone: 'error' | 'ok' }>({ text: '', tone: 'ok' });

  const save = async (): Promise<void> => {
    try {
      await api.renameMe(name);
      await refreshUser();
      setMsg({ text: '이름을 바꿨어요.', tone: 'ok' });
    } catch (err) {
      setMsg({ text: err instanceof Error ? err.message : '바꾸지 못했어요.', tone: 'error' });
    }
  };

  const header = (
    <Scene height={110}>
      <View style={{ position: 'absolute', left: space(4), top: space(3) }}>
        <T variant="label" color="#ffe27a">BACKPACK</T>
        <T variant="head" color="#ffffff" style={{ textShadowColor: 'rgba(0,0,0,.6)', textShadowOffset: { width: 2, height: 2 }, textShadowRadius: 0 }}>
          나
        </T>
      </View>
    </Scene>
  );

  return (
    <Screen header={header}>
      <Panel>
        <View style={{ gap: space(3) }}>
          <T variant="bold">이름</T>
          <T variant="caption">{user?.email}</T>
          <Field label="친구에게 보이는 이름" value={name} onChangeText={setName} maxLength={30} />
          <Message text={msg.text} tone={msg.tone} />
          <Button title="이름 바꾸기" onPress={() => void save()} disabled={!name.trim() || name === user?.display_name} />
        </View>
      </Panel>
      <Panel>
        <View style={{ gap: space(2) }}>
          <T variant="bold">공개 범위</T>
          <T variant="caption">일기는 나만 볼 수 있어요. 일정은 친구에게 한 건씩 보내거나, 친구별로 내 캘린더를 공개할 수 있어요.</T>
        </View>
      </Panel>
      <Button title="로그아웃" kind="plain" onPress={() => void signOut()} />
    </Screen>
  );
};

export default Me;
