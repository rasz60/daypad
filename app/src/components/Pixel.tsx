import React, { useMemo } from 'react';
import { View } from 'react-native';
import Svg, { Rect } from 'react-native-svg';

import { type Theme, useTheme } from '@/theme';

// 도트 스프라이트: 문자 격자를 SVG 사각형으로 그린다. '.' 은 비움.
type Rows = string[];
type ColorMap = Record<string, string>;

/** 같은 줄에서 같은 색이 이어지면 사각형 하나로 합쳐 개수를 줄인다 */
const runs = (rows: Rows, map: ColorMap): { x: number; y: number; w: number; fill: string }[] => {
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

interface PixelProps {
  rows: Rows;
  map: ColorMap;
  /** 한 칸의 크기(px) */
  cell?: number;
  label?: string;
}

export const Pixel = ({ rows, map, cell = 4, label }: PixelProps) => {
  const w = Math.max(...rows.map((r) => r.length));
  const rects = useMemo(() => runs(rows, map), [rows, map]);
  return (
    <Svg
      width={w * cell}
      height={rows.length * cell}
      viewBox={`0 0 ${w} ${rows.length}`}
      accessibilityLabel={label}
      accessible={!!label}
    >
      {rects.map((r) => (
        <Rect key={`${r.x}-${r.y}`} x={r.x} y={r.y} width={r.w + 0.02} height={1.02} fill={r.fill} />
      ))}
    </Svg>
  );
};

export const TREE: Rows = ['...u...', '..uuu..', '..ttt..', '.uuuuu.', '.ttttt.', 'uuuuuuu', 'ttttttt', '...k...', '...k...'];
export const FIRE: Rows = ['...y...', '..yoy..', '.yooy..', '.yooyy.', '..ooo..', 'kkkkkkk', '.kk.kk.'];
const FLAME: Rows = ['..y..', '.yoy.', 'yooyy', 'yooo.', '.ooo.'];

export const tentRows = (n: number, c = 'r'): Rows => {
  const rows: Rows = [];
  for (let y = 0; y < n; y++) {
    const w = 2 * y + 1;
    const pad = n - 1 - y;
    let s = '';
    for (let x = 0; x < 2 * n - 1; x++) {
      const inside = x >= pad && x < pad + w;
      const door = y >= n - 3 && Math.abs(x - (n - 1)) <= Math.max(0, y - (n - 3));
      s += inside ? (door ? 'd' : c) : '.';
    }
    rows.push(s);
  }
  return rows;
};

const CAMPER: Rows = ['..hhhh..', '.hhhhhh.', 'hhhhhhhh', '.ssssss.', '.sesses.', '.ssssss.', 'cccccccc', '.cccccc.'];

const baseMap = (t: Theme): ColorMap => ({
  t: t.tree, u: t.tree2, k: t.trunk, y: '#ffd23f', o: '#ff7a1a', r: '#e24a2a', d: '#2b1a0c', e: '#2b1a0c', c: '#e8e0c8',
});

interface SpriteProps {
  cell?: number;
}

export const Tree = ({ cell = 3 }: SpriteProps) => {
  const t = useTheme();
  return <Pixel rows={TREE} map={baseMap(t)} cell={cell} />;
};
export const Campfire = ({ cell = 3 }: SpriteProps) => {
  const t = useTheme();
  return <Pixel rows={FIRE} map={baseMap(t)} cell={cell} />;
};
export const Tent = ({ cell = 3, size = 6 }: SpriteProps & { size?: number }) => {
  const t = useTheme();
  return <Pixel rows={tentRows(size)} map={baseMap(t)} cell={cell} />;
};

/** 기분 = 불꽃 개수 (1 잔불 · 2 보통 · 3 활활) */
export const Flames = ({ mood, cell = 3 }: { mood: number; cell?: number }) => {
  const t = useTheme();
  const rows = useMemo(() => {
    const n = Math.max(1, Math.min(3, mood));
    return FLAME.map((r) => Array.from({ length: n }, () => r).join('.'));
  }, [mood]);
  return <Pixel rows={rows} map={baseMap(t)} cell={cell} label={['', '잔불', '보통', '활활'][mood] ?? ''} />;
};

/** 사람마다 모자 색이 다른 캠퍼 */
export const Camper = ({ color, cell = 3 }: { color: string; cell?: number }) => {
  const t = useTheme();
  return <Pixel rows={CAMPER} map={{ ...baseMap(t), h: color, s: '#f0c49a' }} cell={cell} />;
};

// ── 풍경(화면 머리) ──
const buildScene = (W: number, H: number, big: boolean): Rows => {
  const g: string[][] = [];
  for (let y = 0; y < H; y++) {
    g.push([]);
    for (let x = 0; x < W; x++) g[y]!.push(y < H * 0.3 ? 'a' : y < H * 0.5 ? 'b' : 'c');
  }
  for (let x = 0; x < W; x++) {
    const hy = Math.round(H - 9 - 3 * Math.sin(x / 8) - 2 * Math.sin(x / 3.3));
    for (let y = Math.max(0, hy); y < H; y++) g[y]![x] = 'l';
  }
  for (let y = H - 6; y < H; y++) for (let x = 0; x < W; x++) g[y]![x] = y === H - 6 ? 'h' : 'g';
  let s = 3;
  const rnd = (): number => {
    s = (s * 1103515245 + 12345) % 2147483648;
    return s / 2147483648;
  };
  for (let i = 0; i < (W * H) / 70; i++) g[Math.floor(rnd() * H * 0.28)]![Math.floor(rnd() * W)] = 'w';
  const ox = Math.floor(W * 0.82);
  const oy = Math.floor(H * 0.2);
  for (let dy = -1; dy <= 1; dy++) for (let dx = -1; dx <= 1; dx++) if (g[oy + dy]?.[ox + dx]) g[oy + dy]![ox + dx] = 'm';
  const put = (rows: Rows, px: number, py: number): void => {
    rows.forEach((r, yy) => {
      for (let xx = 0; xx < r.length; xx++) if (r[xx] !== '.' && g[py + yy]?.[px + xx] !== undefined) g[py + yy]![px + xx] = r[xx]!;
    });
  };
  const base = H - 6;
  const step = Math.max(9, Math.floor(W / 9));
  for (let i = 0; i < W; i += step) put(TREE, i + ((i * 7) % 4), base - 8);
  put(TREE, Math.floor(W * 0.9), base - 8);
  put(tentRows(big ? 10 : 8), Math.floor(W * 0.3), base - (big ? 9 : 7));
  put(FIRE, Math.floor(W * 0.55), base - 5);
  return g.map((r) => r.join(''));
};

interface SceneProps {
  height: number;
  width?: number;
  big?: boolean;
  children?: React.ReactNode;
}

/** 위쪽 풍경. 글자는 children 으로 겹쳐 놓는다. */
export const Scene = ({ height, big = false, children }: SceneProps) => {
  const t = useTheme();
  const W = big ? 160 : 95;
  const H = big ? 50 : 32;
  const rows = useMemo(() => buildScene(W, H, big), [W, H, big]);
  const map: ColorMap = {
    ...baseMap(t),
    a: t.sky[0], b: t.sky[1], c: t.sky[2], l: t.hill, g: t.ground, h: t.ground2, w: t.star, m: t.orb,
  };
  const rects = useMemo(() => runs(rows, map), [rows, t]); // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <View style={{ height, overflow: 'hidden', borderBottomWidth: 4, borderColor: t.edge }}>
      <Svg
        width="100%"
        height="100%"
        viewBox={`0 0 ${W} ${H}`}
        preserveAspectRatio="xMidYMax slice"
        style={{ position: 'absolute', left: 0, top: 0, right: 0, bottom: 0 }}
      >
        {rects.map((r) => (
          <Rect key={`${r.x}-${r.y}`} x={r.x} y={r.y} width={r.w + 0.02} height={1.02} fill={r.fill} />
        ))}
      </Svg>
      {children}
    </View>
  );
};

// ── 탭 아이콘 (단색) ──
const ICONS = {
  today: tentRows(7, '#'),
  calendar: ['#########', '#.#.#.#.#', '#.#.#.#.#', '#..#.#..#', '#.#...#.#', '#########'],
  diary: ['#########', '#.#.....#', '#.#.###.#', '#.#.....#', '#.#.###.#', '#.#.....#', '#.#.###.#', '#########'],
  share: ['.##..##.', '########', '.##..##.', '########', '#.#..#.#', '#.#..#.#'],
  me: ['..####..', '.######.', '########', '#.####.#', '#.#..#.#', '########', '#......#', '########'],
} as const;

export type IconName = keyof typeof ICONS;

export const Icon = ({ name, color, cell = 3 }: { name: IconName; color: string; cell?: number }) => (
  <Pixel rows={[...ICONS[name]]} map={{ '#': color }} cell={cell} />
);
