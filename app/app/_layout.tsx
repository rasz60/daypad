import React, { useEffect } from 'react';
import { Platform } from 'react-native';
import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { useFonts } from 'expo-font';

import { AuthProvider } from '@/hooks/useAuth';
import { useTheme } from '@/theme';

// 웹 전용 전역 CSS: 바탕색, 키보드 포커스 고리, 모션 줄이기
const WEB_CSS = `
html, body { background: #cfe0ec; -webkit-font-smoothing: none; }
@media (prefers-color-scheme: dark) { html, body { background: #0f1f30; color-scheme: dark; } }
[role='button'], [role='tab'], [role='radio'], [role='link'] { touch-action: manipulation; cursor: pointer; }
[role='button']:focus-visible, [role='tab']:focus-visible, [role='radio']:focus-visible, [role='link']:focus-visible, input:focus-visible, textarea:focus-visible { outline: 3px solid #2b6fd6; outline-offset: 2px; }
@media (prefers-reduced-motion: reduce) { * { animation: none !important; transition: none !important; } }
`;

const useWebStyles = (): void => {
  useEffect(() => {
    if (Platform.OS !== 'web' || typeof document === 'undefined') return undefined;
    const el = document.createElement('style');
    el.textContent = WEB_CSS;
    document.head.appendChild(el);
    return () => el.remove();
  }, []);
};

const RootLayout = () => {
  const theme = useTheme();
  // 한글 도트 글꼴 Galmuri. 불러오는 동안은 시스템 글꼴로 보인다
  useFonts({
    Galmuri11: require('galmuri/dist/Galmuri11.ttf'),
    Galmuri11Bold: require('galmuri/dist/Galmuri11-Bold.ttf'),
    Galmuri14: require('galmuri/dist/Galmuri14.ttf'),
    GalmuriMono11: require('galmuri/dist/GalmuriMono11.ttf'),
  });
  useWebStyles();

  return (
    <SafeAreaProvider>
      <AuthProvider>
        <StatusBar style={theme.dark ? 'light' : 'dark'} />
        <Stack screenOptions={{ headerShown: false, contentStyle: { backgroundColor: theme.bg } }} />
      </AuthProvider>
    </SafeAreaProvider>
  );
};

export default RootLayout;
