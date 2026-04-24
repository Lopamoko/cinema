import { useState } from 'react';
import s from '../Profile.module.css';

export type LampTone = 'warm-up' | 'warm' | 'quiet';

const TONES: { id: LampTone; label: string }[] = [
  { id: 'warm-up', label: 'бодрый' },
  { id: 'warm', label: 'тёплый' },
  { id: 'quiet', label: 'тихий' },
];

export function RadioLamp() {
  const [tone, setTone] = useState<LampTone>('warm');
  const [mute, setMute] = useState(false);

  return (
    <section className={`${s.item} ${s.iLamp}`}>
      <div className={s.itemTag}>радиолампа</div>
      <h3>Тон&nbsp;Мики</h3>
      <div className={s.lampStage}>
        <div className={s.lampBulb} aria-hidden="true">
          <div className={s.lampGlass}>
            <div className={s.lampFilament} />
          </div>
          <div className={s.lampBase} />
        </div>
      </div>
      <div className={s.lampTones}>
        {TONES.map((t) => (
          <button
            key={t.id}
            type="button"
            className={tone === t.id ? s.on : ''}
            onClick={() => setTone(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <button
        type="button"
        className={s.lampMute}
        onClick={() => setMute((m) => !m)}
        aria-pressed={mute}
      >
        <span>молчать 2 недели</span>
        <span className={`${s.sw} ${s.swAuto} ${mute ? s.on : ''}`} aria-hidden="true" />
      </button>
    </section>
  );
}
