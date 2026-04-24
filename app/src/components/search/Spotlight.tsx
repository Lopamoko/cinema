import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { CSSProperties } from 'react';
import { createPortal } from 'react-dom';
import { useNavigate } from 'react-router-dom';
import { Icon } from '../icons/Icon';
import { Mika } from '../mika/Mika';
import {
  DEFAULT_RECENT,
  KIND_GROUP_LABEL,
  KIND_LABEL,
  MOODS,
  SEARCH_ITEMS,
  type SearchItem,
  type SearchKind,
  filterItems,
} from '../../data/searchData';
import type { CatalogTitle } from '../../data/api';
import { useCatalogSearch } from '../../hooks/useCatalogSearch';
import s from './Spotlight.module.css';

// Adapter: CatalogTitle → SearchItem so the existing Spotlight row UI
// keeps working unchanged. `anime` collapses into `series` for the
// kind-group layout; the SEARCH badge already shows "сериал" for both.
const PALETTE = ['#2a1d14', '#3a2a1e', '#C46B88', '#4a2418', '#8A3A2A', '#D8A85A', '#F0B168', '#6E7BA3'];
function catalogToSearchItem(t: CatalogTitle, index: number): SearchItem {
  const kind: SearchKind = t.kind === 'movie' ? 'movie' : 'series';
  const meta = [
    t.genres[0],
    t.releaseYear ? String(t.releaseYear) : null,
    t.runtimeMinutes ? `${Math.round(t.runtimeMinutes)} мин` : t.episodeCount ? `${t.episodeCount} эп.` : null,
  ]
    .filter(Boolean)
    .join(' · ');
  return {
    id: t.id,
    kind,
    title: t.title,
    meta: meta || '—',
    match: t.averageRating != null ? Math.round(t.averageRating * 10) : undefined,
    color: PALETTE[index % PALETTE.length],
  };
}

type View = 'empty-start' | 'typing' | 'no-results' | 'listening';

const RECENT_KEY = 'mika-watch:recent-search';

function loadRecent(): string[] {
  if (typeof window === 'undefined') return DEFAULT_RECENT;
  try {
    const raw = localStorage.getItem(RECENT_KEY);
    if (!raw) return DEFAULT_RECENT;
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.slice(0, 8) : DEFAULT_RECENT;
  } catch {
    return DEFAULT_RECENT;
  }
}

function saveRecent(list: string[]) {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem(RECENT_KEY, JSON.stringify(list.slice(0, 8)));
  } catch {
    /* storage might be disabled (Safari private) */
  }
}

/** Split text so matches of `q` become <em>. */
function Highlight({ text, query }: { text: string; query: string }) {
  if (!query) return <>{text}</>;
  const low = text.toLowerCase();
  const lq = query.toLowerCase();
  const i = low.indexOf(lq);
  if (i < 0) return <>{text}</>;
  return (
    <>
      {text.slice(0, i)}
      <em>{text.slice(i, i + query.length)}</em>
      {text.slice(i + query.length)}
    </>
  );
}

function Thumb({ item }: { item: SearchItem }) {
  const isPoster = item.kind === 'movie' || item.kind === 'series';
  const style = {
    '--bg-from': item.color,
    '--bg-to': '#17100B',
  } as CSSProperties;
  return (
    <div className={`${s.thumb} ${isPoster ? s.poster : ''}`} style={style}>
      <div className={s.ph} />
      {item.kind === 'person' && <Icon name="user" size={20} className={s.thumbIcon} />}
      {item.kind === 'coll' && <Icon name="film" size={20} className={s.thumbIcon} />}
    </div>
  );
}

export interface SpotlightProps {
  open: boolean;
  onClose: () => void;
}

export function Spotlight({ open, onClose }: SpotlightProps) {
  const navigate = useNavigate();
  const [view, setView] = useState<View>('empty-start');
  const [query, setQuery] = useState('');
  const [focusIdx, setFocusIdx] = useState(0);
  const [recent, setRecent] = useState<string[]>(() => loadRecent());
  const inputRef = useRef<HTMLInputElement | null>(null);
  const bodyRef = useRef<HTMLDivElement | null>(null);
  const lastFocusedEl = useRef<HTMLElement | null>(null);

  // Backend-driven search (Meilisearch via catalog-api). Returns instantly
  // from local state when query is empty; otherwise debounces 200ms inside
  // the hook. On transport error we fall back to the mock filter so design
  // review never hits a dead Spotlight.
  const backend = useCatalogSearch(view === 'typing' ? query : '');
  const results = useMemo<SearchItem[]>(() => {
    if (view !== 'typing') return [];
    if (backend.items.length > 0) {
      return backend.items.map(catalogToSearchItem);
    }
    // Pending request: keep last frame visible by returning current mock
    // filter. Only show a truly empty list when the mock also has nothing.
    if (backend.loading || backend.error) {
      return filterItems(query, SEARCH_ITEMS);
    }
    return [];
  }, [query, view, backend.items, backend.loading, backend.error]);

  // Flat list of items grouped by kind (for arrow-nav)
  const flatResults = useMemo(() => {
    const groups: SearchKind[] = ['movie', 'series', 'person', 'coll'];
    return groups.flatMap((k) => results.filter((r) => r.kind === k));
  }, [results]);

  // Reset state when closing
  useEffect(() => {
    if (open) {
      lastFocusedEl.current = document.activeElement as HTMLElement;
      setView('empty-start');
      setQuery('');
      setFocusIdx(0);
      // lock body scroll
      document.body.style.overflow = 'hidden';
      requestAnimationFrame(() => inputRef.current?.focus());
    } else {
      document.body.style.overflow = '';
      lastFocusedEl.current?.focus();
    }
    return () => {
      document.body.style.overflow = '';
    };
  }, [open]);

  // Global keyboard nav while open
  useEffect(() => {
    if (!open) return;
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
        return;
      }
      if (view === 'typing' && flatResults.length > 0) {
        if (e.key === 'ArrowDown') {
          e.preventDefault();
          setFocusIdx((idx) => Math.min(idx + 1, flatResults.length - 1));
        } else if (e.key === 'ArrowUp') {
          e.preventDefault();
          setFocusIdx((idx) => Math.max(idx - 1, 0));
        } else if (e.key === 'Enter') {
          e.preventDefault();
          const item = flatResults[focusIdx];
          if (item) openSearchItem(item);
        }
      } else if (e.key === 'Enter' && query.trim() && view === 'empty-start') {
        // Enter on empty start with text → switch to typing
        e.preventDefault();
        setView('typing');
        setFocusIdx(0);
      }
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, view, flatResults, focusIdx]);

  // Keep focused item visible
  useEffect(() => {
    if (!bodyRef.current) return;
    const el = bodyRef.current.querySelector<HTMLElement>(`[data-focused="true"]`);
    el?.scrollIntoView({ block: 'nearest' });
  }, [focusIdx, flatResults.length]);

  const commitQuery = useCallback(
    (text: string, openItem = false) => {
      const t = text.trim();
      if (!t) return;
      setRecent((prev) => {
        const next = [t, ...prev.filter((r) => r.toLowerCase() !== t.toLowerCase())].slice(0, 8);
        saveRecent(next);
        return next;
      });
      if (openItem) {
        onClose();
      } else {
        setQuery(t);
        setView('typing');
        setFocusIdx(0);
        inputRef.current?.focus();
      }
    },
    [onClose]
  );

  const openSearchItem = useCallback(
    (item: SearchItem) => {
      // Save title to recent
      setRecent((prev) => {
        const next = [item.title, ...prev.filter((r) => r.toLowerCase() !== item.title.toLowerCase())].slice(0, 8);
        saveRecent(next);
        return next;
      });
      onClose();
      // Only movies/series have detail pages (so far)
      if (item.kind === 'movie' || item.kind === 'series') {
        navigate(`/title/${item.id}`);
      }
    },
    [onClose, navigate]
  );

  const removeRecent = (i: number) => {
    setRecent((prev) => {
      const next = prev.filter((_, idx) => idx !== i);
      saveRecent(next);
      return next;
    });
  };
  const clearRecent = () => {
    setRecent([]);
    saveRecent([]);
  };

  const onInputChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const next = e.target.value;
    setQuery(next);
    setView(next.trim() ? 'typing' : 'empty-start');
    setFocusIdx(0);
  };

  const toggleListening = () => {
    setView((v) => (v === 'listening' ? 'empty-start' : 'listening'));
  };

  if (!open) return null;

  const handleBackdropClick = (e: React.MouseEvent<HTMLDivElement>) => {
    if (e.target === e.currentTarget) onClose();
  };

  // ========== View content ==========

  const firstMovie = flatResults.find((r) => r.kind === 'movie');

  const header = (
    <div className={s.inputRow}>
      <span className={s.inputIcon}>
        <Icon name="search" size={22} />
      </span>
      <input
        ref={inputRef}
        className={s.input}
        type="text"
        placeholder="Ищи фильм, человека или фразу — ‘что-то тёплое на вечер’"
        value={query}
        onChange={onInputChange}
        autoComplete="off"
        autoCorrect="off"
        spellCheck={false}
        aria-label="Поиск"
      />
      <button
        type="button"
        className={`${s.mic} ${view === 'listening' ? s.listening : ''}`}
        onClick={toggleListening}
        aria-label={view === 'listening' ? 'Остановить голосовой поиск' : 'Голосовой поиск'}
      >
        <Icon name={view === 'listening' ? 'sparkle' : 'volume'} size={18} />
      </button>
      <span className={s.escHint}>ESC</span>
    </div>
  );

  const footer = (
    <div className={s.foot}>
      <div className={s.keys}>
        <span><kbd>↑</kbd><kbd>↓</kbd> навигация</span>
        <span><kbd>↵</kbd> открыть</span>
        <span><kbd>ESC</kbd> закрыть</span>
      </div>
      <div className={s.brand}>
        <span className={s.d} />
        Мика на связи
      </div>
    </div>
  );

  let body: React.ReactNode = null;

  if (view === 'empty-start') {
    body = (
      <>
        <div className={s.mikaBlock}>
          <div className={s.mikaWrap}>
            <Mika state="wave" size="md" />
          </div>
          <div className={s.talk}>
            <div className={s.kicker}>мика здесь</div>
            <div className={s.say}>
              Скажи, <em>какого настроения</em> тебе сегодня — я подберу.
              Можно словами или голосом.
            </div>
            <div className={s.tiny}>⌘K открывает поиск · ↑↓ выбор · ↵ смотреть</div>
          </div>
        </div>

        {recent.length > 0 && (
          <>
            <div className={s.section}>
              <div className={s.sectionLabel}>
                <span className={s.i}><Icon name="clock" size={12} /></span>
                Недавние запросы
              </div>
              <button type="button" className={s.sectionClear} onClick={clearRecent}>
                очистить
              </button>
            </div>
            {recent.map((r, i) => (
              <button
                type="button"
                key={`${r}-${i}`}
                className={s.recent}
                onClick={() => commitQuery(r)}
              >
                <Icon name="clock" size={14} />
                <span className={s.t}>{r}</span>
                <span
                  role="button"
                  tabIndex={-1}
                  className={s.rm}
                  onClick={(e) => {
                    e.stopPropagation();
                    removeRecent(i);
                  }}
                  aria-label="Удалить из истории"
                >
                  <Icon name="close" size={12} />
                </span>
              </button>
            ))}
          </>
        )}

        <div className={s.section}>
          <div className={s.sectionLabel}>
            <span className={s.i}><Icon name="sparkle" size={12} /></span>
            Попробуй фразой
          </div>
        </div>
        <div className={s.moods}>
          {MOODS.map((m) => (
            <button
              type="button"
              key={m.label}
              className={s.mood}
              onClick={() => commitQuery(m.label)}
            >
              <span className={s.ico}><Icon name={m.icon} size={12} /></span>
              {m.label}
            </button>
          ))}
        </div>

        <div className={s.section}>
          <div className={s.sectionLabel}>
            <span className={s.i}><Icon name="star" size={12} /></span>
            Сейчас смотрят
          </div>
        </div>
        {SEARCH_ITEMS.slice(0, 3).map((item) => (
          <ItemRow
            key={item.id}
            item={item}
            query=""
            focused={false}
            onClick={() => openSearchItem(item)}
          />
        ))}
      </>
    );
  } else if (view === 'typing') {
    if (flatResults.length === 0) {
      body = <NoResults query={query} onMood={(m) => commitQuery(m)} />;
    } else {
      // Group by kind
      let runningIdx = 0;
      const groups: React.ReactNode[] = [];
      (['movie', 'series', 'person', 'coll'] as SearchKind[]).forEach((kind) => {
        const items = results.filter((r) => r.kind === kind);
        if (items.length === 0) return;
        groups.push(
          <div className={s.section} key={`head-${kind}`}>
            <div className={s.sectionLabel}>
              {KIND_GROUP_LABEL[kind]} · {items.length}
            </div>
          </div>
        );
        items.forEach((item) => {
          const isFocused = runningIdx === focusIdx;
          groups.push(
            <ItemRow
              key={item.id}
              item={item}
              query={query}
              focused={isFocused}
              onClick={() => openSearchItem(item)}
            />
          );
          runningIdx++;
        });
      });

      body = (
        <>
          {firstMovie && (
            <div className={s.mikaBlock}>
              <div className={s.mikaWrap}>
                <Mika state="excited" size="md" />
              </div>
              <div className={s.talk}>
                <div className={s.kicker}>может, это</div>
                <div className={s.say}>
                  По «<em>{query}</em>» я бы начал с <em>{firstMovie.title}</em>.
                  {firstMovie.match !== undefined ? ` ${firstMovie.match}% совпадение по твоим любимым.` : ''}
                </div>
                <div className={s.tiny}>↵ чтобы смотреть · → подробнее</div>
              </div>
            </div>
          )}
          {groups}
        </>
      );
    }
  } else if (view === 'no-results') {
    body = <NoResults query={query} onMood={(m) => commitQuery(m)} />;
  } else if (view === 'listening') {
    body = (
      <>
        <div className={s.voicePanel}>
          <div className={s.bars}>
            <i /><i /><i /><i /><i /><i /><i /><i /><i /><i />
          </div>
          <div className={s.hint}>
            Слушаю… скажи <em>что-то тёплое на вечер</em> или <em>аниме про космос</em>
          </div>
          <button
            type="button"
            className={s.voiceCancel}
            onClick={() => setView('empty-start')}
          >
            ESC отменить
          </button>
        </div>
        <div className={s.section}>
          <div className={s.sectionLabel}>
            <span className={s.i}><Icon name="sparkle" size={12} /></span>
            Пока слушаю, вот подсказки
          </div>
        </div>
        {MOODS.slice(0, 4).map((m) => (
          <button
            type="button"
            key={m.label}
            className={s.recent}
            onClick={() => commitQuery(m.label)}
          >
            <Icon name={m.icon} size={14} />
            <span className={s.t}>«{m.label}»</span>
          </button>
        ))}
      </>
    );
  }

  const content = (
    <div
      className={s.backdrop}
      onClick={handleBackdropClick}
      role="dialog"
      aria-modal="true"
      aria-label="Поиск"
    >
      <div className={s.shell} onClick={(e) => e.stopPropagation()}>
        {header}
        <div className={s.body} ref={bodyRef}>
          {body}
        </div>
        {footer}
      </div>
    </div>
  );

  return createPortal(content, document.body);
}

function ItemRow({
  item,
  query,
  focused,
  onClick,
}: {
  item: SearchItem;
  query: string;
  focused: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      className={`${s.item} ${focused ? s.focused : ''}`}
      data-focused={focused || undefined}
      onClick={onClick}
    >
      <Thumb item={item} />
      <div className={s.info}>
        <div className={s.itemTitle}>
          <Highlight text={item.title} query={query} />
        </div>
        <div className={s.itemSub}>
          {item.match !== undefined && item.match > 0 && (
            <>
              <span className={s.match}>● {item.match}% подходит</span>
              <span className={s.d} />
            </>
          )}
          <span>{item.meta}</span>
        </div>
      </div>
      <span className={`${s.kindBadge} ${s[item.kind]}`}>{KIND_LABEL[item.kind]}</span>
      <span className={s.enterHint}>↵</span>
    </button>
  );
}

function NoResults({ query, onMood }: { query: string; onMood: (m: string) => void }) {
  return (
    <div className={s.empty}>
      <div className={s.mikaWrap}>
        <Mika state="sad" size="xl" />
      </div>
      <h3>Хм, ничего подходящего</h3>
      <p>
        По запросу «<b>{query || 'тишина'}</b>» у меня пусто. Но я умею по настроению — попробуй так:
      </p>
      <div className={s.hintChips}>
        {MOODS.map((m) => (
          <button
            type="button"
            key={m.label}
            className={s.mood}
            onClick={() => onMood(m.label)}
          >
            <span className={s.ico}><Icon name={m.icon} size={12} /></span>
            {m.label}
          </button>
        ))}
      </div>
    </div>
  );
}
