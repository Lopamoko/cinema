import { Icon } from '../../../components/icons/Icon';
import { Mika } from '../../../components/mika/Mika';
import type { ProfileSummary } from '../profileData';
import s from '../Profile.module.css';

export function ProfileCard({ data, onEdit, onSwitch }: {
  data: ProfileSummary;
  onEdit?: () => void;
  onSwitch?: () => void;
}) {
  return (
    <section className={`${s.item} ${s.iProfile}`}>
      <button type="button" className={s.itemHint} onClick={onEdit} aria-label="Редактировать профиль">
        <Icon name="settings" size={16} />
      </button>
      <div className={s.profInner}>
        <div className={s.profMika} aria-hidden="true">
          <Mika state="wave" size="lg" />
        </div>
        <div className={s.profMain}>
          <div className={s.profName}>{data.name}</div>
          <div className={s.profNick}>{data.nick}</div>
          <div className={s.profPlan}>
            <span className={s.dot} />
            {data.plan}
            <span className={s.planSep} />
            уровень {data.level}
          </div>
          <div className={s.profMood}>
            <b>Мика говорит:</b> {data.mikaMood}
          </div>
          <div className={s.profActions}>
            <button type="button" className={`${s.btn} ${s.btnPrimary}`} onClick={onEdit}>
              Редактировать
            </button>
            <button type="button" className={`${s.btn} ${s.btnGhost}`} onClick={onSwitch}>
              Сменить профиль
            </button>
          </div>
        </div>
      </div>
    </section>
  );
}
