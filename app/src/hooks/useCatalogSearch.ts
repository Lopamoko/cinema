import { useEffect, useState } from 'react';
import { catalogApi, type CatalogTitle } from '../data/api';

export interface SearchState {
  items: CatalogTitle[];
  loading: boolean;
  error: string | null;
  estimatedTotal: number;
}

/**
 * Debounced catalog search. An empty query returns an empty list
 * immediately (no backend call) so the Spotlight can fall back to
 * suggestions / moods without extra branching.
 *
 * Debounce is 200ms — fast enough to feel instant, slow enough to
 * batch rapid keystrokes into a single request.
 */
export function useCatalogSearch(query: string, limit = 20): SearchState {
  const [state, setState] = useState<SearchState>({ items: [], loading: false, error: null, estimatedTotal: 0 });

  useEffect(() => {
    const q = query.trim();
    if (!q) {
      setState({ items: [], loading: false, error: null, estimatedTotal: 0 });
      return;
    }

    const ctrl = new AbortController();
    setState((s) => ({ ...s, loading: true, error: null }));

    const t = setTimeout(() => {
      catalogApi
        .search({ q, limit }, ctrl.signal)
        .then((page) =>
          setState({
            items: page.items,
            loading: false,
            error: null,
            estimatedTotal: page.estimatedTotal ?? page.items.length,
          }),
        )
        .catch((err: unknown) => {
          if (ctrl.signal.aborted) return;
          setState({ items: [], loading: false, error: (err as Error).message, estimatedTotal: 0 });
        });
    }, 200);

    return () => {
      ctrl.abort();
      clearTimeout(t);
    };
  }, [query, limit]);

  return state;
}
