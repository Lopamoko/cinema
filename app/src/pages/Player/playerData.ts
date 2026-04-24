import type { Chapter, Frame } from './components/Scrubber';
import type { AudioTrack, DisplayMode, SubTrack } from './components/SubsPanel';

export interface PlayerSession {
  id: string;
  kicker: string;          // "сейчас смотришь · сериал"
  title: string;           // "Лунная станция · С2 · Э3"
  subtitle?: string;       // "Сад в невесомости"
  chips: { label: string; accent?: boolean; live?: boolean }[];
  durationSec: number;     // 24 * 60
  durationLabel: string;   // "24:00"
  endTimeLabel: string;    // "закончится в 22:41"
  initialProgress: number; // 0..1
  chapters: Chapter[];
  frames: Frame[];
  // Pause overlay copy
  pauseKicker: string;
  pauseHeadline: string;   // supports <br>
  pauseBody: string;
  // Subtitle line shown when subs are on
  liveSubtitle: string;
  // Audio/subs
  audioTracks: AudioTrack[];
  defaultAudio: string;
  subsTracks: SubTrack[];
  defaultSub: string;
  displayModes: DisplayMode[];
  defaultMode: string;
  // Next-up
  nextMeta: string;        // "с2 · э4 · 24 мин"
  nextTitle: string;       // "Тихая капсула"
  nextThumbFrom?: string;
  // Explain card
  explainTitle: string;
  explainBody: string;
  explainQuote?: string;
  // Intro window (in seconds, e.g. 0..60 counts as intro)
  introStartSec: number;
  introEndSec: number;
}

const MOON_S2E3: PlayerSession = {
  id: 'moon-s2e3',
  kicker: 'сейчас смотришь · сериал',
  title: 'Лунная станция · С2 · Э3',
  subtitle: 'Сад в невесомости',
  chips: [
    { label: '4K · HDR10', live: true },
    { label: 'ATMOS' },
    { label: 'оригинал · JP', accent: true },
  ],
  durationSec: 24 * 60,
  durationLabel: '24:00',
  endTimeLabel: 'закончится в 22:41',
  initialProgress: 0.5,
  chapters: [
    { id: 'ch1', label: '01 · открытие',         startPct: 0 },
    { id: 'ch2', label: '02 · оранжерея',        startPct: 0.21 },
    { id: 'ch3', label: '03 · сад в невесомости', startPct: 0.37 },
    { id: 'ch4', label: '04 · цветение',         startPct: 0.59 },
    { id: 'ch5', label: '05 · титры',            startPct: 0.84 },
  ],
  frames: [
    // Chapter 1 (8 frames)
    { a: '#4a2418', b: '#17100B', glow: 'rgba(222,122,34,0.3)', chapter: true },
    { a: '#4a2418', b: '#17100B' },
    { a: '#5a2c1c', b: '#17100B' },
    { a: '#6a3420', b: '#1a110c' },
    { a: '#7a3c24', b: '#1a110c' },
    { a: '#8A3A2A', b: '#1f1611' },
    { a: '#8A3A2A', b: '#1f1611' },
    { a: '#8A3A2A', b: '#1f1611' },
    // Chapter 2 (6 frames)
    { a: '#7BA05B', b: '#1f2a17', chapter: true },
    { a: '#7BA05B', b: '#1f2a17' },
    { a: '#8AB064', b: '#1f2a17' },
    { a: '#8AB064', b: '#253220' },
    { a: '#A5C17A', b: '#253220' },
    { a: '#A5C17A', b: '#253220' },
    // Chapter 3 (8 frames — current)
    { a: '#C46B88', b: '#2a1d14', glow: 'rgba(232,148,64,0.5)', chapter: true },
    { a: '#D67B98', b: '#2a1d14', glow: 'rgba(232,148,64,0.5)' },
    { a: '#E89440', b: '#2a1d14', glow: 'rgba(222,122,34,0.55)' },
    { a: '#E89440', b: '#1f1611', glow: 'rgba(222,122,34,0.6)' },
    { a: '#F0A856', b: '#2a1d14', glow: 'rgba(222,122,34,0.55)' },
    { a: '#E89440', b: '#2a1d14', glow: 'rgba(222,122,34,0.5)' },
    { a: '#D67B98', b: '#1f1611' },
    { a: '#C46B88', b: '#17100B' },
    // Chapter 4 (8 frames)
    { a: '#6E7BA3', b: '#17100B', chapter: true },
    { a: '#6E7BA3', b: '#17100B' },
    { a: '#7E8BB3', b: '#1a110c' },
    { a: '#8E9BC3', b: '#1a110c' },
    { a: '#8E9BC3', b: '#1a110c' },
    { a: '#9EABD3', b: '#1f1611' },
    { a: '#9EABD3', b: '#1f1611' },
    { a: '#AEBBE3', b: '#1f1611' },
    // Chapter 5 (5 frames)
    { a: '#3a2a1e', b: '#17100B', chapter: true },
    { a: '#3a2a1e', b: '#17100B' },
    { a: '#2a1d14', b: '#0E0906' },
    { a: '#2a1d14', b: '#0E0906' },
    { a: '#17100B', b: '#0E0906' },
  ],
  pauseKicker: 'сцена · сад в невесомости',
  pauseHeadline: 'Тихо.\nВозвращайся, когда готова.',
  pauseBody:
    'Пауза в 12:04 из 24:00. Я запомнил, на чём ты остановилась — и свет в комнате, и громкость.',
  liveSubtitle: '— Она слышит не нас. Она слышит тишину между нами.',
  audioTracks: [
    { id: 'jp',   label: 'Оригинал · японский',          meta: '5.1' },
    { id: 'ru',   label: 'Русский · полный дубляж',      meta: '5.1 ATMOS' },
    { id: 'rumg', label: 'Русский · многоголосый',       meta: 'STEREO' },
    { id: 'en',   label: 'English',                      meta: '5.1' },
  ],
  defaultAudio: 'jp',
  subsTracks: [
    { id: 'off',   label: 'Выключены' },
    { id: 'ru-f',  label: 'Русские · форсированные', meta: 'авто' },
    { id: 'ru-all',label: 'Русские · все' },
    { id: 'en',    label: 'English' },
    { id: 'jp-sdh',label: '日本語 · для слабослышащих' },
  ],
  defaultSub: 'ru-f',
  displayModes: [
    { id: 'warm',  label: 'Тёплый · ночной', meta: '−2 LUX' },
    { id: 'cinema', label: 'Кинотеатр' },
    { id: 'bright', label: 'Яркий' },
  ],
  defaultMode: 'warm',
  nextMeta: 'с2 · э4 · 24 мин',
  nextTitle: 'Тихая капсула',
  nextThumbFrom: '#7BA05B',
  explainTitle: 'Что сейчас происходит?',
  explainBody:
    'Мидори впервые услышала, как растение отвечает ей по имени. Это поворотная сцена сезона — режиссёр репетировала её 11 дней.',
  explainQuote:
    '«Голос растения звучит в той же тональности, что и колыбельная, которую пела мама Мидори» — из интервью Hana Tanaka.',
  introStartSec: 0,
  introEndSec: 60,
};

const RADIO_MOVIE: PlayerSession = {
  id: 'radio-movie',
  kicker: 'сейчас смотришь · фильм',
  title: 'Радиомолчание',
  subtitle: 'сцена на пирсе',
  chips: [
    { label: '4K · HDR10', live: true },
    { label: 'ATMOS' },
    { label: 'оригинал · RU', accent: true },
  ],
  durationSec: 108 * 60,
  durationLabel: '1:48:00',
  endTimeLabel: 'закончится в 00:42',
  initialProgress: 42 / 108,
  chapters: [
    { id: 'ch1', label: '01 · пролог',        startPct: 0 },
    { id: 'ch2', label: '02 · городок',       startPct: 0.18 },
    { id: 'ch3', label: '03 · сигнал',        startPct: 0.36 },
    { id: 'ch4', label: '04 · пирс',          startPct: 0.58 },
    { id: 'ch5', label: '05 · тишина',        startPct: 0.82 },
  ],
  frames: [
    { a: '#3a2a1e', b: '#17100B', chapter: true },
    { a: '#3a2a1e', b: '#17100B' },
    { a: '#4a3428', b: '#1a110c' },
    { a: '#5a3c2e', b: '#1a110c' },
    { a: '#8A3A2A', b: '#1f1611', chapter: true, glow: 'rgba(232,148,64,0.35)' },
    { a: '#8A3A2A', b: '#1f1611' },
    { a: '#9A4430', b: '#2a1d14' },
    { a: '#A94C3A', b: '#2a1d14' },
    { a: '#E89440', b: '#2a1d14', chapter: true, glow: 'rgba(222,122,34,0.6)' },
    { a: '#F0A856', b: '#1f1611', glow: 'rgba(222,122,34,0.6)' },
    { a: '#E89440', b: '#1f1611' },
    { a: '#D67B98', b: '#2a1d14', chapter: true, glow: 'rgba(196,107,136,0.4)' },
    { a: '#C46B88', b: '#1f1611' },
    { a: '#6E7BA3', b: '#17100B' },
    { a: '#6E7BA3', b: '#17100B' },
    { a: '#17100B', b: '#0E0906', chapter: true },
    { a: '#17100B', b: '#0E0906' },
  ],
  pauseKicker: 'сцена · пирс',
  pauseHeadline: 'Тихо.\nВозвращайся, когда готова.',
  pauseBody:
    'Пауза в 42:17 из 1:48:00. Я запомнил, на чём ты остановилась — и свет в комнате, и громкость.',
  liveSubtitle: '— Радио молчит. Значит, слушают все.',
  audioTracks: [
    { id: 'ru',   label: 'Оригинал · русский', meta: '5.1 ATMOS' },
    { id: 'en',   label: 'English',            meta: '5.1' },
  ],
  defaultAudio: 'ru',
  subsTracks: [
    { id: 'off',    label: 'Выключены' },
    { id: 'ru-f',   label: 'Русские · форсированные', meta: 'авто' },
    { id: 'ru-all', label: 'Русские · все' },
    { id: 'en',     label: 'English' },
  ],
  defaultSub: 'off',
  displayModes: [
    { id: 'warm',   label: 'Тёплый · ночной', meta: '−2 LUX' },
    { id: 'cinema', label: 'Кинотеатр' },
    { id: 'bright', label: 'Яркий' },
  ],
  defaultMode: 'warm',
  nextMeta: 'продолжение · 0:12',
  nextTitle: 'Северный ветер',
  nextThumbFrom: '#8A3A2A',
  explainTitle: 'Что сейчас происходит?',
  explainBody:
    'Радиолюбитель ловит сигнал, который не должен был существовать. Переломная сцена — впервые звучит имя дочери.',
  explainQuote:
    '«Мы взяли реальную запись с маяка в Териберке и не почистили шум — это было условие режиссёра».',
  introStartSec: 0,
  introEndSec: 90,
};

const SESSIONS: Record<string, PlayerSession> = {
  'moon-s2e3': MOON_S2E3,
  radio: RADIO_MOVIE,
  moon: MOON_S2E3,
};

// Anything series-shaped → moon-s2e3; everything else → radio movie
const SERIES_HINTS = new Set([
  'moon-station', 'sun', 'sunclass', 'zirosgarden', 'ghibli',
  's2e1', 's2e2', 's2e3', 's2e4', 's2e5',
  'moon', 'light', 'little-flame',
]);

export function getPlayerSession(id: string): PlayerSession {
  if (SESSIONS[id]) return SESSIONS[id];
  if (SERIES_HINTS.has(id)) return MOON_S2E3;
  return RADIO_MOVIE;
}

export function currentChapterId(
  progress: number,
  chapters: Chapter[]
): string {
  let current = chapters[0]?.id ?? '';
  for (const c of chapters) {
    if (progress >= c.startPct) current = c.id;
  }
  return current;
}
