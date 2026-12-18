import React, { useState } from 'react';
import { Pressable, View, type LayoutChangeEvent } from 'react-native';
import Svg, { Circle, Line, Path, Text as SvgText } from 'react-native-svg';

import { T } from '@/components/ui';
import { dayLabel, shortDay } from '@/lib/format';
import { fonts, space, useTheme } from '@/theme';

// 차트 규칙(dataviz): 선 2px, 막대 끝 4px 둥글게 · 바닥에 붙임 · 막대 사이 2px, 축 · 격자는 흐리게,
// 값은 마우스를 올리거나 눌렀을 때 위 줄에 글자로 보여 준다. 표로 보기는 <SeriesTable>.

interface ChartProps {
  kind: 'line' | 'bar';
  dates: string[];
  values: number[];
  color: string;
  /** 값 글자 (예: 1,234시간) */
  format: (v: number) => string;
  /** 차트가 무엇인지 (스크린리더) */
  label: string;
  height?: number;
  /** 점선 기준선 (예: 파트너 조건을 채우는 하루 속도) */
  goal?: { value: number; label: string };
  /** ▼ 표시할 날 (예: 영상을 올린 날) */
  marks?: string[];
  /** 세로축 눈금 글자 (기본: 1.2k 처럼 줄임) */
  axis?: (v: number) => string;
}

const PAD = { l: 44, r: 8, t: 8, b: 22 };

const niceMax = (v: number): number => {
  if (v <= 0) return 1;
  const p = 10 ** Math.floor(Math.log10(v));
  const n = v / p;
  return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10) * p;
};

const compact = (v: number): string => {
  if (Math.abs(v) >= 10000) return `${Math.round(v / 1000)}k`;
  if (Math.abs(v) >= 1000) return `${(v / 1000).toFixed(1)}k`;
  if (Math.abs(v) < 1 && v !== 0) return v.toFixed(2);
  return String(Math.round(v * 10) / 10);
};

export const Chart = ({ kind, dates, values, color, format, label, height = 200, goal, marks = [], axis = compact }: ChartProps) => {
  const t = useTheme();
  const [w, setW] = useState<number>(0);
  const [active, setActive] = useState<number | null>(null);
  const n = values.length;
  const max = niceMax(Math.max(...values, goal?.value ?? 0, 0) * 1.1);
  const pw = Math.max(0, w - PAD.l - PAD.r);
  const ph = height - PAD.t - PAD.b;
  const step = n > 0 ? pw / n : 0;
  const x = (i: number): number => PAD.l + step * i + step / 2;
  const y = (v: number): number => PAD.t + ph - (v / max) * ph;
  const ticks = [0, max / 2, max];
  const xTicks = n > 2 ? [0, Math.floor((n - 1) / 2), n - 1] : n === 2 ? [0, 1] : n === 1 ? [0] : [];
  const markSet = new Set(marks);

  const onLayout = (e: LayoutChangeEvent): void => setW(e.nativeEvent.layout.width);
  const shown = active ?? (n > 0 ? n - 1 : null);
  const empty = n === 0 || values.every((v) => v === 0);

  const linePath = values.map((v, i) => `${i === 0 ? 'M' : 'L'}${x(i).toFixed(1)},${y(v).toFixed(1)}`).join(' ');
  const barW = Math.max(1, step - 2);
  const barPath = (i: number, v: number): string => {
    const h = Math.max(0, y(0) - y(v));
    const left = x(i) - barW / 2;
    const r = Math.min(4, barW / 2, h);
    const top = y(0) - h;
    return `M${left},${y(0)} V${top + r} Q${left},${top} ${left + r},${top} H${left + barW - r} Q${left + barW},${top} ${left + barW},${top + r} V${y(0)} Z`;
  };

  return (
    <View>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'baseline', minHeight: 20, gap: space(2) }}>
        <T variant="caption" color={t.ink}>
          {shown != null && dates[shown] ? `${dayLabel(dates[shown])} · ${format(values[shown] ?? 0)}` : ''}
        </T>
        {goal ? (
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 4 }}>
            <View style={{ width: 14, borderTopWidth: 2, borderStyle: 'dashed', borderColor: t.muted }} />
            <T variant="small">{goal.label}</T>
          </View>
        ) : null}
      </View>
      <View onLayout={onLayout} style={{ height }} accessibilityRole="image" accessibilityLabel={label}>
        {w > 0 ? (
          <Svg width={w} height={height}>
            {ticks.map((v) => (
              <React.Fragment key={v}>
                <Line x1={PAD.l} x2={w - PAD.r} y1={y(v)} y2={y(v)} stroke={t.grid} strokeWidth={v === 0 ? 2 : 1} />
                <SvgText x={PAD.l - 6} y={y(v) + 4} fontSize={10} fontFamily={fonts.body} fill={t.muted} textAnchor="end">
                  {axis(v)}
                </SvgText>
              </React.Fragment>
            ))}
            {xTicks.map((i) => (
              <SvgText key={i} x={x(i)} y={height - 6} fontSize={10} fontFamily={fonts.body} fill={t.muted} textAnchor={i === 0 && n > 1 ? 'start' : i === n - 1 && n > 1 ? 'end' : 'middle'}>
                {shortDay(dates[i] ?? '')}
              </SvgText>
            ))}
            {goal ? <Line x1={PAD.l} x2={w - PAD.r} y1={y(goal.value)} y2={y(goal.value)} stroke={t.muted} strokeWidth={2} strokeDasharray="6 4" /> : null}
            {shown != null ? <Line x1={x(shown)} x2={x(shown)} y1={PAD.t} y2={y(0)} stroke={t.lo} strokeWidth={1} /> : null}
            {kind === 'bar'
              ? values.map((v, i) => (v > 0 ? <Path key={i} d={barPath(i, v)} fill={color} opacity={active == null || active === i ? 1 : 0.55} /> : null))
              : (
                <>
                  <Path d={linePath} stroke={color} strokeWidth={2} fill="none" strokeLinejoin="round" />
                  {shown != null ? <Circle cx={x(shown)} cy={y(values[shown] ?? 0)} r={4} fill={color} stroke={t.panel} strokeWidth={2} /> : null}
                </>
              )}
            {dates.map((d, i) => (markSet.has(d) ? (
              <SvgText key={`m${d}`} x={x(i)} y={PAD.t + 8} fontSize={10} fill={t.ink} textAnchor="middle">▼</SvgText>
            ) : null))}
          </Svg>
        ) : null}
        {/* 칸마다 보이지 않는 누름 영역: 마우스를 올리거나 누르면 그날 값을 위 줄에 보여 준다 */}
        <View style={{ position: 'absolute', left: PAD.l, top: 0, bottom: 0, width: pw, flexDirection: 'row' }}>
          {values.map((v, i) => (
            <Pressable
              key={dates[i] ?? i}
              accessibilityLabel={`${dayLabel(dates[i] ?? '')} ${format(v)}`}
              onHoverIn={() => setActive(i)}
              onHoverOut={() => setActive((a) => (a === i ? null : a))}
              onPress={() => setActive(i)}
              focusable={false}
              style={{ flex: 1, cursor: 'crosshair' } as object}
            />
          ))}
        </View>
        {empty ? (
          <View pointerEvents="none" style={{ position: 'absolute', left: PAD.l, right: PAD.r, top: 0, bottom: PAD.b, alignItems: 'center', justifyContent: 'center' }}>
            <T variant="caption">이 기간에는 값이 없어요</T>
          </View>
        ) : null}
      </View>
    </View>
  );
};

/** 차트의 표 보기 (최근 날짜가 위) */
export const SeriesTable = ({ dates, values, format, valueLabel }: { dates: string[]; values: number[]; format: (v: number) => string; valueLabel: string }) => {
  const t = useTheme();
  const rows = dates.map((d, i) => ({ d, v: values[i] ?? 0 })).reverse();
  return (
    <View style={{ marginTop: space(2) }} accessibilityRole="list">
      <View style={{ flexDirection: 'row', borderBottomWidth: 2, borderColor: t.grid, paddingVertical: 4 }}>
        <T variant="small" style={{ flex: 1 }}>날짜</T>
        <T variant="small">{valueLabel}</T>
      </View>
      {rows.map((r) => (
        <View key={r.d} style={{ flexDirection: 'row', borderBottomWidth: 2, borderStyle: 'dotted', borderColor: t.grid, paddingVertical: 4 }}>
          <T variant="caption" color={t.ink} style={{ flex: 1 }}>{dayLabel(r.d)}</T>
          <T variant="caption" color={t.ink}>{format(r.v)}</T>
        </View>
      ))}
    </View>
  );
};
