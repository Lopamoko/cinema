import { useState } from 'react';
import { Icon } from '../../../components/icons/Icon';
import type { TimelineFrame } from '../profileData';
import { TIMELINE_STATS } from '../profileData';
import s from '../Profile.module.css';

export function FilmTimeline({ frames, year = 2025 }: { frames: TimelineFrame[]; year?: number }) {
  const [currentYear, setCurrentYear] = useState(year);

  return (
    <section className={`${s.item} ${s.iFilm}`}>
      <div className={s.filmWrap}>
        <div className={s.filmHead}>
          <h3>Плёнка года</h3>
          <div className={s.cap}>нелинейная карта твоего {currentYear}</div>
          <div className={s.yearSeg}>
            <button
              type="button"
              onClick={() => setCurrentYear((y) => y - 1)}
              aria-label="Предыдущий год"
            >
              <Icon name="arrowL" size={14} />
            </button>
            <b>{currentYear}</b>
            <button
              type="button"
              onClick={() => setCurrentYear((y) => y + 1)}
              aria-label="Следующий год"
            >
              <Icon name="arrowR" size={14} />
            </button>
          </div>
        </div>

        <div className={s.filmStrip}>
          <div className={s.filmTrack}>
            {frames.map((f) => (
              <TimelineFrameView key={f.id} frame={f} />
            ))}
          </div>
        </div>

        <div className={s.filmFoot}>
          <span>
            <span className={s.k}>{TIMELINE_STATS.frames}</span> кадра в этом году
          </span>
          <span>
            <span className={s.k}>{TIMELINE_STATS.rewatches}</span> повторных просмотра
          </span>
          <span>
            <span className={s.k}>{TIMELINE_STATS.milestones}</span> вехи ·{' '}
            <span style={{ color: 'var(--c-accent-200)' }}>
              {TIMELINE_STATS.mikaMilestones} от Мики
            </span>
          </span>
          <div className={s.act}>
            <button type="button" className={s.btn}>скачать как постер</button>
            <button type="button" className={`${s.btn} ${s.btnPrimary}`}>
              поделиться годом
            </button>
          </div>
        </div>
      </div>
    </section>
  );
}

function TimelineFrameView({ frame }: { frame: TimelineFrame }) {
  if (frame.kind === 'small') {
    return (
      <div className={`${s.frame} ${s.small}`}>
        <div className={s.poster} style={{ background: frame.bg }} />
      </div>
    );
  }
  if (frame.kind === 'frame') {
    return (
      <div className={s.frame}>
        <div className={s.poster} style={{ background: frame.bg }}>
          <div className={s.tt}>{frame.title}</div>
        </div>
        <div className={s.lbl}>{frame.month}</div>
      </div>
    );
  }
  if (frame.kind === 'milestone') {
    return (
      <div className={`${s.frame} ${s.milestone} ${frame.tiltEnd ? s.milestoneEnd : ''}`}>
        <div className={s.poster} style={{ background: frame.bg }}>
          <div className={s.tt}>{frame.title}</div>
        </div>
        <div className={s.mLabel}>
          {frame.label}
          <small>{frame.sub}</small>
        </div>
      </div>
    );
  }
  // mika bubble
  return (
    <div className={`${s.frame} ${s.mika}`}>
      <div className={s.bubble}>
        <b>{frame.period}</b> {frame.body}
      </div>
    </div>
  );
}
