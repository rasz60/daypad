// 백엔드(/api/studio) 응답 모양. backend/internal/domain/studio.go · usecase/studio.go 와 맞춘다.
export interface ApiError {
  error: string;
  message: string;
}

export type Provider = 'youtube' | 'instagram';
export type ConnStatus = 'ok' | 'reauth' | 'error';

export interface Connection {
  id: string;
  provider: Provider;
  external_id: string;
  name: string;
  thumbnail: string;
  status: ConnStatus;
  monetized: boolean;
  last_synced_at: string | null;
  last_error: string;
  created_at: string;
}

export interface TossApp {
  id: string;
  name: string;
  key_hint: string;
  created_at: string;
  rotated_at: string | null;
  last_event_at: string | null;
}

export interface Me {
  providers: Partial<Record<Provider, boolean>>;
  connections: Connection[];
  toss_apps: TossApp[];
  ingest_base: string;
}

export interface Period {
  days: number;
  from: string;
  to: string;
  prev_from: string;
  prev_to: string;
  dates: string[];
}

export interface Goal {
  snapshot_date: string;
  subscribers: number | null;
  watch_hours_12m: number | null;
  shorts_views_90d: number | null;
  followers: number | null;
}

export interface Content {
  content_id: string;
  title: string;
  url: string;
  published_at: string | null;
  metrics: Record<string, number>;
}

export type Metrics = Record<string, number>;

export interface ChannelSummary {
  connection: Connection;
  period: Period;
  totals: Metrics;
  prev_totals: Metrics;
  series: Record<string, number[]>;
  goal: Goal | null;
  contents: Content[];
}

export interface TossTotals {
  users: number;
  events: Record<string, number>;
  amount: number;
}

export interface TossSummary {
  app: TossApp;
  period: Period;
  totals: TossTotals;
  prev_totals: TossTotals;
  series: Record<string, number[]>;
  ranking: { name: string; count: number }[] | null;
}

export interface Dashboard {
  providers: Partial<Record<Provider, boolean>>;
  channels: ChannelSummary[];
  toss_apps: TossSummary[];
  generated_at: string;
}
