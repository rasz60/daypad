import React, { useEffect, useState } from 'react';
import { View } from 'react-native';
import { Redirect, router } from 'expo-router';

import { goToPortalLogin, usesPortalLogin } from '@/api/supabase';
import { Campfire } from '@/components/Pixel';
import { Button, Field, Loading, Message, Panel, Screen, T } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import { space } from '@/theme';

// 웹 배포본은 ae:p 포털에서 로그인한다 (이 화면은 포털로 넘기기만 한다).
// 네이티브 앱과 개발 서버는 같은 ae:p 계정(Supabase)으로 여기서 로그인한다. 가입은 포털의 초대로만.
const Login = () => {
  const { signIn, signedIn, loading } = useAuth();
  const [email, setEmail] = useState<string>('');
  const [password, setPassword] = useState<string>('');
  const [error, setError] = useState<string>('');
  const [busy, setBusy] = useState<boolean>(false);

  // 세션을 확인하기 전에 포털로 보내면 포털 ↔ 이 화면을 무한히 왕복한다
  useEffect(() => {
    if (usesPortalLogin && !loading && !signedIn) goToPortalLogin();
  }, [loading, signedIn]);

  if (signedIn && !loading) return <Redirect href="/(tabs)" />;
  if (usesPortalLogin) return <Loading />;

  const submit = async (): Promise<void> => {
    setBusy(true);
    setError('');
    try {
      await signIn(email, password);
      router.replace('/(tabs)');
    } catch (err) {
      setError(err instanceof Error ? err.message : '로그인에 실패했어요.');
    } finally {
      setBusy(false);
    }
  };

  return (
    <Screen>
      <View style={{ alignItems: 'center', gap: space(2), paddingTop: space(8) }}>
        <Campfire cell={6} />
        <T variant="head">마이데이</T>
      </View>
      <Panel>
        <View style={{ gap: space(3) }}>
          <T variant="bold">로그인</T>
          <T variant="caption">ae:p 계정으로 로그인해요. 계정은 초대로만 만들 수 있어요.</T>
          <Field label="이메일" value={email} onChangeText={setEmail} keyboardType="email-address" autoCapitalize="none" />
          <Field label="비밀번호" value={password} onChangeText={setPassword} secureTextEntry />
          <Message text={error} />
          <Button title={busy ? '로그인하는 중…' : '로그인'} onPress={() => void submit()} disabled={busy} />
        </View>
      </Panel>
    </Screen>
  );
};

export default Login;
