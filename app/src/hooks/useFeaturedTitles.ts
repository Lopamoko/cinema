import { useEffect, useState } from 'react';
import { catalogApi, type CatalogTitle } from '../data/api';

export interface FeaturedTitlesState {
  titles: CatalogTitle[];
  loading: boolean;
  error: string | null;
}

/**
 * Fetches top titles from catalog-api for Home-page shelves. Aborts on
 * unmount so fast route switches don't cause stray state updates. `kind`
 * narrows to anime/series/movie; undefined returns the cross-kind mix.
 */
export function useFeaturedTitles(params: { kind?: CatalogTitle['kind']; limit?: number } = {}): FeaturedTitlesState {
  const [state, setState] = useState<FeaturedTitlesState>({ titles: [], loading: true, error: null });

  useEffect(() => {
    const ctrl = new AbortController();
    setState((s) => ({ ...s, loading: true, error: null }));
    catalogApi
      .featured(params, ctrl.signal)
      .then((page) => {
        setState({ titles: page.items, loading: false, error: null });
      })
      .catch((err: unknown) => {
        if (ctrl.signal.aborted) return;
        setState({ titles: [], loading: false, error: (err as Error).message });
      });
    return () => ctrl.abort();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params.kind, params.limit]);

  return state;
}
