import { useState } from 'react';
import type { GenreShare, StatsPeriod } from '../profileData';
import { GENRES, STATS_PERIODS } from '../profileData';
import s from '../Profile.module.css';

export function Stats({
  periods = STATS_PERIODS,
  genres = GENRES,
}: {
  periods?: Record<StatsPeriod['id'], StatsPeriod>;
  genres?: GenreShare[];
}) {
  const [period, setPeriod] = useState<StatsPeriod['id']>('week');
  const current = periods[period];
  const bars = current.bars;
  const maxBar = Math.max(...bars);
  const peakIdx = bars.indexOf(maxBar);

  return (
    <section className={`${s.item} ${s.iStats}`}>
      <div className={s.stHead}>
        <h3>Смотрелось</h3>
        <div className={s.stSeg} role="tablist" aria-label="Период">
          {(['week', 'month', 'year'] as const).map((p) => (
            <button
              key={p}
              type="button"
              role="tab"
              aria-selected={period === p}
              className={period === p ? s.on : ''}
              onClick={() => setPeriod(p)}
            >
              {periods[p].label}
            </button>
          ))}
        </div>
      </div>

      <div className={s.stRow}>
        <div className={s.stLeft}>
          <div className={s.stHours}>
            {current.hours}
            <span className={s.unit}>ч</span>
          </div>
          <div className={`${s.stDelta} ${current.deltaUp ? '' : s.down}`}>
            {current.deltaUp ? '↑' : '↓'} {current.delta}
          </div>
          <div className={s.stKv}>
            <div className={s.r}><span>фильмов</span><b>{current.films}</b></div>
            <div className={s.r}><span>эпизодов</span><b>{current.episodes}</b></div>
            <div className={s.r}><span>любимый день</span><b>{current.favDay}</b></div>
            <div className={s.r}><span>подряд дней</span><b>{current.streak} 🔥</b></div>
          </div>
        </div>
        <div className={s.stChart}>
          {bars.map((v, i) => {
            const label = current.barLabels[i];
            const showLabel =
              period !== 'month' || (typeof label === 'number' && label % 5 === 0);
            return (
              <div
                key={i}
                className={`${s.stBar} ${i === peakIdx ? s.peak : ''}`}
                style={{ height: `${(v / maxBar) * 100}%` }}
                data-d={showLabel ? String(label) : ''}
              >
                {i === peakIdx && <span className={s.v}>{v}ч</span>}
              </div>
            );
          })}
        </div>
      </div>

      <div className={s.stGenres}>
        {genres.map((g) => (
          <span
            key={g.label}
            style={{ flex: g.pct, background: g.color, display: 'block' }}
          />
        ))}
      </div>
      <div className={s.stGenresL}>
        {genres.map((g) => (
          <span key={g.label}>
            <i className={s.chipSw} style={{ background: g.color }} />
            {g.label} {g.pct}%
          </span>
        ))}
      </div>
    </section>
  );
}
