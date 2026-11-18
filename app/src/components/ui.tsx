import React from 'react';
import {
  ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, TextInput, View,
  type StyleProp, type TextInputProps, type TextStyle, type ViewStyle,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { fonts, space, useTheme } from '@/theme';

// 나무판 패널: 바깥 4px 외곽선 + 안쪽 밝은 면(위 · 왼쪽) / 어두운 면(아래 · 오른쪽)
interface PanelProps {
  children: React.ReactNode;
  style?: StyleProp<ViewStyle>;
  fill?: string;
  pressed?: boolean;
}

export const Panel = ({ children, style, fill, pressed = false }: PanelProps) => {
  const t = useTheme();
  const hi = pressed ? t.lo : t.hi;
  const lo = pressed ? t.hi : t.lo;
  return (
    <View style={[{ borderWidth: 4, borderColor: t.edge, backgroundColor: fill ?? t.panel }, style]}>
      <View style={{ borderTopWidth: 4, borderLeftWidth: 4, borderBottomWidth: 4, borderRightWidth: 4, borderTopColor: hi, borderLeftColor: hi, borderBottomColor: lo, borderRightColor: lo, padding: space(3) }}>
        {children}
      </View>
    </View>
  );
};

type Variant = 'body' | 'bold' | 'head' | 'caption' | 'label';
interface TProps {
  children: React.ReactNode;
  variant?: Variant;
  color?: string;
  style?: StyleProp<TextStyle>;
  numberOfLines?: number;
}

export const T = ({ children, variant = 'body', color, style, numberOfLines }: TProps) => {
  const t = useTheme();
  const base: Record<Variant, TextStyle> = {
    body: { fontFamily: fonts.body, fontSize: 15, lineHeight: 22 },
    bold: { fontFamily: fonts.bold, fontSize: 15, lineHeight: 22 },
    head: { fontFamily: fonts.head, fontSize: 20, lineHeight: 28 },
    caption: { fontFamily: fonts.body, fontSize: 13, lineHeight: 18 },
    label: { fontFamily: fonts.body, fontSize: 11, lineHeight: 14 },
  };
  return (
    <Text numberOfLines={numberOfLines} style={[base[variant], { color: color ?? (variant === 'caption' ? t.muted : t.ink) }, style]}>
      {children}
    </Text>
  );
};

interface ButtonProps {
  title: string;
  onPress: () => void;
  kind?: 'primary' | 'plain' | 'danger';
  disabled?: boolean;
  selected?: boolean;
  small?: boolean;
  icon?: React.ReactNode;
  accessibilityLabel?: string;
}

export const Button = ({ title, onPress, kind = 'primary', disabled, selected, small, icon, accessibilityLabel }: ButtonProps) => {
  const t = useTheme();
  const primary = kind === 'primary' || selected;
  const bg = kind === 'danger' ? '#b3261e' : primary ? t.accent : t.hi;
  const fg = kind === 'danger' ? '#ffffff' : primary ? t.onAccent : t.ink;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel ?? title}
      accessibilityState={{ disabled: !!disabled, selected: !!selected }}
      disabled={disabled}
      onPress={onPress}
      style={({ pressed }) => [{ opacity: disabled ? 0.5 : 1, transform: [{ translateY: pressed ? 2 : 0 }], minHeight: small ? 36 : 44 }]}
    >
      {({ pressed }) => (
        <View style={{ borderWidth: 4, borderColor: t.edge, backgroundColor: bg }}>
          <View
            style={{
              flexDirection: 'row', alignItems: 'center', justifyContent: 'center', gap: space(2),
              paddingHorizontal: space(small ? 2 : 4), paddingVertical: small ? 4 : 8,
              borderTopWidth: 3, borderLeftWidth: 3, borderBottomWidth: 3, borderRightWidth: 3,
              borderTopColor: pressed ? 'rgba(0,0,0,.3)' : 'rgba(255,255,255,.35)', borderLeftColor: pressed ? 'rgba(0,0,0,.3)' : 'rgba(255,255,255,.35)',
              borderBottomColor: pressed ? 'rgba(255,255,255,.3)' : 'rgba(0,0,0,.25)', borderRightColor: pressed ? 'rgba(255,255,255,.3)' : 'rgba(0,0,0,.25)',
            }}
          >
            {icon}
            <Text style={{ fontFamily: fonts.body, fontSize: small ? 13 : 15, color: fg }}>{title}</Text>
          </View>
        </View>
      )}
    </Pressable>
  );
};

interface FieldProps extends Omit<TextInputProps, 'style'> {
  label: string;
  style?: StyleProp<ViewStyle>;
  multiline?: boolean;
}

export const Field = ({ label, style, multiline, ...rest }: FieldProps) => {
  const t = useTheme();
  return (
    <View style={[{ gap: space(1) }, style]}>
      <T variant="caption">{label}</T>
      <TextInput
        accessibilityLabel={label}
        placeholderTextColor={t.muted}
        multiline={multiline}
        {...rest}
        style={{
          fontFamily: fonts.body, fontSize: 15, color: t.ink, backgroundColor: t.hi, borderWidth: 4, borderColor: t.edge,
          paddingHorizontal: space(2), paddingVertical: space(2), minHeight: multiline ? 96 : 44, textAlignVertical: multiline ? 'top' : 'center',
        }}
      />
    </View>
  );
};

export const Message = ({ text, tone = 'error' }: { text: string; tone?: 'error' | 'ok' }) => {
  const t = useTheme();
  if (!text) return null;
  return (
    <Text accessibilityRole="alert" style={{ fontFamily: fonts.body, fontSize: 13, color: tone === 'error' ? (t.dark ? '#ff8a80' : '#b3261e') : t.green }}>
      {text}
    </Text>
  );
};

/** 작은 알약 */
export const Tag = ({ text, color }: { text: string; color?: string }) => {
  const t = useTheme();
  return (
    <View style={{ borderWidth: 2, borderColor: t.edge, backgroundColor: color ?? t.hi, paddingHorizontal: 6 }}>
      <Text style={{ fontFamily: fonts.body, fontSize: 11, color: color ? '#ffffff' : t.ink }}>{text}</Text>
    </View>
  );
};

export const Loading = () => {
  const t = useTheme();
  return (
    <View style={{ padding: space(6), alignItems: 'center' }}>
      <ActivityIndicator color={t.accent} />
    </View>
  );
};

/** 탭 화면의 바탕 + 스크롤. 맨 위에 풍경(header)을 붙일 수 있다 */
export const Screen = ({ children, header }: { children: React.ReactNode; header?: React.ReactNode }) => {
  const t = useTheme();
  return (
    <SafeAreaView edges={['top']} style={{ flex: 1, backgroundColor: t.bg }}>
      <ScrollView contentContainerStyle={{ paddingBottom: space(8) }} keyboardShouldPersistTaps="handled">
        {header}
        <View style={{ padding: space(4), gap: space(4), width: '100%', maxWidth: 640, alignSelf: 'center' }}>{children}</View>
      </ScrollView>
    </SafeAreaView>
  );
};

export const Row = ({ children, style }: { children: React.ReactNode; style?: StyleProp<ViewStyle> }) => (
  <View style={[{ flexDirection: 'row', alignItems: 'center', gap: space(2), flexWrap: 'wrap' }, style]}>{children}</View>
);

export const styles = StyleSheet.create({ fill: { flex: 1 } });
