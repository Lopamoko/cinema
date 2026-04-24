import { Icon } from '../../../components/icons/Icon';
import type { Mood } from '../../../data/detailData';
import s from '../Detail.module.css';

export function MoodSpectrum({ moods }: { moods: Mood[] }) {
  return (
    <section className={s.block}>
      <div className={s.blockHead}>
        <h2>
          Настроение фильма <span className={s.tag}>по нашей шкале</span>
        </h2>
      </div>
      <div className={s.moodGrid}>
        {moods.map((m) => (
          <div key={m.key} className={s.moodRow}>
            <div className={s.name}>
              <span className={s.ic}>
                <Icon name={m.icon} size={12} />
              </span>
              {m.label}
            </div>
            <div className={s.bar}>
              <div className={s.trackDots} aria-hidden="true">
                {Array.from({ length: 11 }).map((_, i) => <i key={i} />)}
              </div>
              <div className={s.fill} style={{ width: `${m.value}%` }} />
              <div className={s.dot} style={{ left: `${m.value}%` }} />
            </div>
            <div className={s.val}>{m.valueLabel}</div>
          </div>
        ))}
      </div>
    </section>
  );
}
