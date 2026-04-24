import { useNavigate } from 'react-router-dom';
import { Icon } from '../../../components/icons/Icon';
import s from '../Detail.module.css';

export function Topbar() {
  const nav = useNavigate();
  return (
    <div className={s.topbar}>
      <button
        type="button"
        className={s.backBtn}
        onClick={() => (window.history.length > 1 ? nav(-1) : nav('/'))}
      >
        <Icon name="arrowL" size={16} />
        На главную
      </button>
      <div className={s.logoMini} aria-hidden="true">
        <span className={s.m} />
        <span>Mika Watch</span>
      </div>
    </div>
  );
}
