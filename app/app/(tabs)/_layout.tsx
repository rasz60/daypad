import React from 'react';
import { Pressable, Text, View } from 'react-native';
import { Link, Redirect, Slot, usePathname } from 'expo-router';
import { SafeAreaView } from 'react-native-safe-area-context';

import { Sprite } from '@/components/Pixel';
import { Loading, useWide } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import type { SpriteName } from '@/pixel/sprites';
import { fonts, space, useTheme } from '@/theme';

const TABS: { path: string; title: string; icon: SpriteName }[] = [
  { path: '/', title: '한눈에', icon: 'home' },
  { path: '/channel', title: '채널', icon: 'channel' },
  { path: '/toss', title: '앱인토스', icon: 'toss' },
  { path: '/connect', title: '연결', icon: 'connect' },
];

// 위쪽 머리(로고 · 이름) + 탭. 오른쪽 위 56px 는 포털의 앱 전환 버튼 자리라 비워 둔다.
const TabsLayout = () => {
  const t = useTheme();
  const pathname = usePathname();
  const wide = useWide();
  const { signedIn, loading } = useAuth();
  if (loading) return <Loading />;
  if (!signedIn) return <Redirect href="/login" />;

  return (
    <View style={{ flex: 1, backgroundColor: t.bg }}>
      <SafeAreaView edges={['top']}>
        <View style={{ width: '100%', maxWidth: 1120 + space(8), alignSelf: 'center', paddingHorizontal: space(4), paddingTop: space(4) }}>
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(3), marginBottom: space(3.5), paddingRight: 56, minHeight: 44 }}>
            <Sprite name="logo" cell={3} />
            <Text role="heading" style={{ fontFamily: fonts.head, fontSize: 20, color: t.ink }}>스튜디오</Text>
          </View>
          <View role="navigation" aria-label="스튜디오 메뉴" style={{ flexDirection: 'row', gap: 6, marginBottom: space(4), flexWrap: 'wrap' }}>
            {TABS.map((tab) => {
              const on = tab.path === '/' ? pathname === '/' : pathname.startsWith(tab.path);
              return (
                <Link key={tab.path} href={tab.path} asChild>
                  <Pressable
                    {...({ 'aria-current': on ? 'page' : undefined } as object)}
                    style={{
                      flexDirection: 'row', alignItems: 'center', gap: space(1.5), minHeight: 40,
                      borderWidth: 4, borderColor: t.edge, backgroundColor: on ? t.panel : t.bg,
                      paddingHorizontal: space(wide ? 3 : 2), transform: [{ translateY: on ? 2 : 0 }],
                      boxShadow: on ? `inset 2px 2px 0 ${t.lo}` : `inset 2px 2px 0 ${t.hi}, inset -2px -2px 0 ${t.lo}`,
                    }}
                  >
                    {wide ? <Sprite name={tab.icon} color={t.ink} cell={2} /> : null}
                    <Text style={{ fontFamily: on ? fonts.bold : fonts.body, fontSize: 13, color: t.ink }}>{tab.title}</Text>
                  </Pressable>
                </Link>
              );
            })}
          </View>
        </View>
      </SafeAreaView>
      <View style={{ flex: 1 }}>
        <Slot />
      </View>
    </View>
  );
};

export default TabsLayout;
