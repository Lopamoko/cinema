import { useNavigate } from 'react-router-dom';
import { Icon } from '../../../components/icons/Icon';
import s from '../Player.module.css';

export interface TopBarProps {
  kicker: string;
  title: string;
  subtitle?: string;
  chips?: { label: string; accent?: boolean; live?: boolean }[];
}

export function TopBar({ kicker, title, subtitle, chips = [] }: TopBarProps) {
  const nav = useNavigate();
  return (
    <div className={s.top}>
      <button
        type="button"
        className={s.btnBack}
        onClick={() => (window.history.length > 1 ? nav(-1) : nav('/'))}
      >
        <Icon name="arrowL" size={16} />
        Назад
      </button>
      <div className={s.now}>
        <span className={s.k}>{kicker}</span>
        <span className={s.title}>
          {title}
          {subtitle && <span className={s.sub}>{subtitle}</span>}
        </span>
      </div>
      <div className={s.topSpacer} />
      <div className={s.topChips}>
        {chips.map((c) => (
          <div
            key={c.label}
            className={`${s.topChip} ${c.accent ? s.topChipAccent : ''}`}
          >
            {c.live && <span className={s.d} />}
            {c.label}
          </div>
        ))}
      </div>
    </div>
  );
}
