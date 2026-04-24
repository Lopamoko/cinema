import { useState, type CSSProperties } from 'react';
import { useNavigate } from 'react-router-dom';
import { Icon } from '../../../components/icons/Icon';
import type { DetailData } from '../../../data/detailData';
import s from '../Detail.module.css';

const DUST = [
  { left: '8%', delay: '0s' },
  { left: '18%', delay: '3.1s' },
  { left: '27%', delay: '6.2s' },
  { left: '38%', delay: '9.5s' },
  { left: '49%', delay: '2.4s' },
  { left: '60%', delay: '5.8s' },
  { left: '71%', delay: '11.3s' },
  { left: '82%', delay: '7.4s' },
  { left: '93%', delay: '4.2s' },
];

export function DetailHero({ data }: { data: DetailData }) {
  const nav = useNavigate();
  const [trailerMuted, setTrailerMuted] = useState(true);
  const [trailerPaused, setTrailerPaused] = useState(false);
  const openPlayer = () => nav(`/watch/${data.id}`);

  const posterStyle = {
    '--poster-from': '#8A3A2A',
    '--poster-mid': '#4a2418',
  } as CSSProperties;

  const [line1, line2] = data.titleLines;

  return (
    <section className={s.hero}>
      <div className={s.heroBg} aria-hidden="true" />
      <div className={s.dust} aria-hidden="true">
        {DUST.map((d, i) => (
          <i key={i} style={{ left: d.left, animationDelay: d.delay }} />
        ))}
      </div>

      <div className={s.trailerCtrl}>
        <div className={s.tChip}>
          <span className={s.live} />
          трейлер · {trailerMuted ? 'muted' : 'live'}
        </div>
        <button
          type="button"
          className={s.tBtn}
          onClick={() => setTrailerMuted((m) => !m)}
          aria-label={trailerMuted ? 'Включить звук' : 'Отключить звук'}
          title="Звук"
        >
          <Icon name={trailerMuted ? 'mute' : 'volume'} size={16} />
        </button>
        <button
          type="button"
          className={s.tBtn}
          onClick={() => setTrailerPaused((p) => !p)}
          aria-label={trailerPaused ? 'Продолжить' : 'Пауза'}
          title={trailerPaused ? 'Продолжить' : 'Пауза'}
        >
          <Icon name={trailerPaused ? 'play' : 'pause'} size={16} />
        </button>
      </div>

      <div className={s.heroInner}>
        <div className={s.poster} style={posterStyle}>
          <span className={s.posterKicker}>только на Mika Watch</span>
          <span className={s.posterTitle}>{data.posterTitle}</span>
        </div>

        <div className={s.heroRight}>
          <div className={s.hMeta}>
            <span className={s.d} />
            <span>{data.editorialLine}</span>
          </div>

          <h1 className={s.hTitle}>
            {line1}
            {line2 ? (
              <>
                <br />
                {line2}
              </>
            ) : null}
            {data.amberSuffix && (
              <>
                {data.type === 'movie' ? <span className={s.amber}>{data.amberSuffix}</span> : null}
                {data.type === 'series' ? (
                  <>
                    {' '}
                    <span className={s.amber}>{data.amberSuffix}</span>
                  </>
                ) : null}
              </>
            )}
            {data.subtitle && <span className={s.seriesSub}>{data.subtitle}</span>}
          </h1>

          <div className={s.hLine}>
            <span>{data.year}</span>
            <span className={s.d} />
            <b>{data.genres}</b>
            <span className={s.d} />
            <span>{data.duration}</span>
            <span className={s.d} />
            <span>
              реж. <b>{data.director}</b>
            </span>
            <span className={s.age}>{data.age}</span>
            {data.hdChips.map((c) => (
              <span key={c} className={s.hdPill}>
                {c}
              </span>
            ))}
          </div>

          <p
            className={s.hDesc}
            dangerouslySetInnerHTML={{ __html: data.description }}
          />

          <div className={s.hActions}>
            <button
              type="button"
              className={`${s.btn} ${s.btnPrimary}`}
              onClick={openPlayer}
            >
              <Icon name="play" size={20} />
              <span>{data.ctaLabel}</span>
              {data.ctaMini && <span className={s.mini}>{data.ctaMini}</span>}
            </button>
            <button type="button" className={`${s.btn} ${s.btnGhost}`}>
              <Icon name="plus" size={18} /> В список
            </button>
            <button
              type="button"
              className={`${s.btn} ${s.btnGhost} ${s.btnIcon}`}
              aria-label="Трейлер"
              title="Трейлер"
            >
              <Icon name="film" size={18} />
            </button>
            <button
              type="button"
              className={`${s.btn} ${s.btnGhost} ${s.btnIcon}`}
              aria-label="Поделиться"
              title="Поделиться"
            >
              <Icon name="arrowR" size={18} />
            </button>
            <button
              type="button"
              className={`${s.btn} ${s.btnGhost} ${s.btnIcon}`}
              aria-label="Скачать"
              title="Скачать"
            >
              <Icon name="download" size={18} />
            </button>
          </div>

          {data.resume && (
            <button type="button" className={s.resumeFrame} onClick={openPlayer}>
              <div className={s.rfThumb}>
                <Icon name="play" size={16} className={s.rfi} />
                <div className={s.rfb}>
                  <i style={{ width: `${data.resume.progress}%` }} />
                </div>
              </div>
              <div className={s.rfTxt}>
                <span className={s.k}>{data.resume.kicker}</span>
                <span className={s.v}>{data.resume.value}</span>
              </div>
            </button>
          )}
        </div>
      </div>
    </section>
  );
}
