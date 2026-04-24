import { Mika } from '../../../components/mika/Mika';
import s from '../Player.module.css';

export function CenterNest() {
  return (
    <div className={s.centerNest} aria-hidden="true">
      <Mika state="sleeping" size="md" />
      <div className={s.hint}>
        Мика тут, если что · <kbd>M</kbd>
      </div>
    </div>
  );
}
