import { Icon } from '../../../components/icons/Icon';
import s from '../Player.module.css';

export function PauseOverlay({
  kicker,
  headline,
  body,
  onResume,
}: {
  kicker: string;
  headline: React.ReactNode;
  body: string;
  onResume: () => void;
}) {
  return (
    <div className={s.pauseOverlay} aria-hidden="true">
      <div className={s.pauseCopy}>
        <div className={s.k}>{kicker}</div>
        <h2>{headline}</h2>
        <p>{body}</p>
      </div>
      <button
        type="button"
        className={s.bigPlay}
        onClick={onResume}
        aria-label="Продолжить просмотр"
      >
        <Icon name="play" size={42} />
      </button>
    </div>
  );
}
