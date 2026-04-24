import type { IconName } from '../../components/icons/Icon';

// ============= Profile summary =============
export interface ProfileSummary {
  name: string;
  nick: string;
  sinceYear: number;
  plan: string;
  level: number;
  mikaMood: string; // supports <b>
  helloBadge: string; // "11 ч" etc
  helloSub: string;
}

// ============= Family =============
export type FamilyMemberKind = 'adult' | 'kid' | 'teen';
export interface FamilyMember {
  id: string;
  initial: string;
  name: string;
  role: string;
  kind: FamilyMemberKind;
  avatarBg: string;
  isCurrent?: boolean;
  emoji?: string;
}

// ============= Stats =============
export interface StatsPeriod {
  id: 'week' | 'month' | 'year';
  label: string;
  hours: number;
  delta: string;
  deltaUp: boolean;
  bars: number[];
  barLabels: (string | number)[];
  films: number;
  episodes: number;
  favDay: string;
  streak: number;
}

export interface GenreShare {
  label: string;
  pct: number;
  color: string;
}

// ============= Achievements =============
export type EmblemKind =
  | 'marathon' | 'owl' | 'heart' | 'mika'
  | 'sakura' | 'pop' | 'toon' | 'director' | 'moon';

export interface Sticker {
  id: string;
  emblem: EmblemKind;
  name: string;
  cond: string;
  /** 0..100 */
  pct: number;
  earned: boolean;
  isNew?: boolean;
  hasTape?: boolean;
  progressLabel?: string; // "18 / 25"
}

// ============= Film timeline =============
export type TimelineFrame =
  | {
      kind: 'small';
      id: string;
      bg: string;
    }
  | {
      kind: 'frame';
      id: string;
      title: string;
      month: string; // "апр"
      bg: string;
    }
  | {
      kind: 'milestone';
      id: string;
      title: string;
      label: string; // "★ фильм года"
      sub: string;
      bg: string;
      tiltEnd?: boolean;
    }
  | {
      kind: 'mika';
      id: string;
      period: string; // "июнь:"
      body: string;
    };

// ============= Subscription =============
export type SubscriptionState = 'active' | 'trial' | 'expired';
export interface SubscriptionInfo {
  state: SubscriptionState;
  plan: string; // "Тёплый билет"
  statusLabel: string; // "активна" / "пробный" / "истекла"
  price: string; // "799 ₽"
  per: string; // "/ мес"
  nextLine: string; // Следующее списание · ...
  bonus: string; // HTML with <b>
  primaryAction: string;
  secondaryAction: string;
}

// ============= Devices =============
export interface Device {
  id: string;
  icon: IconName;
  name: string;
  location: string;
  lastSeen: string;
  active?: boolean;
}

// ============= Playback =============
export interface PlaybackValueRow {
  kind: 'value';
  id: string;
  label: string;
  value: string;
  hint?: string;
}
export interface PlaybackToggleRow {
  kind: 'toggle';
  id: string;
  label: string;
  subLabel?: string;
  on: boolean;
}
export type PlaybackRow = PlaybackValueRow | PlaybackToggleRow;

// ============= Parental =============
export interface ParentalSettings {
  enabled: boolean;
  pinLen: number;
  pinEntered: number; // how many dots filled
  maxAge: string;
  sessionLimit: string;
}

// ============= Notification / Privacy =============
export interface ToggleRow {
  id: string;
  title: string;
  sub?: string;
  on: boolean;
}
export interface PrivacyRow {
  id: string;
  icon: IconName;
  label: string;
  danger?: boolean;
}

// ========================================================
//                       MOCK DATA
// ========================================================

export const SUMMARY: ProfileSummary = {
  name: 'Аня.',
  nick: '@anya_watches · с 2022',
  sinceYear: 2022,
  plan: 'Тёплый семейный',
  level: 7,
  mikaMood:
    'на этой неделе ты полюбила тихие драмы. Готова к сложному сюжету на выходных или лучше что-то обнимающее?',
  helloBadge: '11 ч',
  helloSub: '2 новых стикера',
};

export const FAMILY: FamilyMember[] = [
  { id: 'anya', initial: 'А', name: 'Аня',  role: 'сейчас здесь',   kind: 'adult', avatarBg: 'linear-gradient(145deg, #D4A571, #7E5A2D)', isCurrent: true },
  { id: 'misha', initial: 'М', name: 'Миша', role: 'взрослый',       kind: 'adult', avatarBg: 'linear-gradient(145deg, #6E7BA3, #2A2E44)' },
  { id: 'lyova', initial: '', emoji: '🧸',    name: 'Лёва', role: 'ребёнок · 5',    kind: 'kid',   avatarBg: 'linear-gradient(145deg, #D8A85A, #8B6B2A)' },
  { id: 'katya', initial: 'К', name: 'Катя', role: 'подросток · 13', kind: 'teen',  avatarBg: 'linear-gradient(145deg, #C46B88, #6a3548)' },
];

export const STATS_PERIODS: Record<StatsPeriod['id'], StatsPeriod> = {
  week: {
    id: 'week', label: 'неделя',
    hours: 22.7, delta: '+2.3 ч к прошлой', deltaUp: true,
    bars: [1.2, 2.5, 3.8, 0.5, 5.2, 6.4, 3.1],
    barLabels: ['пн', 'вт', 'ср', 'чт', 'пт', 'сб', 'вс'],
    films: 4, episodes: 11, favDay: 'воскр', streak: 23,
  },
  month: {
    id: 'month', label: 'месяц',
    hours: 84.5, delta: '+11 ч к прошлому', deltaUp: true,
    bars: [12,18,24,30,22,26,31,28,19,25,34,29,18,22,27,30,33,28,24,26,32,35,29,22,28,31,27,24,30,28],
    barLabels: Array.from({ length: 30 }, (_, i) => i + 1),
    films: 18, episodes: 47, favDay: 'воскр', streak: 23,
  },
  year: {
    id: 'year', label: 'год',
    hours: 747, delta: '+82 ч к прошлому', deltaUp: true,
    bars: [42, 38, 54, 48, 62, 58, 71, 64, 52, 76, 82, 68],
    barLabels: ['янв','фев','мар','апр','май','июн','июл','авг','сен','окт','ноя','дек'],
    films: 142, episodes: 386, favDay: 'воскр', streak: 23,
  },
};

export const GENRES: GenreShare[] = [
  { label: 'драма',   pct: 42, color: 'var(--c-genre-drama)' },
  { label: 'комедия', pct: 22, color: 'var(--c-accent-400)' },
  { label: 'аниме',   pct: 16, color: 'var(--c-genre-anime)' },
  { label: 'мульт',   pct: 12, color: 'var(--c-genre-kids)' },
  { label: 'док',     pct: 8,  color: 'var(--c-genre-doc)' },
];

export const STICKERS: Sticker[] = [
  { id: 'marathon', emblem: 'marathon', name: 'Марафонец',     cond: 'посмотреть сезон за выходные', pct: 100, earned: true, isNew: true, hasTape: true },
  { id: 'owl',      emblem: 'owl',      name: 'Ночная сова',   cond: '5 сеансов после 23:00',        pct: 100, earned: true, isNew: true },
  { id: 'heart',    emblem: 'heart',    name: 'Доброе сердце', cond: '10 добавлений в «понравилось»', pct: 100, earned: true },
  { id: 'mika',     emblem: 'mika',     name: 'Друг Мики',     cond: 'послушать 20 подсказок',       pct: 100, earned: true },
  { id: 'sakura',   emblem: 'sakura',   name: 'Весна в сердце', cond: '8 аниме подряд',              pct: 100, earned: true },
  { id: 'pop',      emblem: 'pop',      name: 'Попкорн-суббота', cond: '3 семейных вечера',          pct: 100, earned: true },
  { id: 'toon',     emblem: 'toon',     name: 'Юный зритель',  cond: '10 мультфильмов',              pct: 100, earned: true },
  { id: 'director', emblem: 'director', name: 'Режиссёр',      cond: 'создать список на 25 фильмов', pct: 72, earned: false, progressLabel: '18 / 25' },
];

export const TIMELINE_2025: TimelineFrame[] = [
  { kind: 'small', id: 't1', bg: 'linear-gradient(160deg, #D4A571, #4a3020)' },
  { kind: 'small', id: 't2', bg: 'linear-gradient(160deg, #6E7BA3, #2A2E44)' },
  { kind: 'milestone', id: 'summer', title: 'Лето перед дождём', label: '★ фильм года', sub: '4 просмотра · апр',
    bg: 'radial-gradient(80% 60% at 50% 40%, #E89440, #7E3808 60%, #1f120c)' },
  { kind: 'frame', id: 'tea',    title: 'Чайная лавка', month: 'май', bg: 'linear-gradient(160deg, #A94C3A, #4a1c15)' },
  { kind: 'frame', id: 'long',   title: 'Долгий путь',  month: 'май', bg: 'linear-gradient(160deg, #8A3A2A, #2a140f)' },
  { kind: 'mika',  id: 'mika-june', period: 'июнь:', body: 'резко влюбилась в аниме' },
  { kind: 'frame', id: 'sakura', title: 'Сакура уходит', month: 'июн', bg: 'linear-gradient(160deg, #C46B88, #4a1f2e)' },
  { kind: 'frame', id: 'wind',   title: 'Голос ветра',  month: 'июл', bg: 'linear-gradient(160deg, #C46B88, #6a3548)' },
  { kind: 'small', id: 't3', bg: 'linear-gradient(160deg, #7BA05B, #2a3a1e)' },
  { kind: 'milestone', id: 'slow', title: 'Медленный поезд', label: 'сериал года', sub: 'все 8 серий · сен',
    bg: 'radial-gradient(80% 80% at 70% 20%, #F0B168, #7E3808 60%, #1f120c)', tiltEnd: true },
  { kind: 'frame', id: 'cat',   title: 'Мой сосед-кот', month: 'окт', bg: 'linear-gradient(160deg, #D8A85A, #8B6B2A)' },
  { kind: 'small', id: 't4', bg: 'linear-gradient(160deg, #E4B24A, #8B6B2A)' },
  { kind: 'mika',  id: 'mika-dec', period: 'дек:', body: 'снова потянуло на зимние драмы' },
  { kind: 'frame', id: 'north', title: 'Северный путь', month: 'дек', bg: 'linear-gradient(160deg, #2a2e44, #0e1020)' },
];

export const SUBSCRIPTION: Record<SubscriptionState, SubscriptionInfo> = {
  active: {
    state: 'active',
    plan: 'Тёплый билет',
    statusLabel: 'активна',
    price: '799 ₽',
    per: '/ мес',
    nextLine: 'Следующее списание · 14 дек, через 23 дня · visa ••71',
    bonus: '<b>Мика заметила:</b> ты смотришь чаще <b>6 ч в неделю</b>. Семейный план окупается — 4 человека уже подключены.',
    primaryAction: 'Управлять',
    secondaryAction: 'История оплат',
  },
  trial: {
    state: 'trial',
    plan: 'Тёплый билет',
    statusLabel: 'пробный',
    price: '0 ₽',
    per: '· 7 дней',
    nextLine: 'Закончится через 3 дня · потом 799 ₽/мес',
    bonus: '<b>Мика:</b> осталось три дня бесплатного уюта. Можно включить автопродление в настройках.',
    primaryAction: 'Подключить',
    secondaryAction: 'Отменить пробу',
  },
  expired: {
    state: 'expired',
    plan: 'Тёплый билет',
    statusLabel: 'истекла',
    price: '—',
    per: '',
    nextLine: 'Была активна до 22 ноя · посмотрела 747 ч',
    bonus: '<b>Возвращайся:</b> твоя «полка» сохранена, 3 недосмотренных ждут. Первый месяц — минус 50%.',
    primaryAction: 'Продлить со скидкой',
    secondaryAction: 'Напомнить позже',
  },
};

export const DEVICES: Device[] = [
  { id: 'mac',   icon: 'tv',    name: 'MacBook Air · Safari', location: 'Тбилиси · IP 5.152.•', lastSeen: 'сейчас', active: true },
  { id: 'iphone', icon: 'tv',   name: 'iPhone 15',            location: 'Тбилиси · 4G',          lastSeen: '2 ч назад' },
  { id: 'lg',    icon: 'tv',    name: 'LG OLED · гостиная',   location: 'домашний wi-fi',        lastSeen: 'вчера' },
  { id: 'ipad',  icon: 'tv',    name: 'iPad mini · Лёвы',      location: 'детский профиль',       lastSeen: '3 дня' },
];

export const PLAYBACK: PlaybackRow[] = [
  { kind: 'value',  id: 'quality',  label: 'качество',    value: 'Авто',      hint: 'до 4K' },
  { kind: 'value',  id: 'audio',    label: 'аудио',       value: 'Оригинал',  hint: 'en' },
  { kind: 'value',  id: 'subs',     label: 'субтитры',    value: 'Русские',   hint: '18pt' },
  { kind: 'value',  id: 'locale',   label: 'язык сайта',  value: 'Русский' },
  { kind: 'value',  id: 'speed',    label: 'скорость',    value: '1.0×' },
  { kind: 'value',  id: 'downloads', label: 'загрузки',  value: 'Wi-Fi только' },
  { kind: 'toggle', id: 'autonext', label: 'Автозапуск следующей', subLabel: 'через 10 сек',         on: true },
  { kind: 'toggle', id: 'skipintro',label: 'Пропуск заставок',     subLabel: 'после 1-й серии',      on: true },
  { kind: 'toggle', id: 'nightvol', label: 'Снижать звук ночью',   subLabel: 'с 23:00 до 7:00',      on: false },
];

export const PARENTAL: ParentalSettings = {
  enabled: true,
  pinLen: 4,
  pinEntered: 3,
  maxAge: '6+ · мягко',
  sessionLimit: '45 мин',
};

export const PRIVACY: PrivacyRow[] = [
  { id: 'recs',    icon: 'history',  label: 'Рекомендации на основе истории' },
  { id: 'vis',     icon: 'star',     label: 'Видимость в активности друзей' },
  { id: 'export',  icon: 'download', label: 'Экспортировать мои данные' },
  { id: 'delete',  icon: 'close',    label: 'Удалить аккаунт', danger: true },
];

export const NOTIFICATIONS: ToggleRow[] = [
  { id: 'push',      title: 'Push',             sub: 'новые серии, «продолжить»',   on: true },
  { id: 'email',     title: 'Email',            sub: 'дайджест раз в неделю',        on: true },
  { id: 'mika',      title: 'Мика-напоминалки', sub: '«вы остановились на 42:17»',   on: true },
  { id: 'promo',     title: 'Акции и промо',    sub: 'тёплые скидки',                on: false },
];

export const MIKA_NOTE = {
  sender: 'Мика',
  age: '2 мин',
  body: '<b>С днём аккаунта!</b> Ты со мной <em>3 года 2 месяца</em>. За это время — <b>747 часов</b> и <b>142 фильма</b>. Я сохранила подборку «что мы с тобой любили больше всего».',
};

export const ROOM_HELLO = {
  greetingName: 'Аня',
  kicker: '11 ч',
  sub: 'уютного смотра на этой неделе',
  stickerCount: 2,
};

export const TIMELINE_STATS = {
  frames: 142,
  rewatches: 27,
  milestones: 3,
  mikaMilestones: 2,
};
