import React, { useMemo } from 'react';
import { View } from 'react-native';
import Svg, { Rect } from 'react-native-svg';

import { palette, SPRITES, type SpriteName } from '@/pixel/sprites';
import { useTheme } from '@/theme';

// 문자 격자를 SVG 사각형으로 그린다. 같은 줄에서 같은 색이 이어지면 사각형 하나로 합친다.
const runs = (rows: readonly string[], map: Record<string, string>) => {
  const out: { x: number; y: number; w: number; fill: string }[] = [];
  rows.forEach((row, y) => {
    let x = 0;
    while (x < row.length) {
      const c = row[x] ?? '.';
      let w = 1;
      while (row[x + w] === c) w += 1;
      const fill = c === '.' ? undefined : map[c];
      if (fill) out.push({ x, y, w, fill });
      x += w;
    }
  });
  return out;
};

interface SpriteProps {
  name: SpriteName;
  /** 단색 스프라이트의 색 (# 칸) */
  color?: string;
  /** 한 칸의 크기(px) */
  cell?: number;
  label?: string;
}

export const Sprite = ({ name, color, cell = 3, label }: SpriteProps) => {
  const t = useTheme();
  const rows = SPRITES[name];
  const w = Math.max(...rows.map((r) => r.length));
  const map = palette(name, t) ?? { '#': color ?? t.ink };
  const rects = useMemo(() => runs(rows, map), [rows, map['#'], t]); // eslint-disable-line react-hooks/exhaustive-deps
  // 이름(label)이 없으면 꾸밈 그림이라 보조기기에서 숨긴다
  return (
    <View aria-hidden={!label} importantForAccessibility={label ? 'auto' : 'no-hide-descendants'}>
      <Svg width={w * cell} height={rows.length * cell} viewBox={`0 0 ${w} ${rows.length}`} accessibilityLabel={label} accessible={!!label}>
        {rects.map((r) => (
          <Rect key={`${r.x}-${r.y}`} x={r.x} y={r.y} width={r.w + 0.02} height={1.02} fill={r.fill} />
        ))}
      </Svg>
    </View>
  );
};
