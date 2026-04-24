import type { CSSProperties } from 'react';
import { Icon } from '../../components/icons/Icon';
import { Mika } from '../../components/mika/Mika';
import { MikaLoader } from '../../components/skeleton/MikaLoader';
import { useFakeLoading } from '../../hooks/useFakeLoading';
import { chips as mockChips, continueWatching, editorial, newReleases } from '../../data/mockData';
import type { Chip } from '../../data/mockData';
import { titleToPosterItem } from '../../data/api';
import { useFeaturedTitles } from '../../hooks/useFeaturedTitles';
import { useCatalogGenres } from '../../hooks/useCatalogGenres';

// Small deterministic palette so the same genre always gets the same
// accent colour across reloads. The existing design ships roughly this
// set in mockData.ts — we keep the vibe.
const CHIP_PALETTE = ['#E89440', '#C46B88', '#7BA05B', '#8A3A2A', '#D8A85A', '#B8864A', '#6E7BA3', '#3c2a46'];
function hashIndex(s: string, mod: number): number {
  let h = 0;
  for (const ch of s) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return h % mod;
}
import { ContinueCard, EditorialCard, PosterCard } from './components/Cards';
import { Hero } from './components/Hero';
import { HomeSkeleton } from './components/HomeSkeleton';
import { MikaFloat } from './components/MikaFloat';
import { Nav } from './components/Nav';
import { Shelf } from './components/Shelf';
import s from './Home.module.css';

export function Home() {
  const loading = useFakeLoading(1500);

  // Real catalog data for the "Новинки недели" shelf. Errors fall back
  // to the mock list so design review never hits a blank screen when
  // catalog-api is down.
  const featured = useFeaturedTitles({ kind: 'anime', limit: 10 });
  const posterItems = featured.titles.length > 0 ? featured.titles.map(titleToPosterItem) : newReleases;

  // Quick-filter chips populated from real catalog genres, ordered by
  // title count desc so the biggest categories surface first. We cap
  // at 7 (design's initial count) — anything more would overflow the
  // row on phone widths.
  const genres = useCatalogGenres(7);
  const chips: Chip[] = genres.genres.length > 0
    ? genres.genres.map((g) => ({
        label: g.label,
        color: CHIP_PALETTE[hashIndex(g.slug, CHIP_PALETTE.length)],
      }))
    : mockChips;

  if (loading) {
    return (
      <div className={s.page}>
        <Nav />
        <MikaLoader />
        <HomeSkeleton />
      </div>
    );
  }

  return (
    <div className={s.page}>
      <Nav />

      <Hero />

      <main className={s.main}>
        <div className={s.chipsRow} role="list" aria-label="Быстрые фильтры">
          {chips.map((c) => (
            <button
              type="button"
              key={c.label}
              className={s.chip}
              role="listitem"
              style={{ '--chip-c': c.color } as CSSProperties}
            >
              <span className={s.chipDot} />
              {c.label}
            </button>
          ))}
          <button type="button" className={`${s.chip} ${s.filterChip}`} role="listitem">
            <Icon name="filter" size={14} /> Все фильтры
          </button>
        </div>

        <Shelf
          title="Продолжить просмотр"
          actionLabel="Всё"
          onAction={() => {}}
          gridClass={s.gridCont}
        >
          {continueWatching.map((item) => (
            <ContinueCard key={item.id} item={item} />
          ))}
        </Shelf>

        <Shelf
          title={
            <>
              <span className={s.mikaInline}>
                <Mika state="idle" size="sm" />
              </span>
              Мика собрал для Маши
            </>
          }
          meta="обновлено сегодня · 12 фильмов"
          gridClass={s.gridEditorial}
        >
          {editorial.map((item) => (
            <EditorialCard key={item.id} item={item} />
          ))}
        </Shelf>

        <Shelf
          title="Новинки недели"
          meta={featured.error ? 'офлайн — показываем мок' : '24 — 30 апреля'}
          actionLabel="Всё"
          onAction={() => {}}
          gridClass={s.gridPosters}
        >
          {posterItems.map((item) => (
            <PosterCard key={item.id} item={item} />
          ))}
        </Shelf>
      </main>

      <MikaFloat />

      <footer className={s.footer}>
        <div>© 2026 Mika Watch · сделано тёплыми руками</div>
        <nav className={s.links} aria-label="Нижнее меню">
          <a href="#policy">Политика</a>
          <a href="#support">Поддержка</a>
          <a href="#tv">Смарт-ТВ</a>
        </nav>
      </footer>
    </div>
  );
}

export default Home;
