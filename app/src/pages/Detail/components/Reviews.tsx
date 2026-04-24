import { Icon } from '../../../components/icons/Icon';
import type { Review } from '../../../data/detailData';
import s from '../Detail.module.css';

export function Reviews({ reviews, total }: { reviews: Review[]; total: number }) {
  return (
    <section className={s.block}>
      <div className={s.blockHead}>
        <h2>Люди пишут</h2>
        <button type="button" className={s.blockAction}>
          Все {total} <Icon name="arrowR" size={14} />
        </button>
      </div>
      <div className={s.reviewRow}>
        {reviews.map((r) => (
          <article key={r.id} className={s.review}>
            <div className={s.top}>
              <div
                className={s.av}
                style={r.avatarBg ? { background: r.avatarBg } : undefined}
                aria-hidden="true"
              >
                {r.initial}
              </div>
              <div className={s.nm}>{r.name}</div>
              <div className={s.stars} aria-label={`Оценка: ${r.stars} из 5`}>
                {Array.from({ length: 5 }).map((_, i) => (
                  <i key={i} className={i < r.stars ? '' : s.off} />
                ))}
              </div>
            </div>
            <p
              className={s.bodyTxt}
              dangerouslySetInnerHTML={{ __html: r.body }}
            />
            <div className={s.bottom}>
              <button type="button" className={s.b}>
                <Icon name="heart" size={11} />
                {r.likes}
              </button>
              <button type="button" className={s.b}>
                <Icon name="plus" size={11} />
                ответить
              </button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}
