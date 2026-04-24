import type { EmblemKind } from '../profileData';

export function Emblem({ kind, size = 56 }: { kind: EmblemKind; size?: number }) {
  const common = { width: size, height: size, viewBox: '0 0 64 64' as const };

  switch (kind) {
    case 'marathon':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#C86414" stroke="#FBE9CE" strokeWidth="2" />
          <path d="M20 32 L28 40 L46 22" stroke="#FBE9CE" strokeWidth="4" fill="none" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      );
    case 'owl':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#6E7BA3" />
          <circle cx="24" cy="30" r="8" fill="#17100B" />
          <circle cx="40" cy="30" r="8" fill="#17100B" />
          <circle cx="24" cy="30" r="3" fill="#FBE9CE" />
          <circle cx="40" cy="30" r="3" fill="#FBE9CE" />
          <path d="M28 42 l4 4 l4-4" fill="#B8864A" />
        </svg>
      );
    case 'heart':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#A94C3A" />
          <path
            d="M32 48 s-12-8-12-18 a6 6 0 0 1 12-2 a6 6 0 0 1 12 2 c0 10 -12 18 -12 18z"
            fill="#FBE9CE"
          />
        </svg>
      );
    case 'mika':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#DE7A22" />
          <rect x="22" y="26" width="7" height="9" rx="2" fill="#17100B" />
          <rect x="35" y="26" width="7" height="9" rx="2" fill="#17100B" />
          <circle cx="25.5" cy="30.5" r="1.5" fill="#FBE9CE" />
          <circle cx="38.5" cy="30.5" r="1.5" fill="#FBE9CE" />
          <path d="M26 42 Q32 46 38 42" stroke="#17100B" strokeWidth="2" fill="none" strokeLinecap="round" />
        </svg>
      );
    case 'toon':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#D8A85A" />
          <path d="M20 26 Q32 18 44 26" stroke="#17100B" strokeWidth="2.5" fill="none" strokeLinecap="round" />
          <circle cx="24" cy="32" r="2.5" fill="#17100B" />
          <circle cx="40" cy="32" r="2.5" fill="#17100B" />
          <path d="M24 42 Q32 48 40 42" stroke="#17100B" strokeWidth="2" fill="none" strokeLinecap="round" />
        </svg>
      );
    case 'director':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#17100B" stroke="#FBE9CE" strokeWidth="2" />
          <path d="M14 24 l36 0 l-6 12 l-24 0 z" fill="#FBE9CE" />
          <circle cx="20" cy="44" r="3" fill="#FBE9CE" />
          <circle cx="44" cy="44" r="3" fill="#FBE9CE" />
        </svg>
      );
    case 'sakura':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#C46B88" />
          {[0, 72, 144, 216, 288].map((a) => (
            <ellipse
              key={a}
              cx="32"
              cy="22"
              rx="5"
              ry="8"
              fill="#FBE9CE"
              transform={`rotate(${a} 32 32)`}
            />
          ))}
          <circle cx="32" cy="32" r="3" fill="#E4B24A" />
        </svg>
      );
    case 'pop':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#7BA05B" />
          <path d="M20 22 l24 0 l-3 24 l-18 0 z" fill="#FBE9CE" />
          <path d="M20 22 l24 0 l-2 -4 l-20 0 z" fill="#D45A3C" />
          <path d="M26 22 v24 M32 22 v24 M38 22 v24" stroke="#D45A3C" strokeWidth="1" opacity="0.4" />
        </svg>
      );
    case 'moon':
      return (
        <svg {...common}>
          <circle cx="32" cy="32" r="26" fill="#2A2E44" />
          <path d="M40 18 a16 16 0 1 0 0 28 a12 12 0 1 1 0 -28z" fill="#FBE9CE" />
          <circle cx="18" cy="20" r="1" fill="#FBE9CE" />
          <circle cx="48" cy="48" r="1" fill="#FBE9CE" />
        </svg>
      );
  }
}
