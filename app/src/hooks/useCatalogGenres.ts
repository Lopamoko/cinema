import { useEffect, useState } from 'react';
import { catalogApi, type CatalogGenre } from '../data/api';

export interface GenresState {
  genres: CatalogGenre[];
  loading: boolean;
  error: string | null;
}

/** Home chips + Search facets. One call on mount; aborts on unmount. */
export function useCatalogGenres(limit = 30): GenresState {
  const [state, setState] = useState<GenresState>({ genres: [], loading: true, error: null });

  useEffect(() => {
    const ctrl = new AbortController();
    catalogApi
      .genres({ limit }, ctrl.signal)
      .then((page) => setState({ genres: page.items, loading: false, error: null }))
      .catch((err: unknown) => {
        if (ctrl.signal.aborted) return;
        setState({ genres: [], loading: false, error: (err as Error).message });
      });
    return () => ctrl.abort();
  }, [limit]);

  return state;
}
