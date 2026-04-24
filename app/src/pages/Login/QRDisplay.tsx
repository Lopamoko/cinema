import { useMemo } from 'react';
import s from './Login.module.css';

/** Deterministic pseudo-QR grid — decorative but stable seed. */
function buildGrid(seed: string, n = 17): boolean[][] {
  let x = 0;
  for (let i = 0; i < seed.length; i++) x = (x * 31 + seed.charCodeAt(i)) >>> 0;
  const rng = () => {
    x = (x * 1664525 + 1013904223) >>> 0;
    return x / 0xffffffff;
  };
  const out: boolean[][] = [];
  for (let y = 0; y < n; y++) {
    const row: boolean[] = [];
    for (let xi = 0; xi < n; xi++) {
      const corner = (xi < 4 && y < 4) || (xi > n - 5 && y < 4) || (xi < 4 && y > n - 5);
      const centre = xi >= 7 && xi <= 9 && y >= 7 && y <= 9;
      const on = !(corner || centre || rng() > 0.55);
      row.push(on);
    }
    out.push(row);
  }
  return out;
}

export function QRDisplay({ seed = 'MIKA-WATCH-AUTH-2026-WARM' }: { seed?: string }) {
  const grid = useMemo(() => buildGrid(seed), [seed]);
  return (
    <div className={s.qrFrame} aria-label="QR-код для входа">
      <div className={s.qrGrid}>
        {grid.map((row, y) =>
          row.map((on, xi) => <div key={`${y}-${xi}`} className={on ? '' : s.off} />)
        )}
      </div>
      <div className={`${s.qrCorner} ${s.qrCornerTL}`} />
      <div className={`${s.qrCorner} ${s.qrCornerTR}`} />
      <div className={`${s.qrCorner} ${s.qrCornerBL}`} />
      <div className={s.qrCenterLogo} />
      <div className={s.qrScan} />
    </div>
  );
}
