export interface ContinueItem {
  id: string;
  title: string;
  sub: string;
  resumeTag: string;
  remaining: string;
  progress: number; // 0-1
  bgFrom: string;
  bgTo: string;
}

export interface PosterItem {
  id: string;
  title: string;
  tag: string;
  age: string;
  rating: string;
  year: number;
  genres: string[];
  duration: string;
  sub: string;
  bgFrom: string;
}

export interface EditorialItem {
  id: string;
  kicker: string;
  kickerColor: string;
  title: string;
  desc: string;
  cta: string;
  mini: string[];
  bgFrom?: string;
  bgTo?: string;
  showMika?: boolean;
}

export interface Chip {
  label: string;
  color: string;
}

export const chips: Chip[] = [
  { label: 'Для вечера', color: '#E89440' },
  { label: 'Аниме', color: '#C46B88' },
  { label: 'Короткое', color: '#7BA05B' },
  { label: 'Триллеры', color: '#8A3A2A' },
  { label: 'Семейное', color: '#D8A85A' },
  { label: 'Документалки', color: '#B8864A' },
  { label: 'Сай-фай', color: '#6E7BA3' },
];

export const continueWatching: ContinueItem[] = [
  {
    id: 'radio',
    title: 'Радиомолчание',
    sub: 'Драма · 2024',
    resumeTag: 'сейчас · 42:17',
    remaining: '1:05 ост.',
    progress: 0.38,
    bgFrom: '#2a1d14',
    bgTo: '#17100B',
  },
  {
    id: 'moon',
    title: 'Лунная станция',
    sub: 'Аниме · сезон 1',
    resumeTag: 'эп. 3 · 12:04',
    remaining: '38 мин',
    progress: 0.22,
    bgFrom: '#3c2a46',
    bgTo: '#1a1220',
  },
  {
    id: 'stone',
    title: 'Каменный сад',
    sub: 'Триллер · 2026',
    resumeTag: 'вчера · 1:12',
    remaining: '34 мин',
    progress: 0.72,
    bgFrom: '#4a2418',
    bgTo: '#1f1611',
  },
  {
    id: 'light',
    title: 'Маленький огонёк',
    sub: 'Мульт · сезон 2',
    resumeTag: 'эп. 2 · 24:18',
    remaining: '20 мин',
    progress: 0.55,
    bgFrom: '#3b3118',
    bgTo: '#1a1408',
  },
];

export const editorial: EditorialItem[] = [
  {
    id: 'warm-evening',
    kicker: 'тёплый вечер',
    kickerColor: 'var(--c-accent-400)',
    title: 'Когда за окном дождь, а внутри — мягкий свет',
    desc: 'Шесть фильмов о маленьких городах, где люди говорят тихо и гладят кошек. Мика собрал подборку из ваших любимых драм и добавил пару неожиданных.',
    cta: 'Открыть подборку',
    mini: ['#8A3A2A', '#3a2a1e', '#4a2418', '#C46B88', '#D8A85A', '#8B7550'],
    showMika: true,
  },
  {
    id: 'anime-warm',
    kicker: 'анимация',
    kickerColor: '#C46B88',
    title: 'Аниме, в которых тепло и тихо',
    desc: 'Студия Ghibli, «Солнечный класс», «Лунная станция». Подборка, где никто не кричит.',
    cta: '14 фильмов',
    mini: ['#C46B88', '#6E7BA3', '#D8A85A', '#3c2a46'],
    bgFrom: '#3c2a46',
    bgTo: '#1a1220',
  },
  {
    id: 'short',
    kicker: 'до 90 минут',
    kickerColor: '#7BA05B',
    title: 'Один вечер — один фильм',
    desc: 'Когда времени мало, а хочется целого. Всё не длиннее 90 минут.',
    cta: '22 фильма',
    mini: ['#7BA05B', '#8A3A2A', '#C2A878', '#4a2418'],
    bgFrom: '#3b3118',
    bgTo: '#1a1408',
  },
];

export const newReleases: PosterItem[] = [
  {
    id: 'stone-garden',
    title: 'Каменный сад',
    tag: 'новинка',
    age: '18+',
    rating: '7.9',
    year: 2026,
    genres: ['Триллер'],
    duration: '2 ч 04',
    sub: '2026 · триллер',
    bgFrom: '#8A3A2A',
  },
  {
    id: 'moon-station',
    title: 'Лунная станция',
    tag: 'anime',
    age: '12+',
    rating: '8.7',
    year: 2025,
    genres: ['Аниме'],
    duration: '12 эп.',
    sub: '2025 · сериал',
    bgFrom: '#C46B88',
  },
  {
    id: 'little-flame',
    title: 'Маленький огонёк',
    tag: 'семейное',
    age: '0+',
    rating: '8.1',
    year: 2024,
    genres: ['Мульт'],
    duration: '1 ч 22',
    sub: '2024 · мульт',
    bgFrom: '#D8A85A',
  },
  {
    id: 'northern-signal',
    title: 'Северный сигнал',
    tag: 'сай-фай',
    age: '16+',
    rating: '7.4',
    year: 2026,
    genres: ['Сай-фай'],
    duration: '1 ч 56',
    sub: '2026 · сай-фай',
    bgFrom: '#6E7BA3',
  },
  {
    id: 'shadows',
    title: 'Тени на воде',
    tag: 'doc',
    age: '12+',
    rating: '8.9',
    year: 2025,
    genres: ['Док.'],
    duration: '58 мин',
    sub: '2025 · док.',
    bgFrom: '#7BA05B',
  },
  {
    id: 'quiet-doors',
    title: 'Тихие двери',
    tag: 'драма',
    age: '16+',
    rating: '8.2',
    year: 2025,
    genres: ['Драма'],
    duration: '1 ч 44',
    sub: '2025 · драма',
    bgFrom: '#B8864A',
  },
];
