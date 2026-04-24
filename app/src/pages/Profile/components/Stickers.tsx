import type { Sticker } from '../profileData';
import { Emblem } from './Emblem';
import s from '../Profile.module.css';

export function Stickers({ stickers }: { stickers: Sticker[] }) {
  const earned = stickers.filter((x) => x.earned).length;

  return (
    <section className={`${s.item} ${s.iStick}`}>
      <div className={s.shWrap}>
        <div className={s.shHead}>
          <h3>Коробка стикеров</h3>
          <div className={s.caption}>
            Мика дарит за хорошие привычки · {earned} из {stickers.length} собрано
          </div>
          <div className={s.score}>
            <b>{earned}</b>
            <span className={s.t}>/{stickers.length}</span>
          </div>
        </div>
        <div className={s.shGrid}>
          {stickers.map((stk) => (
            <div
              key={stk.id}
              className={`${s.stk} ${stk.earned ? s.earned : s.locked}`}
            >
              {stk.isNew && <span className={s.stkNew}>new</span>}
              {stk.hasTape && <span className={s.stkTape} aria-hidden="true" />}
              <div className={s.stkBadge}>
                <Emblem kind={stk.emblem} size={56} />
              </div>
              <div className={s.stkName}>{stk.name}</div>
              <div className={s.stkCond}>{stk.cond}</div>
              <div className={s.stkProg}>
                <span style={{ width: `${stk.pct}%` }} />
              </div>
              <div className={s.stkPct}>
                {stk.progressLabel ?? `${stk.pct}%`}
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}
