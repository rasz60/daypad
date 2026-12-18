import { request } from '@/api/client';
import type { ChannelSummary, Connection, Dashboard, Me, Provider, TossApp, TossSummary } from '@/types';

export const fetchMe = (): Promise<Me> => request<Me>('/api/v1/me');

export const fetchDashboard = (days: number): Promise<Dashboard> => request<Dashboard>('/api/v1/dashboard', { query: { days } });

/** 동의 화면 주소. 브라우저를 그 주소로 보내면 공급자 → 콜백 → /studio/connect 로 돌아온다 */
export const startConnect = (provider: Provider): Promise<{ url: string }> =>
  request<{ url: string }>(`/api/v1/connect/${provider}/start`);

export const fetchChannel = (id: string, days: number): Promise<ChannelSummary> =>
  request<ChannelSummary>(`/api/v1/connections/${id}`, { query: { days } });

export const syncNow = (id: string): Promise<Connection> => request<Connection>(`/api/v1/connections/${id}/sync`, { method: 'POST' });

export const disconnect = (id: string): Promise<void> => request<void>(`/api/v1/connections/${id}`, { method: 'DELETE' });

export const createTossApp = (name: string): Promise<{ app: TossApp; key: string }> =>
  request<{ app: TossApp; key: string }>('/api/v1/toss-apps', { method: 'POST', body: { name } });

export const fetchTossApp = (id: string, days: number): Promise<TossSummary> =>
  request<TossSummary>(`/api/v1/toss-apps/${id}`, { query: { days } });

export const renameTossApp = (id: string, name: string): Promise<void> =>
  request<void>(`/api/v1/toss-apps/${id}`, { method: 'PATCH', body: { name } });

export const rotateTossKey = (id: string): Promise<{ key: string }> =>
  request<{ key: string }>(`/api/v1/toss-apps/${id}/rotate-key`, { method: 'POST' });

export const deleteTossApp = (id: string): Promise<void> => request<void>(`/api/v1/toss-apps/${id}`, { method: 'DELETE' });
