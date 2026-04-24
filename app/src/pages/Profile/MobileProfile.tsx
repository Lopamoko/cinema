import { useNavigate } from 'react-router-dom';
import { Icon } from '../../components/icons/Icon';
import { Mika } from '../../components/mika/Mika';
import { Emblem } from './components/Emblem';
import {
  FAMILY,
  STICKERS,
  STATS_PERIODS,
  SUBSCRIPTION,
  SUMMARY,
  PLAYBACK,
  PRIVACY,
  NOTIFICATIONS,
} from './profileData';
import m from './MobileProfile.module.css';

export function MobileProfile() {
  const nav = useNavigate();
  const week = STATS_PERIODS.week;
  const earned = STICKERS.filter((s) => s.earned).length;

  return (
    <div className={m.root}>
      <div className={m.nav}>
        <button
          type="button"
          className={m.back}
          onClick={() => (window.history.length > 1 ? nav(-1) : nav('/'))}
          aria-label="Назад"
        >
          <Icon name="arrowL" size={18} />
        </button>
        <h2>Профиль</h2>
        <button type="button" className={m.more} aria-label="Ещё">
          <Icon name="more" size={20} />
        </button>
      </div>

      <div className={m.scroll}>
        {/* Hero */}
        <div className={m.hero}>
          <div className={m.mi}>
            <Mika state="wave" size="md" />
          </div>
          <div className={m.heroTxt}>
            <div className={m.name}>{SUMMARY.name}</div>
            <div className={m.nick}>
              {SUMMARY.nick.split(' · ')[0]} · уровень {SUMMARY.level}
            </div>
            <div className={m.plan}>{SUMMARY.plan}</div>
          </div>
        </div>

        {/* KPI row */}
        <div className={m.kpi}>
          <div className={m.kpiBox}>
            <div className={m.v}>{week.hours}ч</div>
            <div className={m.l}>неделя</div>
          </div>
          <div className={m.kpiBox}>
            <div className={m.v}>{week.streak}🔥</div>
            <div className={m.l}>дней подряд</div>
          </div>
          <div className={m.kpiBox}>
            <div className={m.v}>
              {earned}/{STICKERS.length}
            </div>
            <div className={m.l}>стикеров</div>
          </div>
        </div>

        {/* Stickers strip */}
        <div className={m.section}>
          <h4>
            Коробка стикеров <span className={m.c}>всё →</span>
          </h4>
          <div className={m.stkStrip}>
            {STICKERS.map((stk) => (
              <div
                key={stk.id}
                className={`${m.stk} ${!stk.earned ? m.locked : ''}`}
              >
                <Emblem kind={stk.emblem} size={42} />
                <div className={m.stkNm}>{stk.name}</div>
                <div className={m.stkPct}>{stk.progressLabel ?? `${stk.pct}%`}</div>
              </div>
            ))}
          </div>
        </div>

        {/* Family */}
        <div className={m.section}>
          <h4>
            Семья · {FAMILY.length} <span className={m.c}>управлять →</span>
          </h4>
          {FAMILY.filter((f) => !f.isCurrent).map((f) => (
            <div key={f.id} className={m.row}>
              <div className={m.rowIc} style={{ background: f.avatarBg, color: '#fff' }}>
                {f.emoji ?? f.initial}
              </div>
              <div className={m.l}>
                <b>{f.name}</b>{' '}
                <span
                  style={{
                    color: f.kind === 'kid' ? 'var(--c-genre-kids)' : 'var(--c-fg-tertiary)',
                    fontSize: 11,
                  }}
                >
                  {f.role}
                </span>
              </div>
              <Icon name="chevronR" size={14} className={m.chev} />
            </div>
          ))}
        </div>

        {/* Subscription */}
        <div className={m.section}>
          <h4>Подписка</h4>
          <div className={m.row}>
            <div
              className={m.rowIc}
              style={{ background: 'rgba(232,148,64,.14)', color: 'var(--c-accent-300)' }}
            >
              ◉
            </div>
            <div className={m.l}>
              <b>{SUBSCRIPTION.active.plan}</b> · {SUBSCRIPTION.active.price} {SUBSCRIPTION.active.per}
              <br />
              <span className={m.v}>след. списание — 14 дек</span>
            </div>
            <Icon name="chevronR" size={14} className={m.chev} />
          </div>
          <div className={m.row}>
            <div className={m.rowIc}>
              <Icon name="download" size={16} />
            </div>
            <div className={m.l}>
              <b>История оплат</b>
            </div>
            <Icon name="chevronR" size={14} className={m.chev} />
          </div>
        </div>

        {/* Playback */}
        <div className={m.section}>
          <h4>Настройки воспроизведения</h4>
          {PLAYBACK.filter((r) => r.kind === 'value')
            .slice(0, 3)
            .map((r) =>
              r.kind === 'value' ? (
                <div key={r.id} className={m.row}>
                  <div className={m.rowIcMono}>{r.id === 'quality' ? 'HD' : r.id === 'subs' ? 'CC' : '♪'}</div>
                  <div className={m.l}>{r.label}</div>
                  <span className={m.v}>{r.value}</span>
                  <Icon name="chevronR" size={14} className={m.chev} />
                </div>
              ) : null
            )}
          {(() => {
            const autonext = PLAYBACK.find((r) => r.id === 'autonext');
            if (!autonext || autonext.kind !== 'toggle') return null;
            return (
              <div className={m.row}>
                <div className={m.rowIcMono}>⏭</div>
                <div className={m.l}>Автозапуск</div>
                <span
                  className={`${m.sw} ${autonext.on ? m.swOn : ''}`}
                  style={{ marginLeft: 'auto' }}
                  aria-hidden="true"
                />
              </div>
            );
          })()}
        </div>

        {/* Parental */}
        <div
          className={m.section}
          style={{
            background:
              'linear-gradient(160deg, rgba(216,168,90,.14), rgba(23,16,11,.6))',
            borderColor: 'rgba(216,168,90,.22)',
          }}
        >
          <h4>
            🧸 Детский режим <span className={m.c}>включён</span>
          </h4>
          <div className={m.row}>
            <div className={m.rowIc}>
              <Icon name="shield" size={16} />
            </div>
            <div className={m.l}>
              <b>PIN</b> · 4 цифры
            </div>
            <Icon name="chevronR" size={14} className={m.chev} />
          </div>
          <div className={m.row}>
            <div className={m.rowIcMono}>⏱</div>
            <div className={m.l}>
              <b>Лимит времени</b>
            </div>
            <span className={m.v}>45 мин</span>
            <Icon name="chevronR" size={14} className={m.chev} />
          </div>
        </div>

        {/* More */}
        <div className={m.section} style={{ marginBottom: 28 }}>
          <h4>Ещё</h4>
          <div className={m.row}>
            <div className={m.rowIc}>
              <Icon name="bookmark" size={16} />
            </div>
            <div className={m.l}>Уведомления · {NOTIFICATIONS.filter((n) => n.on).length} вкл.</div>
            <Icon name="chevronR" size={14} className={m.chev} />
          </div>
          <div className={m.row}>
            <div className={m.rowIc}>
              <Icon name="history" size={16} />
            </div>
            <div className={m.l}>Приватность и данные · {PRIVACY.length}</div>
            <Icon name="chevronR" size={14} className={m.chev} />
          </div>
          <div className={m.row} style={{ color: 'var(--c-danger)' }}>
            <div className={m.rowIc} style={{ color: 'var(--c-danger)' }}>
              <Icon name="logout" size={16} />
            </div>
            <div className={m.l}>Выйти из аккаунта</div>
          </div>
        </div>
      </div>
    </div>
  );
}
