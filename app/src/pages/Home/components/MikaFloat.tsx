import { useEffect, useState } from 'react';
import { Icon } from '../../../components/icons/Icon';
import { Mika, type MikaState } from '../../../components/mika/Mika';
import s from '../Home.module.css';

const STATES: MikaState[] = ['wave', 'excited', 'idle'];

export function MikaFloat() {
  const [visible, setVisible] = useState(true);
  const [stateIdx, setStateIdx] = useState(0);

  useEffect(() => {
    if (!visible) return;
    const id = setInterval(() => {
      setStateIdx((idx) => (idx + 1) % STATES.length);
    }, 6500);
    return () => clearInterval(id);
  }, [visible]);

  if (!visible) return null;

  return (
    <div className={s.mikaFloat}>
      <div className={s.bubble}>
        <button
          type="button"
          className={s.closeBtn}
          aria-label="Закрыть подсказку"
          onClick={() => setVisible(false)}
        >
          <Icon name="close" size={14} />
        </button>
        <span className={s.kicker}>мика шепчет</span>
        <p>Видел, вы остановились на 42 минуте. Вернёмся к «Радиомолчанию»?</p>
        <div className={s.actions}>
          <button type="button" className={`${s.mini} ${s.miniPrimary}`}>
            <Icon name="play" size={14} /> Продолжить
          </button>
          <button
            type="button"
            className={`${s.mini} ${s.miniGhost}`}
            onClick={() => setVisible(false)}
          >
            Позже
          </button>
        </div>
      </div>
      <Mika state={STATES[stateIdx]} size="lg" />
    </div>
  );
}
