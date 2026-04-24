import { useCallback, useEffect, useRef, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { useLocation, useNavigate } from 'react-router-dom';
import { Icon, type IconName } from '../icons/Icon';
import { Logo } from '../Logo';
import { Mika } from '../mika/Mika';
import { useSearch } from '../search/SearchProvider';
import s from './Drawer.module.css';

export interface DrawerProps {
  open: boolean;
  onClose(): void;
}

interface NavItem {
  id: string;
  label: string;
  icon: IconName;
  to?: string;
  meta?: string;
  /** If true and clicked, the drawer closes without any extra action */
  action?: 'search' | 'logout';
  danger?: boolean;
}

interface NavSection {
  id: string;
  title: string;
  items: NavItem[];
}

const SECTIONS: NavSection[] = [
  {
    id: 'watch',
    title: 'смотреть',
    items: [
      { id: 'home',    label: 'Главная',     icon: 'home',   to: '/' },
      { id: 'movies',  label: 'Фильмы',      icon: 'film',   to: '/movies',    meta: '1 248' },
      { id: 'series',  label: 'Сериалы',     icon: 'series', to: '/series',    meta: '382' },
      { id: 'kids',    label: 'Мультфильмы', icon: 'toon',   to: '/kids',      meta: '164' },
    ],
  },
  {
    id: 'mine',
    title: 'моё',
    items: [
      { id: 'resume',   label: 'Продолжить', icon: 'clock',    to: '/#continue',  meta: '3' },
      { id: 'favorite', label: 'Избранное',  icon: 'bookmark', to: '/favorites',  meta: '12' },
      { id: 'history',  label: 'История',    icon: 'history',  to: '/history' },
      { id: 'downloads', label: 'Скачанное', icon: 'download', to: '/downloads',  meta: '2 фильма' },
    ],
  },
  {
    id: 'settings',
    title: 'настройки',
    items: [
      { id: 'quality',  label: 'Качество',            icon: 'quality',  to: '/settings/quality',  meta: 'авто' },
      { id: 'subs',     label: 'Субтитры',            icon: 'caption',  to: '/settings/subs',     meta: 'рус' },
      { id: 'parental', label: 'Родительский режим', icon: 'shield',   to: '/settings/parental' },
      { id: 'logout',   label: 'Выйти',               icon: 'logout',   action: 'logout',          danger: true },
    ],
  },
];

export function Drawer({ open, onClose }: DrawerProps) {
  const location = useLocation();
  const navigate = useNavigate();
  const { openSearch } = useSearch();
  const panelRef = useRef<HTMLDivElement | null>(null);
  const lastFocusRef = useRef<HTMLElement | null>(null);

  // Body scroll lock + focus management
  useEffect(() => {
    if (!open) return;
    lastFocusRef.current = document.activeElement as HTMLElement;
    const prevOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    // Focus the close button for good a11y default
    requestAnimationFrame(() => {
      panelRef.current?.querySelector<HTMLElement>('[data-close="true"]')?.focus();
    });
    return () => {
      document.body.style.overflow = prevOverflow;
      lastFocusRef.current?.focus();
    };
  }, [open]);

  // Esc to close
  useEffect(() => {
    if (!open) return;
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
      }
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [open, onClose]);

  const handleNav = useCallback(
    (item: NavItem) => {
      onClose();
      if (item.action === 'search') {
        openSearch();
        return;
      }
      if (item.action === 'logout') {
        // Navigate to login as a placeholder for logout flow
        navigate('/login');
        return;
      }
      if (item.to) {
        navigate(item.to);
      }
    },
    [navigate, onClose, openSearch]
  );

  const isActive = useCallback(
    (item: NavItem) => {
      if (!item.to) return false;
      // Exact match for '/', startsWith for others
      if (item.to === '/') return location.pathname === '/';
      return location.pathname.startsWith(item.to);
    },
    [location.pathname]
  );

  const content = (
    <div
      className={`${s.root} ${open ? s.open : ''}`}
      aria-hidden={!open}
    >
      <div
        className={s.scrim}
        onClick={onClose}
        role="button"
        aria-label="Закрыть меню"
        tabIndex={-1}
      />

      <aside
        ref={panelRef}
        className={s.panel}
        role="dialog"
        aria-modal="true"
        aria-label="Главное меню"
      >
        <header className={s.head}>
          <Logo size="md" />
          <button
            type="button"
            className={s.close}
            onClick={onClose}
            aria-label="Закрыть меню"
            data-close="true"
          >
            <Icon name="close" size={16} />
          </button>
        </header>

        <button
          type="button"
          className={s.profile}
          onClick={() => {
            onClose();
            navigate('/profile');
          }}
          aria-label="Открыть профиль"
        >
          <div className={s.mikaWrap} aria-hidden="true">
            <Mika state="wave" size="sm" />
          </div>
          <div className={s.body}>
            <div className={s.name}>Привет, Маша</div>
            <div className={s.sub}>
              у тебя <b>3 недосмотренных</b> · <b>12 избранных</b>
            </div>
          </div>
          <span className={s.chev} aria-hidden="true">
            <Icon name="chevronR" size={16} />
          </span>
        </button>

        <nav className={s.scroll} aria-label="Разделы">
          {SECTIONS.map((section) => (
            <div key={section.id}>
              <div className={s.sectionHeader}>{section.title}</div>
              {section.items.map((item) => {
                const active = isActive(item);
                return (
                  <button
                    key={item.id}
                    type="button"
                    className={`${s.item} ${active ? s.active : ''} ${item.danger ? s.danger : ''}`}
                    onClick={() => handleNav(item)}
                  >
                    <span className={s.ic}>
                      <Icon name={item.icon} size={18} />
                    </span>
                    <span>{item.label}</span>
                    {item.meta && <span className={s.meta}>{item.meta}</span>}
                  </button>
                );
              })}
            </div>
          ))}
        </nav>

        <footer className={s.foot}>
          <div className={s.mikaTip}>
            <div className={s.mikaWrap} aria-hidden="true">
              <Mika state="idle" size="sm" />
            </div>
            <div>
              <b>Мика шепчет:</b> если в «Продолжить» что-то застряло надолго — смело снимай с полки, не обидишь.
            </div>
          </div>
          <div className={s.version}>
            Mika Watch · <b>v3.4.1</b> · тёплый релиз
          </div>
        </footer>
      </aside>
    </div>
  );

  return createPortal(content, document.body);
}

/**
 * Tiny wrapper used by Drawer children — lets us export a typed NavItem shape
 * from the file without forcing consumers to import it.
 */
export const DrawerBody = ({ children }: { children: ReactNode }) => <>{children}</>;
