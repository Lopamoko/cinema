import { useEffect, useState } from 'react';

/**
 * Simulates an API-fetch loading delay.
 * Returns `true` for `duration` ms after mount, then `false`.
 * Until we have a real backend, gives skeletons something real to do.
 *
 * Add `?skeleton` to the URL to stay in skeleton mode forever (for design review / dev).
 */
export function useFakeLoading(duration = 1500): boolean {
  const forceSkeleton =
    typeof window !== 'undefined' && new URLSearchParams(window.location.search).has('skeleton');
  const [loading, setLoading] = useState<boolean>(() => {
    if (forceSkeleton) return true;
    return duration > 0;
  });

  useEffect(() => {
    if (forceSkeleton) return;
    if (duration <= 0) {
      setLoading(false);
      return;
    }
    const t = setTimeout(() => setLoading(false), duration);
    return () => clearTimeout(t);
  }, [duration, forceSkeleton]);

  return loading;
}
