import type { IconName } from '../components/icons/Icon';

export type SearchKind = 'movie' | 'series' | 'person' | 'coll';

export interface SearchItem {
  id: string;
  kind: SearchKind;
  title: string;
  meta: string;
  match?: number; // 0-100 or undefined for person/coll
  color: string; // thumb gradient seed
}

export interface Mood {
  label: string;
  icon: IconName;
}

export const SEARCH_ITEMS: SearchItem[] = [
  { id: 'radio',   kind: 'movie',  title: 'Радиомолчание',             meta: 'драма · 2024 · 1 ч 48',    match: 94, color: '#2a1d14' },
  { id: 'wind',    kind: 'movie',  title: 'Северный ветер',            meta: 'драма · 2021 · 1 ч 52',    match: 88, color: '#3a2a1e' },
  { id: 'moon',    kind: 'series', title: 'Лунная станция',            meta: 'аниме · 12 эп.',           match: 91, color: '#C46B88' },
  { id: 'stone',   kind: 'movie',  title: 'Каменный сад',              meta: 'триллер · 2026 · 2 ч 04',  match: 72, color: '#4a2418' },
  { id: 'warm',    kind: 'movie',  title: 'Тёплый ветер',              meta: 'драма · 2023 · 1 ч 36',    match: 85, color: '#8A3A2A' },
  { id: 'late',    kind: 'movie',  title: 'Поздний трамвай',           meta: 'комедия · 2022 · 1 ч 28',  match: 79, color: '#D8A85A' },
  { id: 'sun',     kind: 'series', title: 'Солнечный класс',           meta: 'аниме · сезон 2',          match: 82, color: '#F0B168' },
  { id: 'letters', kind: 'movie',  title: 'Письма с моря',             meta: 'драма · 2020 · 1 ч 44',    match: 76, color: '#6E7BA3' },
  { id: 'sedykh',  kind: 'person', title: 'Анна Седых',                meta: 'режиссёр · 4 фильма',                 color: '#7E5A2D' },
  { id: 'lunin',   kind: 'person', title: 'Павел Лунин',               meta: 'актёр · 12 ролей',                    color: '#8B7550' },
  { id: 'coll1',   kind: 'coll',   title: 'Тёплые драмы на вечер',     meta: 'подборка · 18 фильмов',               color: '#A94C3A' },
  { id: 'coll2',   kind: 'coll',   title: 'Короткое кино до 90 минут', meta: 'подборка · 22 фильма',                color: '#7BA05B' },
];

export const DEFAULT_RECENT: string[] = [
  'северный ветер',
  'аниме 2025',
  'анна седых',
  'что-то тёплое на вечер',
];

export const MOODS: Mood[] = [
  { label: 'что-то тёплое',           icon: 'popcorn' },
  { label: 'спокойное на вечер',      icon: 'clock' },
  { label: 'смешное, 90 минут',       icon: 'sparkle' },
  { label: 'как Ghibli',              icon: 'star' },
  { label: 'плакать',                 icon: 'heart' },
];

export const KIND_LABEL: Record<SearchKind, string> = {
  movie: 'фильм',
  series: 'сериал',
  person: 'персона',
  coll: 'подборка',
};

export const KIND_GROUP_LABEL: Record<SearchKind, string> = {
  movie: 'Фильмы',
  series: 'Сериалы',
  person: 'Персоны',
  coll: 'Подборки',
};

export function filterItems(query: string, all: SearchItem[] = SEARCH_ITEMS): SearchItem[] {
  const q = query.trim().toLowerCase();
  if (!q) return [];
  return all.filter((m) => m.title.toLowerCase().includes(q) || m.meta.toLowerCase().includes(q));
}
