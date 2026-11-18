import React from 'react';
import { Redirect, Tabs } from 'expo-router';

import { Icon, type IconName } from '@/components/Pixel';
import { Loading } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';
import { fonts, useTheme } from '@/theme';

const TABS: { name: string; title: string; icon: IconName }[] = [
  { name: 'index', title: '오늘', icon: 'today' },
  { name: 'calendar', title: '캘린더', icon: 'calendar' },
  { name: 'diary', title: '일기', icon: 'diary' },
  { name: 'share', title: '공유', icon: 'share' },
  { name: 'me', title: '나', icon: 'me' },
];

const TabsLayout = () => {
  const t = useTheme();
  const { signedIn, loading } = useAuth();
  if (loading) return <Loading />;
  if (!signedIn) return <Redirect href="/login" />;

  return (
    <Tabs
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: t.onAccent,
        tabBarInactiveTintColor: '#e7f3df',
        tabBarStyle: { backgroundColor: t.ground, borderTopWidth: 4, borderTopColor: t.edge, height: 68, paddingTop: 4 },
        tabBarLabelStyle: { fontFamily: fonts.body, fontSize: 12 },
        tabBarActiveBackgroundColor: t.accent,
        tabBarItemStyle: { borderRadius: 0, marginHorizontal: 2, marginBottom: 4 },
      }}
    >
      {TABS.map((tab) => (
        <Tabs.Screen
          key={tab.name}
          name={tab.name}
          options={{ title: tab.title, tabBarIcon: ({ color }) => <Icon name={tab.icon} color={color} cell={3} /> }}
        />
      ))}
    </Tabs>
  );
};

export default TabsLayout;
