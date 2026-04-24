import type { CatalogTitleDetail } from './api';
import type { CastMember, CrewMember, DetailData, GalleryTile, SimilarTitle } from './detailData';
import { DETAIL_BY_ID } from './detailData';

/**
 * Overlays real catalog data on top of a mock detail template.
 *
 * Why a template + overlay, not a clean rewrite: the existing DetailData
 * shape carries a lot of Mika-specific editorial (matchPct, moods,
 * editorialLine, mikaMatchQuote, reviews, facts, trigger warnings…)
 * that the catalog API does not produce. Those live on mock data
 * until we build the editorial features backend-side. Fields the
 * backend *does* know about — title, year, genres, synopsis, cast,
 * images — are overlaid here so the page renders real titles today.
 *
 * The template used is the first mock DetailData in `DETAIL_BY_ID` — any
 * consistent shape works since every field we fill from `detail` gets
 * replaced; the mock just supplies remaining Mika editorial.
 */
export function catalogToDetailData(detail: CatalogTitleDetail): DetailData {
  // Pick a template that matches the kind (movie vs series/anime).
  const wantType: DetailData['type'] = detail.kind === 'movie' ? 'movie' : 'series';
  const tpl = Object.values(DETAIL_BY_ID).find((d) => d.type === wantType) ?? Object.values(DETAIL_BY_ID)[0];

  const cast = mapCast(detail);
  const crew = mapCrew(detail);
  const gallery = mapGallery(detail);
  const similar = tpl.similar; // recommendations require their own endpoint (Phase 9)

  const titleLines = splitTitle(detail.title);
  const genresStr = detail.genres.map(humanize).join(', ') || '—';
  const yearStr = detail.releaseYear ? String(detail.releaseYear) : '—';
  const durationStr = formatDuration(detail);
  const director = crew.find((c) => c.role === 'режиссёр')?.name ?? tpl.director;

  return {
    ...tpl,
    id: detail.id,
    type: wantType,
    titleLines,
    amberSuffix: undefined,
    subtitle: detail.titleNative || tpl.subtitle,
    posterTitle: detail.title,
    year: yearStr,
    genres: genresStr,
    duration: durationStr,
    director,
    age: detail.ageRating || tpl.age,
    hdChips: tpl.hdChips,
    description: detail.synopsis || tpl.description,
    // Aside block still uses mock tech/awards until those fields land in catalog.
    avgRating: detail.averageRating ?? tpl.avgRating,
    // Cast / crew / gallery come from real backend data when present.
    cast: cast.length > 0 ? cast : tpl.cast,
    crew: crew.length > 0 ? crew : tpl.crew,
    gallery: gallery.length > 0 ? gallery : tpl.gallery,
    galleryTotal: gallery.length > 0 ? gallery.length : tpl.galleryTotal,
    // Similar is still mock — catalog-api needs a /similar endpoint first.
    similar,
  };
}

function mapCast(detail: CatalogTitleDetail): CastMember[] {
  // Only voice actors + actors — directors/composers go into crew.
  const palette = ['#8A3A2A', '#3c2a46', '#4a2418', '#C46B88', '#D8A85A', '#6E7BA3', '#7BA05B'];
  return detail.credits
    .filter((c) => c.role === 'voice' || c.role === 'actor')
    .slice(0, 6)
    .map((c, i) => ({
      id: `${c.name}-${i}`,
      role: c.characterName || 'в роли',
      name: c.name,
      quote: '', // editorial; fills later when catalog-api emits cast quotes
      phFrom: palette[i % palette.length],
      phTo: palette[(i + 3) % palette.length],
    }));
}

function mapCrew(detail: CatalogTitleDetail): CrewMember[] {
  const roleRu: Record<string, string> = {
    director: 'режиссёр',
    writer: 'сценарист',
    composer: 'композитор',
    producer: 'продюсер',
    studio: 'студия',
  };
  // The existing CastRow renders one row per role and uses the role
  // string as its React key, so we must emit at most ONE entry per role.
  // When upstream ships multiple directors we join names with a comma.
  const byRole = new Map<string, string[]>();
  for (const c of detail.credits) {
    const ru = roleRu[c.role];
    if (!ru) continue;
    const existing = byRole.get(ru) ?? [];
    if (!existing.includes(c.name)) existing.push(c.name);
    byRole.set(ru, existing);
  }
  const out: CrewMember[] = [];
  for (const [role, names] of byRole) {
    out.push({ role, name: names.slice(0, 3).join(', ') });
  }
  return out;
}

function mapGallery(detail: CatalogTitleDetail): GalleryTile[] {
  const palette = ['#8A3A2A', '#C46B88', '#D8A85A', '#6E7BA3', '#7BA05B'];
  return detail.images
    .filter((img) => img.kind === 'backdrop' || img.kind === 'screenshot')
    .slice(0, 6)
    .map((img, i) => ({
      id: `${detail.id}-img-${i}`,
      tag: img.kind === 'backdrop' ? 'фон' : 'кадр',
      bgFrom: palette[i % palette.length],
      bgTo: palette[(i + 2) % palette.length],
    }));
}

// Two-line display title. Split on a space near the middle so both lines
// look balanced — single-word titles stay as one line.
function splitTitle(title: string): [string, string?] {
  if (!title.includes(' ')) return [title, undefined];
  const words = title.split(' ');
  if (words.length === 1) return [title, undefined];
  const half = Math.ceil(words.length / 2);
  return [words.slice(0, half).join(' '), words.slice(half).join(' ')];
}

function formatDuration(detail: CatalogTitleDetail): string {
  if (detail.runtimeMinutes) {
    const h = Math.floor(detail.runtimeMinutes / 60);
    const m = detail.runtimeMinutes % 60;
    if (h === 0) return `${m} мин`;
    return m === 0 ? `${h} ч` : `${h} ч ${String(m).padStart(2, '0')} мин`;
  }
  if (detail.episodeCount) {
    return `${detail.episodeCount} эп.`;
  }
  return '—';
}

function humanize(slug: string): string {
  if (!slug) return slug;
  return slug
    .split('-')
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ');
}
