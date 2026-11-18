export interface ApiError {
  error: string;
  message: string;
}

export interface User {
  id: string;
  email: string;
  display_name: string;
  created_at: string;
}

/** 일기 한 편. mood: 1 잔불 · 2 보통 · 3 활활 */
export interface Entry {
  id: string;
  date: string;
  title: string;
  body: string;
  mood: 1 | 2 | 3;
  updated_at: string;
}

export interface Guest {
  user_id: string;
  name: string;
  status: 'invited' | 'going' | 'declined';
}

export interface DayEvent {
  id: string;
  owner_id: string;
  owner_name: string;
  title: string;
  date: string;
  start?: string;
  end?: string;
  place?: string;
  note?: string;
  done: boolean;
  /** mine 내 일정 · shared 초대받은 일정 · friend 캘린더를 공개한 친구의 일정 */
  source: 'mine' | 'shared' | 'friend';
  rsvp?: 'invited' | 'going' | 'declined';
  guests?: Guest[];
}

export interface EventInput {
  title: string;
  date: string;
  start: string;
  end: string;
  place: string;
  note: string;
}

export interface Friend {
  id: string;
  user: User;
  state: 'accepted' | 'incoming' | 'outgoing';
  share_mine: boolean;
  share_theirs: boolean;
}
