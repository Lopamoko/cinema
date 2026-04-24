import { Icon } from '../../../components/icons/Icon';
import s from '../Player.module.css';

export type SubSize = 's' | 'm' | 'l' | 'xl';

export interface AudioTrack {
  id: string;
  label: string;
  meta?: string;
}

export interface SubTrack {
  id: string; // 'off' means disabled
  label: string;
  meta?: string;
}

export interface DisplayMode {
  id: string;
  label: string;
  meta?: string;
}

export interface SubsPanelProps {
  audioTracks: AudioTrack[];
  currentAudio: string;
  subsTracks: SubTrack[];
  currentSub: string;
  subSize: SubSize;
  displayModes: DisplayMode[];
  currentMode: string;
  onChangeAudio(id: string): void;
  onChangeSub(id: string): void;
  onChangeSize(size: SubSize): void;
  onChangeMode(id: string): void;
  onClose(): void;
}

export function SubsPanel(props: SubsPanelProps) {
  const {
    audioTracks, currentAudio,
    subsTracks, currentSub,
    subSize,
    displayModes, currentMode,
    onChangeAudio, onChangeSub, onChangeSize, onChangeMode, onClose,
  } = props;

  return (
    <aside className={s.subsPanel} role="dialog" aria-label="Голос и субтитры">
      <div className={s.spHead}>
        <h3>Голос и субтитры</h3>
        <button
          type="button"
          className={s.spClose}
          onClick={onClose}
          aria-label="Закрыть панель"
        >
          <Icon name="close" size={16} />
        </button>
      </div>

      <section className={s.spSection}>
        <div className={s.spKicker}>озвучка</div>
        {audioTracks.map((t) => (
          <button
            key={t.id}
            type="button"
            className={`${s.spOption} ${currentAudio === t.id ? s.active : ''}`}
            onClick={() => onChangeAudio(t.id)}
          >
            <span className={s.dot} />
            <span>{t.label}</span>
            {t.meta && <span className={s.meta}>{t.meta}</span>}
          </button>
        ))}
      </section>

      <section className={s.spSection}>
        <div className={s.spKicker}>субтитры</div>
        {subsTracks.map((t) => (
          <button
            key={t.id}
            type="button"
            className={`${s.spOption} ${currentSub === t.id ? s.active : ''}`}
            onClick={() => onChangeSub(t.id)}
          >
            <span className={s.dot} />
            <span>{t.label}</span>
            {t.meta && <span className={s.meta}>{t.meta}</span>}
          </button>
        ))}
      </section>

      <section className={s.spSection}>
        <div className={s.spKicker}>размер субтитров</div>
        <div className={s.sizeScale}>
          {(['s', 'm', 'l', 'xl'] as SubSize[]).map((size) => (
            <button
              key={size}
              type="button"
              className={subSize === size ? s.active : ''}
              onClick={() => onChangeSize(size)}
              aria-label={`Размер ${size.toUpperCase()}`}
            >
              {size.toUpperCase()}
            </button>
          ))}
        </div>
      </section>

      <section className={s.spSection}>
        <div className={s.spKicker}>режим</div>
        {displayModes.map((m) => (
          <button
            key={m.id}
            type="button"
            className={`${s.spOption} ${currentMode === m.id ? s.active : ''}`}
            onClick={() => onChangeMode(m.id)}
          >
            <span className={s.dot} />
            <span>{m.label}</span>
            {m.meta && <span className={s.meta}>{m.meta}</span>}
          </button>
        ))}
      </section>
    </aside>
  );
}
