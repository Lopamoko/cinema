import { useState } from 'react';
import { Icon } from '../../../components/icons/Icon';
import type {
  Device,
  ParentalSettings,
  PlaybackRow,
  PrivacyRow,
  SubscriptionInfo,
  ToggleRow,
} from '../profileData';
import { MIKA_NOTE, SUBSCRIPTION } from '../profileData';
import s from '../Profile.module.css';

/* ======= Piece 7 — Subscription ticket ======= */
export function SubscriptionTicket({
  info,
  onManage,
  onHistory,
  onPromo,
}: {
  info: SubscriptionInfo;
  onManage?: () => void;
  onHistory?: () => void;
  onPromo?: () => void;
}) {
  const stateClass = info.state === 'trial' ? s.trial : info.state === 'expired' ? s.expired : '';
  return (
    <section className={`${s.item} ${s.iSub}`}>
      <div className={`${s.ticket} ${stateClass}`}>
        <div className={s.subTop}>
          <h3>{info.plan}</h3>
          <div className={s.badgePlan}>{info.statusLabel}</div>
        </div>
        <div className={s.subPrice}>
          {info.price}
          <span className={s.per}> {info.per}</span>
        </div>
        <div className={s.subNext} dangerouslySetInnerHTML={{ __html: info.nextLine }} />
        <div className={s.subBonus} dangerouslySetInnerHTML={{ __html: info.bonus }} />
        <div className={s.subActions}>
          <button type="button" className={`${s.btn} ${s.btnPrimary}`} onClick={onManage}>
            {info.primaryAction}
          </button>
          <button type="button" className={s.btn} onClick={onHistory}>
            {info.secondaryAction}
          </button>
          <button
            type="button"
            className={`${s.btn} ${s.btnGhost}`}
            style={{ marginLeft: 'auto', color: 'var(--c-fg-tertiary)', borderColor: 'transparent' }}
            onClick={onPromo}
          >
            промокод
          </button>
        </div>
      </div>
    </section>
  );
}

/* Toggle component for demo states */
export function SubscriptionTicketDemo() {
  const [state, setState] = useState<keyof typeof SUBSCRIPTION>('active');
  return (
    <SubscriptionTicket
      info={SUBSCRIPTION[state]}
      onManage={() => setState((s) => (s === 'active' ? 'trial' : s === 'trial' ? 'expired' : 'active'))}
    />
  );
}

/* ======= Piece 8 — Devices ======= */
export function Devices({
  devices,
  onRemove,
  onEndAll,
}: {
  devices: Device[];
  onRemove?: (id: string) => void;
  onEndAll?: () => void;
}) {
  const activeCount = devices.filter((d) => d.active).length;
  return (
    <section className={`${s.item} ${s.iDev}`}>
      <div className={s.itemTag}>устройства · {devices.length} из 5</div>
      <h3>Где ты сейчас</h3>
      <div className={s.dvList}>
        {devices.map((d) => (
          <div key={d.id} className={`${s.dv} ${d.active ? s.active : ''}`}>
            <div className={s.ic}>
              <Icon name={d.icon} size={18} />
            </div>
            <div className={s.dvMid}>
              <div className={s.nm}>{d.name}</div>
              <div className={s.loc}>{d.location}</div>
            </div>
            <div className={s.lc}>{d.lastSeen}</div>
            {!d.active && (
              <button
                type="button"
                className={s.x}
                onClick={() => onRemove?.(d.id)}
                aria-label={`Отключить ${d.name}`}
              >
                <Icon name="close" size={14} />
              </button>
            )}
          </div>
        ))}
      </div>
      <div className={s.dvFoot}>
        <span>
          лимит:{' '}
          <b style={{ color: 'var(--c-fg-primary)' }}>
            {devices.length} из 5
          </b>{' '}
          · {activeCount} сейчас онлайн
        </span>
        <button type="button" className={s.end} onClick={onEndAll}>
          выйти со всех →
        </button>
      </div>
    </section>
  );
}

/* ======= Piece 9 — Playback settings ======= */
export function PlaybackSettings({ rows }: { rows: PlaybackRow[] }) {
  const [settings, setSettings] = useState(rows);
  const toggle = (id: string) =>
    setSettings((prev) =>
      prev.map((r) => (r.kind === 'toggle' && r.id === id ? { ...r, on: !r.on } : r))
    );

  return (
    <section className={`${s.item} ${s.iPlay}`}>
      <div className={s.itemTag}>проигрыватель</div>
      <h3>Как смотреть</h3>
      <div className={s.plGrid}>
        {settings.map((r) =>
          r.kind === 'value' ? (
            <div key={r.id} className={s.plRow}>
              <span className={s.lbl}>{r.label}</span>
              <span className={s.val}>
                {r.value}
                {r.hint && <small>{r.hint}</small>}
              </span>
            </div>
          ) : (
            <button
              type="button"
              key={r.id}
              className={`${s.plRow} ${s.toggleRow}`}
              onClick={() => toggle(r.id)}
              aria-pressed={r.on}
              style={{ textAlign: 'left' }}
            >
              <div>
                <div className={s.val}>{r.label}</div>
                {r.subLabel && <div className={s.hint}>{r.subLabel}</div>}
              </div>
              <span className={`${s.sw} ${s.swLg} ${r.on ? s.on : ''}`} aria-hidden="true" />
            </button>
          )
        )}
      </div>
    </section>
  );
}

/* ======= Piece 10 — Parental mode ======= */
export function ParentalMode({ settings }: { settings: ParentalSettings }) {
  const [enabled, setEnabled] = useState(settings.enabled);

  return (
    <section className={`${s.item} ${s.iKids}`}>
      <div className={s.kidHead}>
        <div className={s.icon}>🧸</div>
        <div style={{ flex: 1, minWidth: 0 }}>
          <h3>Детский режим</h3>
          <div className={s.s}>Лёва, 5 лет · ключик у тебя</div>
        </div>
        <button
          type="button"
          className={`${s.sw} ${s.swLg} ${enabled ? s.on : ''}`}
          onClick={() => setEnabled((v) => !v)}
          aria-pressed={enabled}
          aria-label="Включить детский режим"
        />
      </div>
      <div className={s.pinDots}>
        {Array.from({ length: settings.pinLen }).map((_, i) => (
          <div
            key={i}
            className={`${s.d} ${i < settings.pinEntered ? s.on : ''} ${
              i === settings.pinEntered ? s.cur : ''
            }`}
          >
            {i === settings.pinEntered ? '|' : ''}
          </div>
        ))}
      </div>
      <div className={s.kidOpts}>
        <button type="button" className={s.kidOpt}>
          <div className={s.l}>Максимальный возраст</div>
          <div className={s.v}>{settings.maxAge}</div>
          <Icon name="chevronR" size={14} className={s.chev} />
        </button>
        <button type="button" className={s.kidOpt}>
          <div className={s.l}>Время на сеанс</div>
          <div className={s.v}>{settings.sessionLimit}</div>
          <Icon name="chevronR" size={14} className={s.chev} />
        </button>
        <button type="button" className={s.kidOpt}>
          <div className={s.l}>Сменить PIN</div>
          <div className={s.v}>4 цифры</div>
          <Icon name="chevronR" size={14} className={s.chev} />
        </button>
      </div>
    </section>
  );
}

/* ======= Piece 11 — Mika Note ======= */
export function MikaNote() {
  return (
    <section className={`${s.item} ${s.iNote}`}>
      <div className={s.noteHead}>
        <div className={s.av} aria-hidden="true">🦊</div>
        <strong>{MIKA_NOTE.sender}</strong>
        <span>{MIKA_NOTE.age}</span>
      </div>
      <div
        className={s.noteBody}
        dangerouslySetInnerHTML={{ __html: MIKA_NOTE.body }}
      />
    </section>
  );
}

/* ======= Piece 12 — Privacy ======= */
export function Privacy({ rows }: { rows: PrivacyRow[] }) {
  return (
    <section className={`${s.item} ${s.iPriv}`}>
      <div className={s.itemTag}>данные</div>
      <h3>Приватность</h3>
      <div className={s.privList}>
        {rows.map((r) => (
          <button
            type="button"
            key={r.id}
            className={`${s.privRow} ${r.danger ? s.danger : ''}`}
          >
            <div className={s.ic}>
              <Icon name={r.icon} size={16} />
            </div>
            <span>{r.label}</span>
            <span className={s.chev}>
              <Icon name="chevronR" size={14} />
            </span>
          </button>
        ))}
      </div>
    </section>
  );
}

/* ======= Piece 13 — Notifications ======= */
export function Notifications({ rows }: { rows: ToggleRow[] }) {
  const [items, setItems] = useState(rows);
  const toggle = (id: string) =>
    setItems((prev) => prev.map((it) => (it.id === id ? { ...it, on: !it.on } : it)));

  return (
    <section className={`${s.item} ${s.iNot}`}>
      <div className={s.itemTag}>как связываться</div>
      <h3>Уведомления</h3>
      <div className={s.notGrid}>
        {items.map((it) => (
          <button
            type="button"
            key={it.id}
            className={s.notRow}
            onClick={() => toggle(it.id)}
            aria-pressed={it.on}
            style={{ textAlign: 'left' }}
          >
            <div className={s.l}>
              <b>{it.title}</b>
              {it.sub && <span className={s.s}>{it.sub}</span>}
            </div>
            <span className={`${s.sw} ${s.swLg} ${it.on ? s.on : ''}`} aria-hidden="true" />
          </button>
        ))}
      </div>
    </section>
  );
}
