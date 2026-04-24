import { Icon } from '../../../components/icons/Icon';
import { Mika } from '../../../components/mika/Mika';
import s from '../Home.module.css';

const DUST = [
  { left: '6%', delay: '0s' },
  { left: '14%', delay: '2.2s' },
  { left: '22%', delay: '5.8s' },
  { left: '31%', delay: '8.1s' },
  { left: '39%', delay: '11.4s' },
  { left: '48%', delay: '3.2s' },
  { left: '57%', delay: '6.7s' },
  { left: '66%', delay: '9.3s' },
  { left: '74%', delay: '12.8s' },
  { left: '82%', delay: '1.4s' },
  { left: '90%', delay: '4.9s' },
  { left: '96%', delay: '7.6s' },
];

export function Hero() {
  return (
    <section className={s.hero} aria-label="Фильм дня">
      <div className={s.heroBg} aria-hidden="true" />
      <div className={s.heroDust} aria-hidden="true">
        {DUST.map((d, i) => (
          <i key={i} style={{ left: d.left, animationDelay: d.delay }} />
        ))}
      </div>

      <div className={s.heroContent}>
        <div className={s.heroText}>
          <div className={s.heroKicker}>
            <Icon name="sparkle" size={12} />
            <span>выбор редакции · только на Mika Watch</span>
          </div>
          <h1 className={s.heroTitle}>
            Радио<br />молчание<span className={s.amber}>.</span>
          </h1>
          <div className={s.heroMeta}>
            <span>2024</span><span className={s.sep} />
            <span>Драма</span><span className={s.sep} />
            <span>1 ч 48 мин</span><span className={s.sep} />
            <span>реж. Анна Седых</span>
          </div>
          <div className={s.badges}>
            <span className={`${s.badge} ${s.badgeRating}`}><Icon name="star" size={12} /> 8.4</span>
            <span className={`${s.badge} ${s.badgeHd}`}>4K · HDR</span>
            <span className={`${s.badge} ${s.badgeHd}`}>Dolby Atmos</span>
            <span className={`${s.badge} ${s.badgeAge}`}>16+</span>
          </div>
          <p className={s.heroDesc}>
            Камерный режиссёрский дебют о радиолюбителе из северного городка,
            который случайно перехватывает сигнал с борта торгового корабля.
            Тёплый, медленный, очень личный.
          </p>
          <div className={s.heroActions}>
            <button type="button" className={`${s.btn} ${s.btnPrimary}`}>
              <Icon name="play" size={20} />
              Смотреть
            </button>
            <button type="button" className={`${s.btn} ${s.btnSecondary}`}>
              <Icon name="plus" size={18} />
              В список
            </button>
            <button type="button" className={`${s.btn} ${s.btnSecondary} ${s.btnIcon}`} aria-label="Трейлер">
              <Icon name="volume" size={18} />
            </button>
            <button type="button" className={`${s.btn} ${s.btnSecondary} ${s.btnIcon}`} aria-label="Подробнее">
              <Icon name="plus" size={18} />
            </button>
          </div>
        </div>

        <aside className={s.mikaAside}>
          <div className={s.mikaBubbleCard}>
            <span className={s.kicker}>мика советует</span>
            <p>
              Вы любите <b>медленные драмы</b> и смотрели «Северный ветер». Этот — из той же тёплой полки.
            </p>
            <div className={s.why}>
              <span style={{ color: 'var(--c-accent-200)' }}>● 94% совпадение</span> · 1 ч 48 мин · можно за один вечер
            </div>
          </div>
          <Mika state="watching" size="lg" />
        </aside>
      </div>

      <div className={s.heroDots} aria-hidden="true">
        <i className={s.active} /><i /><i /><i /><i />
      </div>
    </section>
  );
}
