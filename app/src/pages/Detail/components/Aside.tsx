import { Mika } from '../../../components/mika/Mika';
import type { DetailData } from '../../../data/detailData';
import s from '../Detail.module.css';

export function Aside({ data }: { data: DetailData }) {
  const formattedVoters = new Intl.NumberFormat('ru-RU').format(data.ratingVoters);

  return (
    <aside className={s.aside}>
      {/* Trigger warning */}
      <div className={`${s.sideCard} ${s.mikaTrigger}`}>
        <div className={s.miniMika}>
          <Mika state="sad" size="sm" />
        </div>
        <div className={s.scHead}>
          <span className={s.kicker}>{data.triggerWarning.kicker}</span>
        </div>
        <h3>{data.triggerWarning.title}</h3>
        <p>{data.triggerWarning.body}</p>
        <div className={s.tagList}>
          {data.triggerWarning.tags.map((t) => (
            <span key={t} className={s.tg}>
              {t}
            </span>
          ))}
        </div>
      </div>

      {/* Tech details */}
      <div className={s.sideCard}>
        <div className={s.scHead}>
          <span className={s.kicker}>технические детали</span>
        </div>
        <div className={s.techRows}>
          {data.tech.map((t) =>
            t.isChips && t.chips ? (
              <div key={t.key} className={s.tr}>
                <span className={s.k}>{t.key}</span>
                <div className={s.qualityChips}>
                  {t.chips.map((c) => (
                    <span key={c} className={s.q}>
                      {c}
                    </span>
                  ))}
                </div>
              </div>
            ) : (
              <div key={t.key} className={s.tr}>
                <span className={s.k}>{t.key}</span>
                <span className={s.v}>{t.value}</span>
              </div>
            )
          )}
        </div>
      </div>

      {/* Awards */}
      <div className={s.sideCard}>
        <div className={s.scHead}>
          <span className={s.kicker}>где это было</span>
        </div>
        <h3>Награды и показы</h3>
        <div className={s.techRows}>
          {data.awards.map((a) => (
            <div key={a.place} className={s.tr}>
              <span className={s.k}>{a.place}</span>
              <span className={`${s.v} ${a.accent ? s.vAccent : ''}`}>
                {a.result}
              </span>
            </div>
          ))}
        </div>
      </div>

      {/* Ratings */}
      <div className={s.sideCard}>
        <div className={s.scHead}>
          <span className={s.kicker}>как смотрится</span>
        </div>
        <div className={s.ratingsPanel}>
          <div>
            <div className={s.big}>
              {data.avgRating.toString().replace('.', ',').replace(',', '.')}
              <span className={s.tiny}>/10</span>
            </div>
            <div className={s.cap}>оценка {formattedVoters} зрителя</div>
          </div>
          <div>
            <div className={`${s.big} ${s.accent}`}>
              {data.completionPct}
              <span className={s.tiny}>%</span>
            </div>
            <div className={s.cap}>досматривают до конца</div>
          </div>
        </div>
      </div>
    </aside>
  );
}
