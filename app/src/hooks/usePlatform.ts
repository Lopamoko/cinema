import { useEffect, useState } from 'react';

export type Platform = 'phone' | 'tablet' | 'laptop' | 'desktop' | 'tv';

const BP = {
  phone: 640,
  tablet: 1024,
  laptop: 1440,
  desktop: 1920,
};

function detectTV(): boolean {
  if (typeof navigator === 'undefined') return false;
  const ua = navigator.userAgent.toLowerCase();
  return /smart-tv|smarttv|tizen|web0s|webos|netcast|viera|bravia|hbbtv/.test(ua);
}

function detectPlatform(width: number, isTV: boolean): Platform {
  if (isTV) return 'tv';
  if (width < BP.phone) return 'phone';
  if (width < BP.tablet) return 'tablet';
  if (width < BP.laptop) return 'laptop';
  if (width < BP.desktop) return 'desktop';
  return 'tv';
}

/**
 * Reactive platform detection. Also writes data-platform on <html>
 * so CSS can respond (e.g. bigger focus rings for TV).
 */
export function usePlatform(): Platform {
  const [platform, setPlatform] = useState<Platform>(() => {
    if (typeof window === 'undefined') return 'desktop';
    return detectPlatform(window.innerWidth, detectTV());
  });

  useEffect(() => {
    const isTV = detectTV();
    const update = () => setPlatform(detectPlatform(window.innerWidth, isTV));
    update();
    window.addEventListener('resize', update);
    return () => window.removeEventListener('resize', update);
  }, []);

  useEffect(() => {
    document.documentElement.dataset.platform = platform;
  }, [platform]);

  return platform;
}
