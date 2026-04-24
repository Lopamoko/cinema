/**
 * Thin fetch client for catalog-api.
 *
 * The shapes here mirror catalog-api's HTTP response envelopes exactly —
 * not the existing local mockData types. The Home page bridges the two
 * by mapping catalog.Title → PosterItem inline where it renders shelves.
 * Keeping the API shape canonical (rather than pretending mockData is)
 * means adding new fields later does not require a rewrite of this file.
 *
 * Base URL is controllable via VITE_CATALOG_API_URL so the same build
 * works against localhost during dev and a production gateway later.
 */

export interface CatalogTitle {
  id: string;
  kind: 'movie' | 'series' | 'anime';
  title: string;
  titleNative?: string;
  synopsis?: string;
  posterUrl?: string;
  backdropUrl?: string;
  releaseYear?: number;
  runtimeMinutes?: number;
  averageRating?: number;
  popularityScore: number;
  status?: string;
  ageRating?: string;
  episodeCount?: number;
  genres: string[];
}

export interface CatalogCredit {
  name: string;
  photoUrl?: string;
  role: string;
  characterName?: string;
}

export interface CatalogImage {
  kind: string;
  url: string;
}

export interface CatalogTitleDetail extends CatalogTitle {
  credits: CatalogCredit[];
  images: CatalogImage[];
}

export interface CatalogPage<T> {
  items: T[];
  estimatedTotal?: number;
}

export interface CatalogGenre {
  slug: string;
  label: string;
  titleCount: number;
}

const BASE_URL = (import.meta.env.VITE_CATALOG_API_URL as string | undefined) ?? 'http://localhost:8300';

async function get<T>(path: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { Accept: 'application/json' },
    signal,
  });
  if (!res.ok) {
    // Keep the error message terse but informative; callers format.
    throw new Error(`catalog-api ${res.status} ${res.statusText} — ${path}`);
  }
  return (await res.json()) as T;
}

/**
 * Adapts a CatalogTitle into the PosterItem shape the existing Home-page
 * card expects. Lets us slot real data into the mock-driven UI without
 * rewriting the card component. Any missing upstream field becomes a
 * sensible default — the card renders em-dash where appropriate.
 */
export function titleToPosterItem(t: CatalogTitle): import('./mockData').PosterItem {
  const genres = t.genres.length > 0 ? t.genres : [];
  const primaryGenre = genres[0] ?? t.kind;
  // Human-friendly kind label for the subtitle line.
  const kindRu = t.kind === 'anime' ? 'аниме' : t.kind === 'series' ? 'сериал' : 'фильм';
  return {
    id: t.id,
    title: t.title,
    tag: t.kind === 'anime' ? 'anime' : primaryGenre,
    age: t.ageRating || '—',
    rating: t.averageRating != null ? t.averageRating.toFixed(1) : '—',
    year: t.releaseYear ?? 0,
    genres: genres.map(capitalize),
    duration: t.runtimeMinutes ? formatDuration(t.runtimeMinutes) : (t.episodeCount ? `${t.episodeCount} эп.` : '—'),
    sub: `${t.releaseYear ?? '—'} · ${kindRu}`,
    // Poster URL is encoded into bgFrom — a real image layer is a follow-up;
    // for now the coloured placeholder the card uses honors this field.
    bgFrom: t.posterUrl || fallbackColor(t.id),
  };
}

function formatDuration(minutes: number): string {
  if (minutes < 60) return `${minutes} мин`;
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return m === 0 ? `${h} ч` : `${h} ч ${String(m).padStart(2, '0')}`;
}

function capitalize(s: string): string {
  if (!s) return s;
  return s[0].toUpperCase() + s.slice(1).replace(/-/g, ' ');
}

// Stable pseudo-random palette selection — same id always gets the same
// colour so re-renders don't shuffle the shelf. Small curated palette
// aligned with the design system's warm-autumn tones.
function fallbackColor(id: string): string {
  const palette = ['#8A3A2A', '#3c2a46', '#4a2418', '#C46B88', '#D8A85A', '#6E7BA3', '#7BA05B'];
  let hash = 0;
  for (const ch of id) hash = (hash * 31 + ch.charCodeAt(0)) >>> 0;
  return palette[hash % palette.length];
}

export const catalogApi = {
  /**
   * Featured titles for the Home hero + shelves. `kind` narrows to a
   * single kind (anime/series/movie); empty returns the cross-kind mix.
   */
  featured(params: { kind?: CatalogTitle['kind']; limit?: number } = {}, signal?: AbortSignal) {
    const q = new URLSearchParams();
    if (params.kind) q.set('kind', params.kind);
    if (params.limit) q.set('limit', String(params.limit));
    return get<CatalogPage<CatalogTitle>>(`/v1/catalog/featured?${q}`, signal);
  },

  /**
   * Full-text search with optional filters. Hits Meilisearch-backed
   * catalog-api endpoint; results are hydrated server-side from PG.
   */
  search(
    params: { q?: string; kind?: CatalogTitle['kind']; year?: number; genres?: string[]; limit?: number; offset?: number } = {},
    signal?: AbortSignal,
  ) {
    const q = new URLSearchParams();
    if (params.q) q.set('q', params.q);
    if (params.kind) q.set('kind', params.kind);
    if (params.year != null) q.set('year', String(params.year));
    if (params.limit != null) q.set('limit', String(params.limit));
    if (params.offset != null) q.set('offset', String(params.offset));
    for (const g of params.genres ?? []) q.append('genre', g);
    return get<CatalogPage<CatalogTitle>>(`/v1/catalog/search?${q}`, signal);
  },

  /** Detail page payload: the title plus credits + image gallery. */
  title(id: string, signal?: AbortSignal) {
    return get<CatalogTitleDetail>(`/v1/catalog/titles/${id}`, signal);
  },

  /** Genre list for Home chips + Search facets. Ordered by title count desc. */
  genres(params: { limit?: number } = {}, signal?: AbortSignal) {
    const q = new URLSearchParams();
    if (params.limit) q.set('limit', String(params.limit));
    return get<CatalogPage<CatalogGenre>>(`/v1/catalog/genres?${q}`, signal);
  },
};
