import React from 'react';
import {
  ActivityIndicator, Platform, Pressable, ScrollView, Text, TextInput, View, useWindowDimensions,
  type StyleProp, type TextInputProps, type TextStyle, type ViewStyle,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { fonts, SOURCE_NAME, sourceColor, space, useTheme, type Source } from '@/theme';

/** 넓은 화면(데스크톱) 여부. 좁으면 한 줄에 한 칸씩 쌓는다 */
export const useWide = (): boolean => useWindowDimensions().width >= 900;

const tabular: TextStyle = Platform.OS === 'web' ? ({ fontVariant: ['tabular-nums'] } as TextStyle) : { fontVariant: ['tabular-nums'] };

// 패널: 바깥 4px 외곽선 + 안쪽 밝은 면(위 · 왼쪽) / 어두운 면(아래 · 오른쪽)
interface PanelProps {
  children: React.ReactNode;
  style?: StyleProp<ViewStyle>;
  pad?: number;
}

export const Panel = ({ children, style, pad = 3.5 }: PanelProps) => {
  const t = useTheme();
  return (
    <View style={[{ borderWidth: 4, borderColor: t.edge, backgroundColor: t.panel }, style]}>
      <View style={{ flex: 1, borderWidth: 3, borderTopColor: t.hi, borderLeftColor: t.hi, borderBottomColor: t.lo, borderRightColor: t.lo, padding: space(pad) }}>
        {children}
      </View>
    </View>
  );
};

type Variant = 'body' | 'bold' | 'head' | 'title' | 'caption' | 'small' | 'hero' | 'value';
interface TProps {
  children: React.ReactNode;
  variant?: Variant;
  color?: string;
  style?: StyleProp<TextStyle>;
  numberOfLines?: number;
  selectable?: boolean;
  role?: 'header';
}

const BASE: Record<Variant, TextStyle> = {
  body: { fontFamily: fonts.body, fontSize: 13, lineHeight: 20 },
  bold: { fontFamily: fonts.bold, fontSize: 14, lineHeight: 20 },
  title: { fontFamily: fonts.head, fontSize: 16, lineHeight: 22 },
  head: { fontFamily: fonts.head, fontSize: 20, lineHeight: 26 },
  caption: { fontFamily: fonts.body, fontSize: 12, lineHeight: 18 },
  small: { fontFamily: fonts.body, fontSize: 11, lineHeight: 16 },
  hero: { fontFamily: fonts.head, fontSize: 30, lineHeight: 36, ...tabular },
  value: { fontFamily: fonts.bold, fontSize: 16, lineHeight: 22, ...tabular },
};

export const T = ({ children, variant = 'body', color, style, numberOfLines, selectable, role }: TProps) => {
  const t = useTheme();
  const muted = variant === 'caption' || variant === 'small';
  return (
    <Text
      role={role === 'header' ? 'heading' : undefined}
      numberOfLines={numberOfLines}
      selectable={selectable}
      style={[BASE[variant], { color: color ?? (muted ? t.muted : t.ink) }, style]}
    >
      {children}
    </Text>
  );
};

interface ButtonProps {
  title: string;
  onPress: () => void;
  kind?: 'solid' | 'ghost' | 'danger';
  disabled?: boolean;
  small?: boolean;
  accessibilityLabel?: string;
}

/** 도트 버튼: 2px 그림자가 있고 누르면 그림자 쪽으로 2px 내려앉는다 */
export const Button = ({ title, onPress, kind = 'solid', disabled, small, accessibilityLabel }: ButtonProps) => {
  const t = useTheme();
  const [hover, setHover] = React.useState<boolean>(false);
  const bg = kind === 'ghost' ? t.panel : kind === 'danger' ? t.bad : t.btn;
  const fg = kind === 'ghost' ? t.ink : kind === 'danger' ? '#ffffff' : t.onBtn;
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel ?? title}
      accessibilityState={{ disabled: !!disabled }}
      disabled={disabled}
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={{ opacity: disabled ? 0.5 : 1, alignSelf: 'flex-start' }}
    >
      {({ pressed }) => (
        <View
          style={{
            borderWidth: 3, borderColor: t.edge, backgroundColor: bg,
            paddingHorizontal: space(small ? 2.5 : 3), minHeight: small ? 32 : 40, justifyContent: 'center',
            // 올리면 1px 떠오르고 그림자가 길어진다, 누르면 그림자 쪽으로 내려앉는다
            transform: [{ translateX: pressed ? 2 : hover && !disabled ? -1 : 0 }, { translateY: pressed ? 2 : hover && !disabled ? -1 : 0 }],
            boxShadow: pressed ? undefined : `${hover && !disabled ? 3 : 2}px ${hover && !disabled ? 3 : 2}px 0 ${t.edge}`,
          }}
        >
          <Text style={{ fontFamily: fonts.body, fontSize: small ? 12 : 13, color: fg }}>{title}</Text>
        </View>
      )}
    </Pressable>
  );
};

/** 하나만 고르는 칩 묶음 (기간 · 지표 · 채널) */
interface ChipsProps<K extends string> {
  label: string;
  options: { key: K; label: string; disabled?: boolean }[];
  value: K;
  onChange: (k: K) => void;
}

export const Chips = <K extends string>({ label, options, value, onChange }: ChipsProps<K>) => {
  const t = useTheme();
  return (
    <View accessibilityRole="radiogroup" accessibilityLabel={label} style={{ flexDirection: 'row', flexWrap: 'wrap', borderWidth: 3, borderColor: t.edge, alignSelf: 'flex-start' }}>
      {options.map((o) => {
        const on = o.key === value;
        const hoverBg = t.dark ? t.hi : t.empty;
        return (
          <Pressable
            key={o.key}
            accessibilityRole="radio"
            accessibilityState={{ checked: on, disabled: !!o.disabled }}
            disabled={o.disabled}
            onPress={() => onChange(o.key)}
            style={({ pressed }) => ({ backgroundColor: on ? t.btn : pressed ? hoverBg : t.panel, paddingHorizontal: space(2.5), minHeight: 30, justifyContent: 'center', opacity: o.disabled ? 0.45 : 1 })}
          >
            <Text style={{ fontFamily: fonts.body, fontSize: 12, color: on ? t.onBtn : t.ink }}>{o.label}</Text>
          </Pressable>
        );
      })}
    </View>
  );
};

/** 수집 상태 램프: 색과 글자를 함께 쓴다 (색만으로 구분하지 않는다) */
export const Lamp = ({ tone, text, onBezel }: { tone: 'good' | 'warn' | 'bad' | 'idle'; text: string; onBezel?: boolean }) => {
  const t = useTheme();
  const color = tone === 'good' ? t.good : tone === 'warn' ? t.warn : tone === 'bad' ? t.bad : t.lo;
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
      <View style={{ width: 10, height: 10, backgroundColor: color, borderWidth: 2, borderColor: onBezel ? '#000' : t.edge }} />
      <Text style={{ fontFamily: fonts.body, fontSize: 11, color: onBezel ? t.bezelInk : t.ink }}>{text}</Text>
    </View>
  );
};

/** 출처 표시: 색 사각형 + 이름 */
export const Src = ({ source, name, onBezel }: { source: Source; name?: string; onBezel?: boolean }) => {
  const t = useTheme();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6, flexShrink: 1 }}>
      <View style={{ width: 12, height: 12, backgroundColor: sourceColor(t, source), borderWidth: 2, borderColor: onBezel ? '#000' : t.edge }} />
      <Text numberOfLines={1} style={{ fontFamily: fonts.bold, fontSize: 12, color: onBezel ? t.bezelInk : t.ink, flexShrink: 1 }}>
        {name ?? SOURCE_NAME[source]}
      </Text>
    </View>
  );
};

/** '추정치' · '계산값' 같은 꼬리표 */
export const Est = ({ text }: { text: string }) => {
  const t = useTheme();
  return (
    <View style={{ borderWidth: 2, borderColor: t.lo, paddingHorizontal: 4, alignSelf: 'flex-start' }}>
      <Text style={{ fontFamily: fonts.body, fontSize: 10, lineHeight: 14, color: t.muted }}>{text}</Text>
    </View>
  );
};

/** 방송 모니터: 베젤(어두운 틀) 위 이름표, 안쪽 화면, 아래 상태 줄 */
interface MonitorProps {
  source: Source;
  name: string;
  foot: React.ReactNode;
  footRight?: string;
  children: React.ReactNode;
  style?: StyleProp<ViewStyle>;
  label: string;
}

export const Monitor = ({ source, name, foot, footRight, children, style, label }: MonitorProps) => {
  const t = useTheme();
  return (
    <View
      accessibilityLabel={label}
      style={[{ backgroundColor: t.bezel, borderWidth: 4, borderColor: t.edge }, style]}
    >
      <View style={{ flex: 1, borderWidth: 3, borderTopColor: t.bezelHi, borderLeftColor: t.bezelHi, borderBottomColor: t.bezelLo, borderRightColor: t.bezelLo, padding: space(2), paddingBottom: space(1.5) }}>
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: space(2), marginBottom: space(2) }}>
          <Src source={source} onBezel />
          <Text numberOfLines={1} style={{ fontFamily: fonts.body, fontSize: 11, color: t.bezelInk, flexShrink: 1 }}>{name}</Text>
        </View>
        <View style={{ flex: 1, backgroundColor: t.panel, borderWidth: 3, borderColor: '#000', paddingVertical: space(3), paddingHorizontal: space(3.5) }}>
          {children}
        </View>
        <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', gap: space(2), marginTop: space(2) }}>
          {foot}
          {footRight ? <Text style={{ fontFamily: fonts.body, fontSize: 10, color: t.bezelMuted }}>{footRight}</Text> : null}
        </View>
      </View>
    </View>
  );
};

/** 숫자 칸 (작은 이름 위, 큰 값 아래) */
export const KV = ({ label, value }: { label: string; value: string }) => (
  <View style={{ minWidth: 0 }}>
    <T variant="small">{label}</T>
    <T variant="value">{value}</T>
  </View>
);

export const KVGrid = ({ children }: { children: React.ReactNode }) => (
  <View style={{ flexDirection: 'row', flexWrap: 'wrap', rowGap: space(2.5), marginTop: space(3) }}>
    {React.Children.map(children, (c) => (
      <View style={{ width: '50%', paddingRight: space(2) }}>{c}</View>
    ))}
  </View>
);

/** 증감 문구: 오르면 초록, 내리면 빨강 (화살표 글자를 함께 써서 색만으로 구분하지 않는다) */
export const DeltaText = ({ d, suffix = '지난 기간보다' }: { d: { text: string; dir: 'up' | 'down' | 'flat' } | null; suffix?: string }) => {
  const t = useTheme();
  if (!d) return <T variant="small">비교할 지난 기간 값이 없어요</T>;
  const color = d.dir === 'up' ? t.good : d.dir === 'down' ? t.bad : t.muted;
  return <T variant="small" color={color}>{d.dir === 'flat' ? d.text : `${d.text} ${suffix}`}</T>;
};

interface FieldProps extends Omit<TextInputProps, 'style'> {
  label: string;
  style?: StyleProp<ViewStyle>;
}

export const Field = ({ label, style, ...rest }: FieldProps) => {
  const t = useTheme();
  return (
    <View style={[{ gap: space(1) }, style]}>
      <T variant="caption">{label}</T>
      <TextInput
        accessibilityLabel={label}
        placeholderTextColor={t.muted}
        {...rest}
        style={{ fontFamily: fonts.body, fontSize: 14, color: t.ink, backgroundColor: t.hi, borderWidth: 3, borderColor: t.edge, paddingHorizontal: space(2), minHeight: 40 }}
      />
    </View>
  );
};

export const Message = ({ text, tone = 'error' }: { text: string; tone?: 'error' | 'ok' }) => {
  const t = useTheme();
  if (!text) return null;
  return (
    <View
      accessibilityRole={tone === 'error' ? 'alert' : undefined}
      accessibilityLiveRegion="polite"
      aria-live="polite"
      style={{ borderLeftWidth: 6, borderLeftColor: tone === 'error' ? t.bad : t.good, backgroundColor: t.panel, paddingVertical: space(2), paddingHorizontal: space(3) }}
    >
      <T variant="caption" color={t.ink}>{text}</T>
    </View>
  );
};

/** 노란 줄 안내 상자 */
export const Callout = ({ children }: { children: React.ReactNode }) => {
  const t = useTheme();
  return (
    <View style={{ borderLeftWidth: 6, borderLeftColor: t.warn, backgroundColor: t.bg, paddingVertical: space(2), paddingHorizontal: space(3), marginTop: space(3) }}>
      <T variant="caption" color={t.ink}>{children}</T>
    </View>
  );
};

export const Loading = ({ label = '불러오는 중' }: { label?: string }) => {
  const t = useTheme();
  return (
    <View style={{ padding: space(8), alignItems: 'center', gap: space(2) }}>
      <ActivityIndicator color={t.toss} accessibilityLabel={label} />
    </View>
  );
};

/** 탭 화면의 스크롤 바탕 */
export const Screen = ({ children }: { children: React.ReactNode }) => {
  const t = useTheme();
  return (
    <SafeAreaView edges={['bottom']} style={{ flex: 1, backgroundColor: t.bg }}>
      <ScrollView contentContainerStyle={{ paddingHorizontal: space(4), paddingBottom: space(12) }} keyboardShouldPersistTaps="handled">
        <View style={{ width: '100%', maxWidth: 1120, alignSelf: 'center', gap: space(3.5) }}>{children}</View>
      </ScrollView>
    </SafeAreaView>
  );
};

export const Row = ({ children, style }: { children: React.ReactNode; style?: StyleProp<ViewStyle> }) => (
  <View style={[{ flexDirection: 'row', alignItems: 'center', gap: space(2.5), flexWrap: 'wrap' }, style]}>{children}</View>
);

export const Spacer = () => <View style={{ flexGrow: 1 }} />;

/** 확인 창: 웹은 confirm, 네이티브는 Alert */
export const confirmAsk = async (message: string): Promise<boolean> => {
  if (Platform.OS === 'web') return window.confirm(message);
  const { Alert } = await import('react-native');
  return new Promise((resolve) => {
    Alert.alert('확인', message, [
      { text: '취소', style: 'cancel', onPress: () => resolve(false) },
      { text: '확인', style: 'destructive', onPress: () => resolve(true) },
    ]);
  });
};
