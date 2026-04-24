import { useEffect, useState } from 'react';
import { catalogApi, type CatalogTitleDetail } from '../data/api';

export interface TitleDetailState {
  detail: CatalogTitleDetail | null;
  loading: boolean;
  error: string | null;
  notFound: boolean;
}

/**
 * Detail page data. Empty id skips the fetch — useful while a route
 * param is still being resolved. 404 responses surface as notFound=true
 * so the UI can render its "не найдено" state distinctly from network
 * errors (which populate `error`).
 */
export function useCatalogTitle(id: string | undefined): TitleDetailState {
  const [state, setState] = useState<TitleDetailState>({ detail: null, loading: true, error: null, notFound: false });

  useEffect(() => {
    if (!id) {
      setState({ detail: null, loading: false, error: null, notFound: false });
      return;
    }
    const ctrl = new AbortController();
    setState({ detail: null, loading: true, error: null, notFound: false });
    catalogApi
      .title(id, ctrl.signal)
      .then((d) => setState({ detail: d, loading: false, error: null, notFound: false }))
      .catch((err: unknown) => {
        if (ctrl.signal.aborted) return;
        const msg = (err as Error).message;
        const notFound = msg.includes(' 404 ');
        setState({ detail: null, loading: false, error: notFound ? null : msg, notFound });
      });
    return () => ctrl.abort();
  }, [id]);

  return state;
}
