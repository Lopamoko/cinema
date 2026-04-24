import type { CSSProperties } from 'react';
import { Icon } from '../../../components/icons/Icon';
import type { CastMember, CrewMember } from '../../../data/detailData';
import s from '../Detail.module.css';

export function CastRow({ cast, crew }: { cast: CastMember[]; crew: CrewMember[] }) {
  return (
    <section className={s.block}>
      <div className={s.blockHead}>
        <h2>
          В кадре <span className={s.tag}>главные роли</span>
        </h2>
        <button type="button" className={s.blockAction}>
          Вся команда <Icon name="arrowR" size={14} />
        </button>
      </div>

      <div className={s.castRow}>
        {cast.map((c) => (
          <button
            type="button"
            key={c.id}
            className={s.polaroid}
            style={{ '--ph-from': c.phFrom, '--ph-to': c.phTo } as CSSProperties}
          >
            <div className={s.ph} aria-hidden="true" />
            <div className={s.role}>{c.role}</div>
            <div className={s.castName}>{c.name}</div>
            <div className={s.quote}>{c.quote}</div>
          </button>
        ))}
      </div>

      <div className={s.crewLine}>
        {crew.map((c) => (
          <div key={c.role} className={s.c}>
            <span className={s.r}>{c.role}</span>
            <span className={s.p}>{c.name}</span>
          </div>
        ))}
      </div>
    </section>
  );
}
