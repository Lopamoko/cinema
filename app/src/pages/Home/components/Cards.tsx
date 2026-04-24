import { useNavigate } from 'react-router-dom';
import type { CSSProperties } from 'react';
import { Icon } from '../../../components/icons/Icon';
import { Mika } from '../../../components/mika/Mika';
import type { ContinueItem, EditorialItem, PosterItem } from '../../../data/mockData';
import s from '../Home.module.css';

function useOpenDetail() {
  const nav = useNavigate();
  return (id: string) => nav(`/title/${id}`);
}
function useOpenPlayer() {
  const nav = useNavigate();
  return (id: string) => nav(`/watch/${id}`);
}

export function ContinueCard({ item }: { item: ContinueItem }) {
  // Continue-watching intent is "resume" — go straight into the player.
  const openPlayer = useOpenPlayer();
  const style = {
    '--bg-from': item.bgFrom,
    '--bg-to': item.bgTo,
  } as CSSProperties;

  return (
    <button
      type="button"
      className={s.cardCont}
      style={style}
      aria-label={`Продолжить ${item.title}`}
      onClick={() => openPlayer(item.id)}
    >
      <div className={s.thumb}>
        <span className={s.resumeTag}>{item.resumeTag}</span>
        <div className={s.playHalo}><Icon name="play" size={22} /></div>
        <div className={s.progress}>
          <i style={{ width: `${Math.round(item.progress * 100)}%` } as CSSProperties} />
        </div>
      </div>
      <div className={s.titleRow}>
        <div className={s.cardTitle}>{item.title}</div>
        <div className={s.remain}>{item.remaining}</div>
      </div>
      <div className={s.cardSub}>{item.sub}</div>
    </button>
  );
}

export function PosterCard({ item }: { item: PosterItem }) {
  const openDetail = useOpenDetail();
  const style = {
    '--bg-from': item.bgFrom,
  } as CSSProperties;

  return (
    <button
      type="button"
      className={s.posterCard}
      style={style}
      aria-label={item.title}
      onClick={() => openDetail(item.id)}
    >
      <div className={s.poster}>
        <div className={s.posterBg} />
        <div className={s.posterGradient} />
        <div className={s.posterTag}>{item.tag}</div>
        <div className={s.posterAge}>{item.age}</div>
        <div className={s.posterTitle}>{item.title}</div>
        <div className={s.posterRating}>
          <Icon name="star" size={11} /> {item.rating}
        </div>

        <div className={s.hoverRibbon} aria-hidden="true">
          <div className={s.ribbonTop}>
            {item.genres.map((g) => <span key={g} className={s.g}>{g}</span>)}
            <span className={s.g}>{item.duration}</span>
          </div>
          <div className={s.ribbonActions}>
            <span className={`${s.iconMini} ${s.iconMiniPlay}`}><Icon name="play" size={16} /></span>
            <span className={s.iconMini}><Icon name="plus" size={16} /></span>
            <span className={s.iconMini}><Icon name="heart" size={16} /></span>
          </div>
        </div>
      </div>
      <div className={s.posterSub}>{item.sub}</div>
    </button>
  );
}

export function EditorialCard({ item }: { item: EditorialItem }) {
  const style = {
    '--bg-from': item.bgFrom ?? '#3a2a1e',
    '--bg-to': item.bgTo ?? '#1f1611',
  } as CSSProperties;

  return (
    <button type="button" className={s.cardEditorial} style={style}>
      <div>
        <div className={s.editorialKicker}>
          <span className={s.dot} style={{ background: item.kickerColor }} />
          {item.kicker}
        </div>
        <h3>{item.title}</h3>
        <p>{item.desc}</p>
        <div className={s.miniPosters}>
          {item.mini.map((color, i) => (
            <div key={i} className={s.mp} style={{ '--bg-from': color } as CSSProperties} />
          ))}
        </div>
      </div>
      <div className={s.editorialCta}>
        {item.cta} <Icon name="arrowR" size={14} />
      </div>
      {item.showMika && (
        <div className={s.editorialMika} aria-hidden="true">
          <Mika state="idle" size="md" />
        </div>
      )}
    </button>
  );
}
