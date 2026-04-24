import type { CSSProperties } from 'react';
import { useNavigate } from 'react-router-dom';
import { Icon } from '../../../components/icons/Icon';
import type { SimilarTitle } from '../../../data/detailData';
import { DETAIL_BY_ID } from '../../../data/detailData';
import s from '../Detail.module.css';

export function Similar({ items }: { items: SimilarTitle[] }) {
  const nav = useNavigate();
  const openDetail = (id: string) => {
    if (DETAIL_BY_ID[id]) nav(`/title/${id}`);
  };
  return (
    <section className={s.block}>
      <div className={s.blockHead}>
        <h2 style={{ whiteSpace: 'nowrap' }}>
          Похожие{' '}
          <span style={{ color: 'var(--c-accent-300)' }}>по тёплой полке</span>
        </h2>
        <button type="button" className={s.blockAction}>
          Подборка Мики <Icon name="arrowR" size={14} />
        </button>
      </div>
      <div className={s.similarRow}>
        {items.map((it) => (
          <button
            key={it.id}
            type="button"
            className={s.simCard}
            onClick={() => openDetail(it.id)}
          >
            <div
              className={s.scPoster}
              style={{ '--bg-from': it.bgFrom } as CSSProperties}
            >
              <div className={s.scTitle}>{it.title}</div>
              <div className={s.scMatch}>
                <span className={s.d} />
                {it.matchPct}% похоже
              </div>
            </div>
            <div className={s.scWhy}>{it.why}</div>
          </button>
        ))}
      </div>
    </section>
  );
}
