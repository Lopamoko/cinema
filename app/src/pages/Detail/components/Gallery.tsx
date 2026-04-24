import type { CSSProperties } from 'react';
import { Icon } from '../../../components/icons/Icon';
import type { GalleryTile } from '../../../data/detailData';
import s from '../Detail.module.css';

export function Gallery({ tiles, total }: { tiles: GalleryTile[]; total: number }) {
  return (
    <section className={s.block}>
      <div className={s.blockHead}>
        <h2>Кадры из фильма</h2>
        <button type="button" className={s.blockAction}>
          Все {total} <Icon name="arrowR" size={14} />
        </button>
      </div>
      <div className={s.gallery}>
        {tiles.map((t) => (
          <button
            key={t.id}
            type="button"
            className={s.galleryTile}
            style={{ '--bg-from': t.bgFrom, '--bg-to': t.bgTo } as CSSProperties}
            aria-label={t.tag}
          >
            <span className={s.tagTxt}>{t.tag}</span>
          </button>
        ))}
      </div>
    </section>
  );
}
