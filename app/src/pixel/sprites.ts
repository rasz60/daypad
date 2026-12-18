// 도트 스프라이트 색인. 모든 도트 그림은 여기에 문자 격자로만 두고 <Sprite name="…"> 하나로 그린다.
// '.' = 비움. 글자 → 색은 palette 에서 테마 값으로 바꾼다 (# 은 호출한 쪽이 준 단색).
import type { Theme } from '@/theme';

export const SPRITES = {
  // 스튜디오 로고: 슬레이트(클래퍼보드) — 포털 apps.ts 의 로고와 같은 격자
  logo: [
    'kkkkkkkkkkkk',
    'kwkkwkkwkkwk',
    'kkkkkkkkkkkk',
    'kaaaaaaaaaak',
    'kawwwwwwwwak',
    'kawkkkkkkwak',
    'kawwwwwwwwak',
    'kawkkkkwwwak',
    'kawwwwwwwwak',
    'kaaaaaaaaaak',
    'kkkkkkkkkkkk',
  ],
  // 탭 아이콘 (단색 #)
  home: ['#########', '#.......#', '#.##.##.#', '#.##.##.#', '#.......#', '#.#####.#', '#########', '...###...'],
  channel: ['#########', '#.......#', '#...#...#', '#...##..#', '#...#...#', '#.......#', '#########', '..#...#..'],
  toss: ['..#####..', '.#.....#.', '#..###..#', '#.#...#.#', '#.#...#.#', '#..###..#', '.#.....#.', '..#####..'],
  connect: ['.##...##.', '#..#.#..#', '#..#.#..#', '.##...##.', '...###...', '.##...##.', '#..#.#..#', '.##...##.'],
  // 빈 화면 (모니터에 아무것도 안 나올 때)
  noise: ['#.#..#.#.#', '.#.#..#..#', '#..#.#.#..', '.#..#..#.#', '#.#..#..#.'],
} as const;

export type SpriteName = keyof typeof SPRITES;

/** 스프라이트별 글자 → 색. 없으면 '#' 만 쓰는 단색 스프라이트다 */
export const palette = (name: SpriteName, t: Theme): Record<string, string> | undefined => {
  if (name === 'logo') return { k: t.edge, w: t.dark ? '#e6f0f8' : '#ffffff', a: t.toss };
  return undefined;
};
