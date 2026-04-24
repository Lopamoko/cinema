import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Drawer } from '../../../components/drawer/Drawer';
import { Icon } from '../../../components/icons/Icon';
import { Logo } from '../../../components/Logo';
import { Mika } from '../../../components/mika/Mika';
import { useSearch } from '../../../components/search/SearchProvider';
import s from '../Home.module.css';

const TABS = [
  { key: 'home', label: 'Главная', active: true },
  { key: 'movies', label: 'Фильмы' },
  { key: 'series', label: 'Сериалы' },
  { key: 'kids', label: 'Мультфильмы' },
  { key: 'mine', label: 'Моё' },
];

export function Nav() {
  const [drawerOpen, setDrawerOpen] = useState(false);
  const { openSearch } = useSearch();
  const nav = useNavigate();

  return (
    <>
      <header className={s.nav}>
        <div className={s.navInner}>
          <Logo />

          <nav className={s.navLinks} aria-label="Основная навигация">
            {TABS.map((t) => (
              <a key={t.key} href={`#${t.key}`} className={t.active ? s.active : undefined}>
                {t.label}
              </a>
            ))}
          </nav>

          <div className={s.navRight}>
            <button
              type="button"
              className={s.searchTrigger}
              aria-label="Открыть поиск"
              onClick={openSearch}
            >
              <Icon name="search" size={16} />
              <span>Искать фильм, жанр, режиссёра…</span>
              <span className={s.kbd}>⌘ K</span>
            </button>
            <button type="button" className={s.iconBtn} aria-label="Смарт-ТВ">
              <Icon name="tv" />
            </button>
            <button type="button" className={s.iconBtn} aria-label="Моё">
              <Icon name="bookmark" />
            </button>
            <button type="button" className={s.mikaPet} aria-label="Мика хочет поговорить">
              <Mika state="wave" size="sm" />
              <span className={s.mikaPetBadge} aria-hidden="true" />
            </button>
            <button
              type="button"
              className={s.avatar}
              aria-label="Открыть профиль"
              onClick={() => nav('/profile')}
            >
              М
            </button>
            <button
              type="button"
              className={s.menuBtn}
              aria-label="Открыть меню"
              aria-expanded={drawerOpen}
              aria-controls="mika-drawer"
              onClick={() => setDrawerOpen(true)}
            >
              <Icon name="burger" size={20} />
            </button>
          </div>
        </div>
      </header>

      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} />
    </>
  );
}
