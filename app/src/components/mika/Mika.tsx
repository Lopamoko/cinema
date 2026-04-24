import { useEffect, useRef, useState } from 'react';
import s from './Mika.module.css';

export type MikaState = 'idle' | 'wave' | 'watching' | 'eating' | 'sleeping' | 'excited' | 'sad';
export type MikaSize = 'sm' | 'md' | 'lg' | 'xl';

export interface MikaProps {
  state?: MikaState;
  size?: MikaSize;
  className?: string;
  ariaLabel?: string;
}

export function Mika({ state = 'idle', size = 'md', className, ariaLabel = 'Мика' }: MikaProps) {
  const ref = useRef<HTMLDivElement | null>(null);
  const [blinking, setBlinking] = useState(false);

  useEffect(() => {
    if (typeof window === 'undefined') return;
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduced) return;

    let cancelled = false;
    let timeout: ReturnType<typeof setTimeout>;

    const blink = () => {
      if (cancelled) return;
      setBlinking(true);
      timeout = setTimeout(() => setBlinking(false), 140);
      const next = 2200 + Math.random() * 3800;
      timeout = setTimeout(() => {
        if (cancelled) return;
        // occasional double-blink
        if (Math.random() < 0.22) {
          setBlinking(true);
          setTimeout(() => {
            setBlinking(false);
            setTimeout(() => {
              setBlinking(true);
              setTimeout(() => setBlinking(false), 130);
            }, 140);
          }, 130);
        }
        blink();
      }, next);
    };

    timeout = setTimeout(blink, 1500 + Math.random() * 1500);
    return () => {
      cancelled = true;
      clearTimeout(timeout);
    };
  }, []);

  // Dual class: hashed `s.mika` for styling, global `mika` as a stable hook
  // that parent containers (nav, shelves, mika-float) can target for per-context sizing.
  const classes = ['mika', s.mika, s[`size-${size}`], blinking ? 'blinking' : '', className]
    .filter(Boolean)
    .join(' ');

  return (
    <div
      ref={ref}
      className={classes}
      data-state={state}
      data-blinking={blinking ? 'true' : undefined}
      role="img"
      aria-label={ariaLabel}
    >
      <svg viewBox="0 0 200 220" xmlns="http://www.w3.org/2000/svg" className={s.svg} aria-hidden="true">
        <defs>
          <linearGradient id="mika-body" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#F0B168" />
            <stop offset="55%" stopColor="#DE7A22" />
            <stop offset="100%" stopColor="#A64E0D" />
          </linearGradient>
          <linearGradient id="mika-belly" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#FBE9CE" />
            <stop offset="100%" stopColor="#EED1A8" />
          </linearGradient>
          <radialGradient id="mika-cheek" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stopColor="#F28A5A" stopOpacity="0.85" />
            <stop offset="100%" stopColor="#F28A5A" stopOpacity="0" />
          </radialGradient>
        </defs>

        <ellipse className={s.shadow} cx="100" cy="205" rx="54" ry="6" fill="#000" opacity="0.35" />

        <g className={s.bodyGroup}>
          <g className={s.tail}>
            <path d="M 160 145 Q 185 135 180 115 Q 170 125 158 135 Z" fill="#B8864A" />
            <path d="M 162 146 Q 182 138 178 120" fill="none" stroke="#7E5A2D" strokeWidth="2.5" strokeLinecap="round" />
          </g>

          <g>
            <ellipse cx="78" cy="195" rx="15" ry="9" fill="#7E3808" />
            <ellipse cx="122" cy="195" rx="15" ry="9" fill="#7E3808" />
          </g>

          <path
            d="M 40 130 C 40 100, 55 80, 100 80 C 145 80, 160 100, 160 130 C 160 175, 140 195, 100 195 C 60 195, 40 175, 40 130 Z"
            fill="url(#mika-body)"
          />
          <path
            d="M 72 135 C 72 118, 82 108, 100 108 C 118 108, 128 118, 128 135 C 128 162, 118 178, 100 178 C 82 178, 72 162, 72 135 Z"
            fill="url(#mika-belly)"
            opacity="0.95"
          />

          <g className={s.armL}>
            <path d="M 52 128 Q 38 148 42 168 Q 48 172 56 168 Q 58 150 66 138 Z" fill="#A64E0D" />
            <circle cx="46" cy="170" r="10" fill="#DE7A22" />
          </g>

          <g className={s.armR}>
            <path d="M 148 128 Q 162 148 158 168 Q 152 172 144 168 Q 142 150 134 138 Z" fill="#A64E0D" />
            <circle cx="154" cy="170" r="10" fill="#DE7A22" />

            <g className={s.popcorn} transform="translate(134 148)">
              <path d="M 0 8 L 4 36 Q 5 40 9 40 L 27 40 Q 31 40 32 36 L 36 8 Z" fill="#D45A3C" />
              <path d="M 0 8 L 36 8 L 32 4 L 4 4 Z" fill="#F7EFE4" />
              <path d="M 10 10 L 12 38 M 18 10 L 18 38 M 26 10 L 24 38" stroke="#F7EFE4" strokeWidth="1.5" opacity="0.4" />
              <circle cx="10" cy="4" r="4" fill="#FBE9CE" />
              <circle cx="18" cy="0" r="4.5" fill="#F6CE97" />
              <circle cx="26" cy="3" r="4" fill="#FBE9CE" />
              <circle cx="14" cy="-2" r="3" fill="#F6CE97" />
              <circle cx="22" cy="-3" r="3.5" fill="#FBE9CE" />
            </g>

            <g className={s.reel} transform="translate(138 155)">
              <circle r="14" fill="#17100B" stroke="#F7EFE4" strokeWidth="2" />
              <circle r="4" fill="#F7EFE4" />
              <circle cx="0" cy="-8" r="2" fill="#F7EFE4" />
              <circle cx="7" cy="4" r="2" fill="#F7EFE4" />
              <circle cx="-7" cy="4" r="2" fill="#F7EFE4" />
            </g>
          </g>

          <g>
            <path d="M 62 82 Q 55 68 68 66 Q 78 74 78 84 Z" fill="#A64E0D" />
            <path d="M 138 82 Q 145 68 132 66 Q 122 74 122 84 Z" fill="#A64E0D" />
          </g>

          <ellipse className={s.cheek} cx="72" cy="128" rx="10" ry="7" fill="url(#mika-cheek)" />
          <ellipse className={s.cheek} cx="128" cy="128" rx="10" ry="7" fill="url(#mika-cheek)" />

          <g>
            <rect x="76" y="100" width="22" height="26" rx="7" ry="9" fill="#17100B" />
            <circle className={s.pupil} cx="89" cy="115" r="5" fill="#FBE9CE" />
            <circle className={s.shine} cx="91" cy="113" r="1.8" fill="#fff" />
            <rect className={s.lid} x="76" y="100" width="22" height={blinking ? 26 : 0} rx="7" ry="9" fill="#C86414" />
          </g>
          <g>
            <rect x="102" y="100" width="22" height="26" rx="7" ry="9" fill="#17100B" />
            <circle className={s.pupil} cx="115" cy="115" r="5" fill="#FBE9CE" />
            <circle className={s.shine} cx="117" cy="113" r="1.8" fill="#fff" />
            <rect className={s.lid} x="102" y="100" width="22" height={blinking ? 26 : 0} rx="7" ry="9" fill="#C86414" />
          </g>

          <g>
            <path
              className={s.smile}
              d={
                state === 'sleeping'
                  ? 'M 92 150 Q 100 148 108 150'
                  : state === 'eating'
                    ? 'M 90 148 Q 100 142 110 148'
                    : 'M 92 148 Q 100 156 108 148'
              }
              fill="none"
              stroke="#17100B"
              strokeWidth="3"
              strokeLinecap="round"
            />
            <ellipse className={s.oMouth} cx="100" cy="152" rx="5" ry="6" fill="#17100B" />
          </g>

          <g className={s.zzz}>
            <text x="150" y="88" fontFamily="Recoleta, serif" fontSize="18" fontWeight="600" fill="#C9B6A0">z</text>
            <text x="160" y="72" fontFamily="Recoleta, serif" fontSize="22" fontWeight="600" fill="#C9B6A0">Z</text>
            <text x="174" y="52" fontFamily="Recoleta, serif" fontSize="28" fontWeight="600" fill="#C9B6A0">Z</text>
          </g>
        </g>
      </svg>
    </div>
  );
}
