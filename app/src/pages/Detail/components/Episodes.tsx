import { useState, type CSSProperties } from 'react';
import { useNavigate } from 'react-router-dom';
import { Icon } from '../../../components/icons/Icon';
import type { Episode } from '../../../data/detailData';
import s from '../Detail.module.css';

export interface EpisodesProps {
  seasons: { id: string; label: string; current?: boolean }[];
  episodes: Episode[];
}

function padNum(n: number): string {
  return n < 10 ? `0${n}` : String(n);
}

export function Episodes({ seasons, episodes }: EpisodesProps) {
  const initial = seasons.find((s) => s.current)?.id ?? seasons[0]?.id;
  const [activeSeason, setActiveSeason] = useState(initial);
  const nav = useNavigate();
  const openEpisode = (epId: string) => nav(`/watch/${epId}`);

  return (
    <section className={s.block}>
      <div className={s.blockHead}>
        <h2>Эпизоды</h2>
        <button type="button" className={s.blockAction}>
          Загрузить всё <Icon name="download" size={14} />
        </button>
      </div>

      <div className={s.seriesTabs} role="tablist" aria-label="Сезоны">
        {seasons.map((season) => (
          <button
            key={season.id}
            type="button"
            role="tab"
            aria-selected={activeSeason === season.id}
            className={activeSeason === season.id ? s.active : ''}
            onClick={() => setActiveSeason(season.id)}
          >
            {season.label}
          </button>
        ))}
      </div>

      <div className={s.strip}>
        {episodes.map((ep) => (
          <button
            key={ep.id}
            type="button"
            className={`${s.episode} ${ep.state === 'current' ? s.current : ''}`}
            onClick={() => openEpisode(ep.id)}
          >
            <div
              className={s.epThumb}
              style={{ '--bg-from': ep.bgFrom } as CSSProperties}
            >
              <span className={s.num}>
                С{ep.season} · Э{ep.number}
              </span>
              <span className={s.dur}>{ep.durationMin} мин</span>
              {ep.progress > 0 && (
                <div className={s.prog}>
                  <i style={{ width: `${ep.progress}%` }} />
                </div>
              )}
              <div className={s.playDot}>
                <Icon name="play" size={18} />
              </div>
            </div>
            <div className={s.epInfo}>
              <div className={s.eMeta}>
                {ep.state === 'current' ? (
                  <>
                    <span className={s.new}>● сейчас</span>
                    {ep.note && (
                      <>
                        <span className={s.d} />
                        <span>{ep.note}</span>
                      </>
                    )}
                  </>
                ) : ep.state === 'upcoming' ? (
                  <span className={s.new}>
                    ● {ep.note ? `${ep.note} · ` : ''}
                    {ep.date}
                  </span>
                ) : (
                  <>
                    <span>{ep.date}</span>
                    <span className={s.d} />
                    <span>просмотрено</span>
                  </>
                )}
              </div>
              <h3>{ep.title}</h3>
              <p>{ep.desc}</p>
              {ep.state === 'current' && (
                <span className={s.resumeNow}>
                  <Icon name="play" size={10} />
                  Продолжить отсюда
                </span>
              )}
            </div>
            <div className={s.epRight}>
              <span className={s.eNum}>{padNum(ep.number)}</span>
              <span
                role="button"
                tabIndex={-1}
                className={s.eBookmark}
                onClick={(e) => {
                  e.stopPropagation();
                }}
                aria-label="Добавить в закладки"
              >
                <Icon name="bookmark" size={16} />
              </span>
            </div>
          </button>
        ))}
      </div>
    </section>
  );
}
