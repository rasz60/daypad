import type { DayEvent, Entry, EventInput, Friend, User } from '@/types';

import { request } from './client';

export const fetchMe = (): Promise<User> => request<User>('/api/v1/me');
export const renameMe = (displayName: string): Promise<User> =>
  request<User>('/api/v1/me', { method: 'PATCH', body: { display_name: displayName } });

// ── 일기 ──
export const listEntries = (from: string, to: string): Promise<Entry[]> =>
  request<Entry[]>('/api/v1/entries', { query: { from, to } });
export const getEntry = (date: string): Promise<Entry> => request<Entry>(`/api/v1/entries/${date}`);
export const saveEntry = (date: string, input: { title: string; body: string; mood: number }): Promise<Entry> =>
  request<Entry>(`/api/v1/entries/${date}`, { method: 'PUT', body: input });
export const deleteEntry = (date: string): Promise<void> => request<void>(`/api/v1/entries/${date}`, { method: 'DELETE' });

// ── 일정 ──
export const listEvents = (from: string, to: string): Promise<DayEvent[]> =>
  request<DayEvent[]>('/api/v1/events', { query: { from, to } });
export const createEvent = (input: EventInput): Promise<DayEvent> =>
  request<DayEvent>('/api/v1/events', { method: 'POST', body: input });
export const deleteEvent = (id: string): Promise<void> => request<void>(`/api/v1/events/${id}`, { method: 'DELETE' });
export const setEventDone = (id: string, done: boolean): Promise<void> =>
  request<void>(`/api/v1/events/${id}/done`, { method: 'PUT', body: { done } });
export const inviteFriend = (eventId: string, friendUserId: string): Promise<void> =>
  request<void>(`/api/v1/events/${eventId}/invites/${friendUserId}`, { method: 'PUT' });
export const uninviteFriend = (eventId: string, friendUserId: string): Promise<void> =>
  request<void>(`/api/v1/events/${eventId}/invites/${friendUserId}`, { method: 'DELETE' });
export const respondEvent = (eventId: string, status: 'going' | 'declined'): Promise<void> =>
  request<void>(`/api/v1/events/${eventId}/rsvp`, { method: 'PUT', body: { status } });
export const listInvitations = (): Promise<DayEvent[]> => request<DayEvent[]>('/api/v1/invitations');

// ── 친구 ──
export const listFriends = (): Promise<Friend[]> => request<Friend[]>('/api/v1/friends');
export const requestFriend = (email: string): Promise<void> =>
  request<void>('/api/v1/friends', { method: 'POST', body: { email } });
export const acceptFriend = (id: string): Promise<void> => request<void>(`/api/v1/friends/${id}/accept`, { method: 'POST' });
export const removeFriend = (id: string): Promise<void> => request<void>(`/api/v1/friends/${id}`, { method: 'DELETE' });
export const shareCalendar = (id: string, share: boolean): Promise<void> =>
  request<void>(`/api/v1/friends/${id}/share`, { method: 'PUT', body: { share } });
