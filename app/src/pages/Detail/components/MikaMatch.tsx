import { useEffect, useState } from 'react';
import { Mika } from '../../../components/mika/Mika';
import s from '../Detail.module.css';

const CIRCUMFERENCE = 2 * Math.PI * 42; // r=42 → ~263.89

export function MikaMatch({
  quote,
  why,
  matchPct,
}: {
  quote: string;
  why: string;
  matchPct: number;
}) {
  // Animate the ring from 0 to matchPct on mount
  const [animatedPct, setAnimatedPct] = useState(0);
  useEffect(() => {
    const r = requestAnimationFrame(() => setAnimatedPct(matchPct));
    return () => cancelAnimationFrame(r);
  }, [matchPct]);

  const offset = CIRCUMFERENCE * (1 - animatedPct / 100);

  return (
    <section className={s.block}>
      <div className={s.mikaMatch}>
        <div className={s.mmMika}>
          <Mika state="watching" size="lg" />
        </div>
        <div className={s.mmTxt}>
          <div className={s.k}>мика тебе советует</div>
          <div
            className={s.q}
            dangerouslySetInnerHTML={{ __html: quote }}
          />
          <div className={s.sub}>
            <b>Почему:</b> {why}
          </div>
        </div>
        <div className={s.mmScore}>
          <div className={s.ring}>
            <svg width="92" height="92">
              <defs>
                <linearGradient id="mmGrad" x1="0" y1="0" x2="1" y2="1">
                  <stop offset="0%" stopColor="#F0B168" />
                  <stop offset="100%" stopColor="#C86414" />
                </linearGradient>
              </defs>
              <circle className={s.track} cx="46" cy="46" r="42" />
              <circle
                className={s.pct}
                cx="46"
                cy="46"
                r="42"
                strokeDasharray={CIRCUMFERENCE}
                strokeDashoffset={offset}
              />
            </svg>
            <div className={s.val}>
              {matchPct}
              <span className={s.sm}>%</span>
            </div>
          </div>
          <div className={s.cap}>совпадение</div>
        </div>
      </div>
    </section>
  );
}
