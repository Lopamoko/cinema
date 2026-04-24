import type { IconName } from '../components/icons/Icon';

export type TitleType = 'movie' | 'series';

export interface Mood {
  key: string;
  label: string;
  icon: IconName;
  /** 0..100 — position of the dot on the track */
  value: number;
  /** text shown on the right */
  valueLabel: string;
}

export interface CastMember {
  id: string;
  role: string;
  name: string;
  quote: string;
  phFrom: string;
  phTo: string;
}

export interface CrewMember {
  role: string;
  name: string;
}

export interface Episode {
  id: string;
  season: number;
  number: number;
  date: string;
  title: string;
  desc: string;
  durationMin: number;
  bgFrom: string;
  /** 0..100 — watch progress */
  progress: number;
  /** Episode state */
  state: 'watched' | 'current' | 'upcoming';
  /** Extra note — shown in meta line for current/upcoming */
  note?: string;
}

export interface GalleryTile {
  id: string;
  tag: string;
  bgFrom: string;
  bgTo: string;
}

export interface SimilarTitle {
  id: string;
  title: string;
  matchPct: number;
  why: string;
  bgFrom: string;
}

export interface Review {
  id: string;
  initial: string;
  avatarBg?: string;
  name: string;
  stars: number;
  body: string;
  likes: number;
}

export interface TriggerWarning {
  kicker: string;
  title: string;
  body: string;
  tags: string[];
}

export interface TechRow {
  key: string;
  value: string;
  isChips?: boolean;
  chips?: string[];
}

export interface AwardRow {
  place: string;
  result: string;
  accent?: boolean;
}

export interface MikaFact {
  n: string;
  bold: string;
  rest: string;
}

export interface DetailData {
  id: string;
  type: TitleType;
  titleLines: [string, string?]; // display: first line + optional second
  amberSuffix?: string; // italic amber part at end of title
  subtitle?: string; // for series: "сезон второй · 12 эпизодов"
  posterTitle: string; // compact title for poster
  year: string;
  genres: string;
  duration: string; // "1 ч 48 мин" or "12 × 24 мин"
  director: string;
  age: string;
  hdChips: string[]; // ["4K", "HDR"]
  editorialLine: string; // "выбор редакции · выходит сегодня в 4K"
  description: string; // may contain <em>
  ctaLabel: string; // "Продолжить" or "Смотреть сейчас"
  ctaMini?: string; // "с 42:17" or "С2 · Э3"
  // Resume frame
  resume?: {
    kicker: string;
    value: string;
    progress: number;
  };
  // Mika match
  mikaMatchQuote: string; // display text with <em>
  mikaMatchWhy: string;
  matchPct: number;
  // Mood
  moods: Mood[];
  // Cast
  cast: CastMember[];
  crew: CrewMember[];
  // Series-only
  seasons?: { id: string; label: string; current?: boolean }[];
  episodes?: Episode[];
  // Facts
  facts: MikaFact[];
  factAudio?: string; // "послушать голосом · 2:14"
  // Gallery
  gallery: GalleryTile[];
  galleryTotal: number;
  // Similar
  similar: SimilarTitle[];
  // Reviews
  reviews: Review[];
  reviewsTotal: number;
  // Aside
  triggerWarning: TriggerWarning;
  tech: TechRow[];
  awards: AwardRow[];
  // Ratings
  avgRating: number;
  ratingVoters: number;
  completionPct: number;
  // Mika float
  mikaFloatNote: string;
}

// ============== MOVIE ==============
const RADIO: DetailData = {
  id: 'radio',
  type: 'movie',
  titleLines: ['Радио', 'молчание'],
  amberSuffix: '.',
  posterTitle: 'Радиомолчание',
  year: '2024',
  genres: 'драма · северное кино',
  duration: '1 ч 48 мин',
  director: 'Анна Седых',
  age: '16+',
  hdChips: ['4K · HDR'],
  editorialLine: 'выбор редакции · выходит сегодня в 4K',
  description:
    'Камерный режиссёрский дебют о <em>радиолюбителе</em> из северного городка, который случайно перехватывает сигнал с борта торгового корабля. История о расстояниях, которые слышнее, чем видны.',
  ctaLabel: 'Продолжить',
  ctaMini: 'с 42:17',
  resume: {
    kicker: 'вы остановились здесь',
    value: 'сцена на пирсе · 42:17 / 1:48:04',
    progress: 38,
  },
  mikaMatchQuote:
    'Кажется, это <em>твоё тёплое кино</em>. Ты любишь медленные драмы с одним героем — <em>Радиомолчание</em> как раз оттуда.',
  mikaMatchWhy:
    'темп — как у «Северного ветра», тема одиночества, отсутствие криков, главная героиня старше 40 — ты такое обычно досматриваешь.',
  matchPct: 92,
  moods: [
    { key: 'pace',       label: 'темп',       icon: 'clock',   value: 28, valueLabel: 'медленный' },
    { key: 'warmth',     label: 'тепло',      icon: 'sparkle', value: 82, valueLabel: 'высоко' },
    { key: 'sadness',    label: 'грусть',     icon: 'heart',   value: 64, valueLabel: 'светлая' },
    { key: 'darkness',   label: 'тьма',       icon: 'eye',     value: 18, valueLabel: 'почти нет' },
    { key: 'loudness',   label: 'громкость',  icon: 'volume',  value: 22, valueLabel: 'тихо' },
    { key: 'intimacy',   label: 'близость',   icon: 'user',    value: 90, valueLabel: 'камерно' },
  ],
  cast: [
    { id: 'lunin',   role: 'радиолюбитель',     name: 'Павел Лунин',    quote: '«Слушать — это тоже работа».',         phFrom: '#8A3A2A', phTo: '#3a2a1e' },
    { id: 'led',     role: 'дочь',              name: 'Мария Лёд',      quote: '«Она говорит тише, чем её персонаж».', phFrom: '#C46B88', phTo: '#4a2418' },
    { id: 'svirsky', role: 'капитан корабля',   name: 'Олег Свирский',  quote: '«Голос, по которому скучают».',        phFrom: '#B8864A', phTo: '#2a1d14' },
    { id: 'moor',    role: 'сосед-художник',    name: 'Катя Мур',       quote: '«Каждый фильм — её первый».',          phFrom: '#D8A85A', phTo: '#7E5A2D' },
  ],
  crew: [
    { role: 'режиссёр', name: 'Анна Седых' },
    { role: 'оператор', name: 'Дмитрий Орлов' },
    { role: 'музыка', name: 'Hana Tanaka' },
    { role: 'сценарий', name: 'Седых, Голубева' },
    { role: 'звук', name: 'Сергей Бельский' },
  ],
  facts: [
    { n: '01', bold: 'Сигнал из сцены на пирсе', rest: ' — настоящая запись с маяка в Териберке. Режиссёр купила её у местного радиолюбителя за бутылку домашнего вина.' },
    { n: '02', bold: 'Весь фильм снят за 14 дней.', rest: ' Команда жила в одном доме, завтраки снимали без камер — как репетиции.' },
    { n: '03', bold: 'Музыку написала Hana Tanaka', rest: ' — японский композитор, никогда не слышавший северного русского диалекта. Она сочиняла по фотографиям.' },
    { n: '04', bold: 'Ни одного зелёного цвета', rest: ' в кадре. Специально, чтобы кожа и мох читались по-разному.' },
  ],
  factAudio: 'послушать голосом · 2:14',
  gallery: [
    { id: 'pier',    tag: 'сцена на пирсе',    bgFrom: '#8A3A2A', bgTo: '#1f1611' },
    { id: 'room',    tag: 'бабушкина комната', bgFrom: '#C46B88', bgTo: '#2a1d14' },
    { id: 'morning', tag: 'северное утро',     bgFrom: '#D8A85A', bgTo: '#3a2a1e' },
    { id: 'radio',   tag: 'радиорубка',        bgFrom: '#6E7BA3', bgTo: '#17100B' },
    { id: 'forest',  tag: 'лес у дома',        bgFrom: '#7BA05B', bgTo: '#2a1d14' },
  ],
  galleryTotal: 38,
  similar: [
    { id: 'wind',    title: 'Северный ветер',  matchPct: 88, why: 'те же северные интерьеры и тишина',   bgFrom: '#8A3A2A' },
    { id: 'doors',   title: 'Тихие двери',     matchPct: 82, why: 'драма про неразговорчивого героя',    bgFrom: '#B8864A' },
    { id: 'shadows', title: 'Тени на воде',    matchPct: 74, why: 'документальный брат по духу',         bgFrom: '#7BA05B' },
    { id: 'letters', title: 'Письма с моря',   matchPct: 71, why: 'тоже о расстояниях и звуке',          bgFrom: '#6E7BA3' },
  ],
  reviews: [
    {
      id: 'anya',
      initial: 'А',
      name: 'Аня с ул. Мира',
      stars: 4,
      body: 'Смотрела в пятницу с чаем. <em>Этот фильм умеет ждать</em> — я не знала, что мне этого не хватало. Пирс, где Маш — плачь или нет, всё равно красиво.',
      likes: 34,
    },
    {
      id: 'kostya',
      initial: 'К',
      avatarBg: 'linear-gradient(135deg, #C46B88, #8A3A2A)',
      name: 'Костя-радист',
      stars: 5,
      body: 'Как человек, который реально ловит коротковолновые сигналы, <em>хочу обнять режиссёра</em>. Они не соврали в деталях. Шум правильный.',
      likes: 58,
    },
  ],
  reviewsTotal: 142,
  triggerWarning: {
    kicker: 'мика предупреждает',
    title: 'Есть тихая грусть, но без жести',
    body:
      'Фильм спокойный. Из тяжёлого — одна сцена похорон (57:20), одно упоминание пропавшего человека. Ни насилия, ни громких звуков.',
    tags: ['похороны', 'одиночество', 'тоска по отцу'],
  },
  tech: [
    { key: 'страна', value: 'Россия' },
    { key: 'язык', value: 'русский, саамский' },
    { key: 'субтитры', value: 'ru · en · ja · fr' },
    { key: 'озвучка', value: 'оригинал, дубляж' },
    { key: 'качество', value: '', isChips: true, chips: ['4K', 'HDR10', 'ATMOS'] },
  ],
  awards: [
    { place: 'Каннский кинофестиваль', result: 'секция «взгляд»' },
    { place: 'Кинотавр',               result: 'главный приз', accent: true },
    { place: 'Мурманск док',           result: 'приз зрителей' },
  ],
  avgRating: 8.4,
  ratingVoters: 2341,
  completionPct: 96,
  mikaFloatNote:
    'Если заснёшь — я запомню, на чём именно, и утром не буду спрашивать «точно?».',
};

// ============== SERIES ==============
const MOON: DetailData = {
  id: 'moon',
  type: 'series',
  titleLines: ['Лунная'],
  amberSuffix: 'станция',
  subtitle: 'сезон второй · 12 эпизодов',
  posterTitle: 'Лунная станция',
  year: '2024 — идёт',
  genres: 'аниме · сай-фай',
  duration: '12 × 24 мин',
  director: 'Анна Седых',
  age: '16+',
  hdChips: ['4K · HDR'],
  editorialLine: 'новая серия вышла · 12 мая',
  description:
    'Маленький экипаж <em>лунной исследовательской станции</em> находит редкое растение, которое отзывается только на голос. Тихое аниме о людях, которые учатся говорить с тем, что нельзя увидеть.',
  ctaLabel: 'Смотреть сейчас',
  ctaMini: 'С2 · Э3',
  resume: {
    kicker: 'сезон 2 · эпизод 3',
    value: '«Сад в невесомости» · 12:04 / 24:00',
    progress: 55,
  },
  mikaMatchQuote:
    'Это <em>аниме на три вечера</em>. Похоже на «Ghibli в космосе», а ты недавно досмотрела «Сад Дзиро».',
  mikaMatchWhy:
    'тихое, с женским голосом в центре, без экшена; герои медленно учатся понимать друг друга. Тебе такое нужно.',
  matchPct: 88,
  moods: [
    { key: 'pace',     label: 'темп',       icon: 'clock',   value: 35, valueLabel: 'спокойный' },
    { key: 'warmth',   label: 'тепло',      icon: 'sparkle', value: 78, valueLabel: 'высоко' },
    { key: 'sadness',  label: 'грусть',     icon: 'heart',   value: 52, valueLabel: 'светлая' },
    { key: 'darkness', label: 'тьма',       icon: 'eye',     value: 24, valueLabel: 'почти нет' },
    { key: 'loudness', label: 'громкость',  icon: 'volume',  value: 30, valueLabel: 'тихо' },
    { key: 'intimacy', label: 'близость',   icon: 'user',    value: 84, valueLabel: 'камерно' },
  ],
  cast: [
    { id: 'midori', role: 'ботаник', name: 'Мидори Кано', quote: '«Ботаника — это слушать.»', phFrom: '#C46B88', phTo: '#4a2418' },
    { id: 'rei',    role: 'радист', name: 'Рей Танака',   quote: '«Я всегда говорю с эфиром.»', phFrom: '#6E7BA3', phTo: '#17100B' },
    { id: 'saki',   role: 'капитан', name: 'Саки Хосино', quote: '«Тишина — самый громкий сигнал.»', phFrom: '#B8864A', phTo: '#2a1d14' },
    { id: 'nao',    role: 'инженер', name: 'Нао Мори',    quote: '«Я прикручиваю надежды.»', phFrom: '#D8A85A', phTo: '#7E5A2D' },
  ],
  crew: [
    { role: 'режиссёр', name: 'Хана Ито' },
    { role: 'худрук', name: 'Хиро Оно' },
    { role: 'музыка', name: 'Hana Tanaka' },
    { role: 'сценарий', name: 'Ито, Кудо' },
  ],
  seasons: [
    { id: 's1', label: 'Сезон 1' },
    { id: 's2', label: 'Сезон 2 · идёт', current: true },
    { id: 'sp', label: 'Спецвыпуски' },
  ],
  episodes: [
    {
      id: 's2e1', season: 2, number: 1, date: '12 апр',
      title: 'Первая оранжерея',
      desc: 'Экипаж находит семечко, которое, кажется, проросло само по себе. Мидори ведёт дневник, пытаясь понять что оно слышит.',
      durationMin: 24, bgFrom: '#6E7BA3', progress: 100, state: 'watched',
    },
    {
      id: 's2e2', season: 2, number: 2, date: '19 апр',
      title: 'Разговор с радио',
      desc: 'Рей записывает шёпот станции на магнитную плёнку — впервые пытается ответить. Растение реагирует на его голос.',
      durationMin: 24, bgFrom: '#C46B88', progress: 100, state: 'watched',
    },
    {
      id: 's2e3', season: 2, number: 3, date: 'сейчас',
      title: 'Сад в невесомости',
      desc: 'Растение начинает цвести, но только когда никого рядом. Мика, если смотришь, обязательно не пропусти сцену на 19-й минуте.',
      durationMin: 24, bgFrom: '#E89440', progress: 50, state: 'current',
      note: '12:04 / 24:00',
    },
    {
      id: 's2e4', season: 2, number: 4, date: '12 мая',
      title: 'Тихая капсула',
      desc: 'Мидори уходит в одиночный спуск, чтобы найти, откуда растение слышит имя. Эпизод, за который плакали на показе.',
      durationMin: 24, bgFrom: '#D8A85A', progress: 0, state: 'upcoming', note: 'новое',
    },
    {
      id: 's2e5', season: 2, number: 5, date: '19 мая · скоро',
      title: 'Имя растения',
      desc: 'Команда решает, как называть то, что живёт среди них. Мика шепнул: «У него уже есть имя, просто мы его ещё не слышим».',
      durationMin: 24, bgFrom: '#7BA05B', progress: 0, state: 'upcoming',
    },
  ],
  facts: [
    { n: '01', bold: 'Голос растения — настоящий.', rest: ' Студия записала звук ксилофона, воды и японских арф. Каждое цветение звучит по-своему.' },
    { n: '02', bold: 'Анимация рисуется вручную.', rest: ' Только эффекты невесомости собраны на компьютере. В каждом эпизоде — примерно 3 200 кадров.' },
    { n: '03', bold: 'Hana Tanaka — музыка', rest: ' написана специально для аниме: партитуры лежат на официальном сайте в открытом доступе.' },
    { n: '04', bold: 'В эпизоде 4', rest: ' есть 2-минутная сцена без диалогов. Режиссёр сказала: «мы хотели, чтобы вы услышали свет».' },
  ],
  factAudio: 'послушать голосом · 1:52',
  gallery: [
    { id: 'bridge',  tag: 'лунный мост',     bgFrom: '#6E7BA3', bgTo: '#1f1611' },
    { id: 'garden',  tag: 'сад в невесомости', bgFrom: '#C46B88', bgTo: '#2a1d14' },
    { id: 'signal',  tag: 'радиорубка Рея',  bgFrom: '#D8A85A', bgTo: '#3a2a1e' },
    { id: 'earth',   tag: 'вид на землю',    bgFrom: '#8A3A2A', bgTo: '#17100B' },
    { id: 'storm',   tag: 'метеоритная буря', bgFrom: '#7BA05B', bgTo: '#2a1d14' },
  ],
  galleryTotal: 46,
  similar: [
    { id: 'sunclass',  title: 'Солнечный класс', matchPct: 86, why: 'школьное аниме с тихим чудом', bgFrom: '#F0B168' },
    { id: 'zirosgarden', title: 'Сад Дзиро',     matchPct: 81, why: 'ботаника как любовь',          bgFrom: '#7BA05B' },
    { id: 'ghibli',    title: 'Неба мальчики',   matchPct: 78, why: 'студия Ghibli в своём',         bgFrom: '#C46B88' },
    { id: 'signal',    title: 'Северный сигнал', matchPct: 74, why: 'тоже о расстояниях и связи',    bgFrom: '#6E7BA3' },
  ],
  reviews: [
    {
      id: 'nao',
      initial: 'Н',
      name: 'Наташа-астро',
      stars: 5,
      body: 'Смотрю эпизоды как молитву. <em>Они про тишину</em>, а не про космос. Пересмотрю всё снова, потому что жалко.',
      likes: 42,
    },
    {
      id: 'mira',
      initial: 'М',
      avatarBg: 'linear-gradient(135deg, #6E7BA3, #2a1d14)',
      name: 'Мира с орбиты',
      stars: 5,
      body: 'Единственное аниме, в котором я слышу <em>паузы</em>. Оно дышит с тобой. Мидори — это я осенью.',
      likes: 67,
    },
  ],
  reviewsTotal: 248,
  triggerWarning: {
    kicker: 'мика предупреждает',
    title: 'Мягкое аниме, но есть моменты',
    body:
      'В эпизоде 4 — сцена одиночного спуска (16:20) с клаустрофобией. В эпизоде 7 — упоминание смерти члена экипажа в прошлом.',
    tags: ['клаустрофобия', 'тихая утрата', 'одиночество'],
  },
  tech: [
    { key: 'страна', value: 'Япония' },
    { key: 'язык', value: 'японский' },
    { key: 'субтитры', value: 'ru · en · fr · es' },
    { key: 'озвучка', value: 'оригинал, дубляж' },
    { key: 'качество', value: '', isChips: true, chips: ['4K', 'HDR10', 'ATMOS'] },
  ],
  awards: [
    { place: 'Токио Аним', result: 'сериал года', accent: true },
    { place: 'Crunchyroll', result: 'номинация' },
    { place: 'Annecy', result: 'селекция' },
  ],
  avgRating: 9.1,
  ratingVoters: 4580,
  completionPct: 94,
  mikaFloatNote: 'Эпизод 4 выйдет 12 мая. Напомнить?',
};

export const DETAIL_BY_ID: Record<string, DetailData> = {
  radio: RADIO,
  moon: MOON,
};

/**
 * Map whatever card-id we have on Home/Search → one of the few
 * "real" detail entries we currently ship mock data for.
 *
 * Anything anime/series-shaped ends up on `moon`; everything else → `radio`.
 */
const ALIAS_TO_DETAIL: Record<string, keyof typeof DETAIL_BY_ID> = {
  radio: 'radio',
  moon: 'moon',
  // Home — continueWatching
  stone: 'radio',
  light: 'moon',
  // Home — newReleases
  'stone-garden': 'radio',
  'moon-station': 'moon',
  'little-flame': 'moon',
  'northern-signal': 'radio',
  shadows: 'radio',
  'quiet-doors': 'radio',
  // Spotlight — searchData
  wind: 'radio',
  warm: 'radio',
  late: 'radio',
  sun: 'moon',
  letters: 'radio',
  sedykh: 'radio',
  lunin: 'radio',
  coll1: 'radio',
  coll2: 'moon',
  // Detail Similar hints
  doors: 'radio',
  sunclass: 'moon',
  zirosgarden: 'moon',
  ghibli: 'moon',
  signal: 'moon',
};

export function resolveDetailId(id: string): keyof typeof DETAIL_BY_ID {
  return ALIAS_TO_DETAIL[id] ?? 'radio';
}

export function getDetail(id: string): DetailData | undefined {
  const direct = DETAIL_BY_ID[id];
  if (direct) return direct;
  const aliased = ALIAS_TO_DETAIL[id];
  return aliased ? DETAIL_BY_ID[aliased] : undefined;
}
