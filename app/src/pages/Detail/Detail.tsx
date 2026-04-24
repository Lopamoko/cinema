import { useEffect } from 'react';
import { Navigate, useParams } from 'react-router-dom';
import { getDetail } from '../../data/detailData';
import { catalogToDetailData } from '../../data/detailAdapter';
import { useCatalogTitle } from '../../hooks/useCatalogTitle';
import { Aside } from './components/Aside';
import { CastRow } from './components/CastRow';
import { DetailHero } from './components/DetailHero';
import { DetailMikaFloat } from './components/DetailMikaFloat';
import { Episodes } from './components/Episodes';
import { Gallery } from './components/Gallery';
import { MikaMatch } from './components/MikaMatch';
import { MikaTells } from './components/MikaTells';
import { MoodSpectrum } from './components/MoodSpectrum';
import { Reviews } from './components/Reviews';
import { Similar } from './components/Similar';
import { Topbar } from './components/Topbar';
import s from './Detail.module.css';

// UUIDs are the catalog-api id shape. Mock ids ('radio', 'moon') are
// not uuids, so this also doubles as a dispatch between real vs mock
// routes — no extra convention needed on the route side.
const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function Detail() {
  const { id = 'radio' } = useParams();
  const isCatalog = UUID_RE.test(id);
  const catalogResult = useCatalogTitle(isCatalog ? id : undefined);

  // Scroll to top on route change
  useEffect(() => {
    window.scrollTo({ top: 0, left: 0, behavior: 'instant' as ScrollBehavior });
  }, [id]);

  // Resolve detail data: real catalog title overlaid on a mock template
  // when the route id is a uuid; full mock otherwise.
  const data = isCatalog
    ? catalogResult.detail
      ? catalogToDetailData(catalogResult.detail)
      : null
    : getDetail(id);

  // Loading / error gates for the catalog path.
  if (isCatalog && catalogResult.loading) {
    return <div className={s.page} aria-busy="true" />;
  }
  if (isCatalog && catalogResult.notFound) {
    return <Navigate to="/" replace />;
  }

  if (!data) {
    return <Navigate to="/" replace />;
  }

  return (
    <div className={s.page}>
      <Topbar />
      <DetailHero data={data} />

      <main className={s.body}>
        {/* Left column */}
        <div>
          <MikaMatch
            quote={data.mikaMatchQuote}
            why={data.mikaMatchWhy}
            matchPct={data.matchPct}
          />

          <MoodSpectrum moods={data.moods} />

          {data.type === 'series' && data.seasons && data.episodes && (
            <Episodes seasons={data.seasons} episodes={data.episodes} />
          )}

          <CastRow cast={data.cast} crew={data.crew} />

          <MikaTells
            facts={data.facts}
            audio={data.factAudio}
            title={
              data.type === 'series'
                ? 'Что я узнал об этом аниме'
                : 'Что я узнал об этом фильме'
            }
          />

          <Gallery tiles={data.gallery} total={data.galleryTotal} />

          <Similar items={data.similar} />

          <Reviews reviews={data.reviews} total={data.reviewsTotal} />
        </div>

        {/* Right column */}
        <Aside data={data} />
      </main>

      <DetailMikaFloat note={data.mikaFloatNote} />
    </div>
  );
}

export default Detail;
