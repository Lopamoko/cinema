import { useMemo } from 'react';
import { Icon } from '../../../components/icons/Icon';
import { Scrubber, type Chapter, type Frame } from './Scrubber';
import s from '../Player.module.css';

export interface BottomBarProps {
  progress: number;           // 0..1
  durationSec: number;
  durationLabel: string;      // "24:00"
  endTimeLabel: string;       // "закончится в 22:41"
  chapters: Chapter[];
  frames: Frame[];
  currentChapterId: string;
  playing: boolean;
  volume: number;             // 0..1
  subsOn: boolean;
  subsTrackLabel?: string;    // "RU"
  audioTrackLabel?: string;   // "JP"
  onSeek(p: number): void;
  onScrubStart?(): void;
  onScrubEnd?(): void;
  onTogglePlay(): void;
  onSkip(delta: number): void;
  onVolumeChange(v: number): void;
  onOpenSubs(): void;
  onOpenSettings?(): void;
  previewTitle: string;
}

function pad2(n: number) {
  return String(n).padStart(2, '0');
}
function fmt(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = Math.floor(sec % 60);
  return `${m}:${pad2(s)}`;
}

export function BottomBar(props: BottomBarProps) {
  const {
    progress,
    durationSec,
    durationLabel,
    endTimeLabel,
    chapters,
    frames,
    currentChapterId,
    playing,
    volume,
    subsOn,
    subsTrackLabel = 'RU',
    audioTrackLabel = 'JP',
    onSeek,
    onScrubStart,
    onScrubEnd,
    onTogglePlay,
    onSkip,
    onVolumeChange,
    onOpenSubs,
    previewTitle,
  } = props;

  const currentSec = Math.round(progress * durationSec);
  const leftSec = Math.max(0, durationSec - currentSec);

  const currentChapterName = useMemo(
    () => chapters.find((c) => c.id === currentChapterId)?.label ?? chapters[0]?.label ?? '',
    [chapters, currentChapterId]
  );

  const onVolTrack = (e: React.PointerEvent<HTMLDivElement>) => {
    const el = e.currentTarget;
    el.setPointerCapture(e.pointerId);
    const apply = (x: number) => {
      const r = el.getBoundingClientRect();
      const v = Math.max(0, Math.min(1, (x - r.left) / r.width));
      onVolumeChange(v);
    };
    apply(e.clientX);
    const move = (ev: PointerEvent) => apply(ev.clientX);
    const up = () => {
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', up);
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', up);
  };

  return (
    <div className={s.bottom}>
      <div className={s.chaptersLine} aria-hidden="true">
        {chapters.map((c) => (
          <span key={c.id} className={c.id === currentChapterId ? s.cur : undefined}>
            {c.label}
          </span>
        ))}
      </div>

      <Scrubber
        progress={progress}
        chapters={chapters}
        frames={frames}
        onSeek={onSeek}
        onScrubStart={onScrubStart}
        onScrubEnd={onScrubEnd}
        duration={durationLabel}
        previewTitle={previewTitle || currentChapterName}
      />

      <div className={s.timeRow}>
        <div>
          <span className={s.nowT}>{fmt(currentSec)}</span>
          <span className={s.sep}>/</span>
          <span>{durationLabel}</span>
        </div>
        <div className={s.leftT}>
          ещё {fmt(leftSec)} · {endTimeLabel}
        </div>
      </div>

      <div className={s.controls}>
        <button
          type="button"
          className={`${s.ctrl} ${s.ctrlIcon}`}
          onClick={() => onSkip(-10)}
          aria-label="Назад на 10 секунд"
          title="−10 сек"
        >
          <Icon name="back10" size={20} />
        </button>

        <button
          type="button"
          className={s.ctrlPlay}
          onClick={onTogglePlay}
          aria-label={playing ? 'Пауза' : 'Воспроизведение'}
        >
          <Icon name={playing ? 'pause' : 'play'} size={28} />
        </button>

        <button
          type="button"
          className={`${s.ctrl} ${s.ctrlIcon}`}
          onClick={() => onSkip(10)}
          aria-label="Вперёд на 10 секунд"
          title="+10 сек"
        >
          <Icon name="fwd10" size={20} />
        </button>

        <div className={`${s.vol} ${s.hideOnMobile}`} aria-label="Громкость">
          <Icon name={volume === 0 ? 'mute' : 'volume'} size={18} />
          <div className={s.volTrack} onPointerDown={onVolTrack}>
            <div className={s.volFill} style={{ width: `${volume * 100}%` }} />
          </div>
        </div>

        <div className={s.ctrlSpacer} />

        <button
          type="button"
          className={`${s.ctrl} ${subsOn ? s.active : ''}`}
          onClick={onOpenSubs}
          aria-label="Субтитры"
        >
          <Icon name="caption" size={16} />
          <span className={s.hideOnMobile}>Субтитры</span>
          <span className={s.k}>{subsTrackLabel}</span>
        </button>
        <button
          type="button"
          className={s.ctrl}
          onClick={onOpenSubs}
          aria-label="Озвучка"
        >
          <Icon name="audio" size={16} />
          <span className={s.hideOnMobile}>Озвучка</span>
          <span className={s.k}>{audioTrackLabel}</span>
        </button>
        <button
          type="button"
          className={`${s.ctrl} ${s.ctrlIcon} ${s.hideOnMobile}`}
          aria-label="Качество"
          title="Качество"
        >
          <Icon name="settings" size={18} />
        </button>
        <button
          type="button"
          className={`${s.ctrl} ${s.ctrlIcon} ${s.hideOnMobile}`}
          aria-label="Картинка-в-картинке"
          title="PIP"
        >
          <Icon name="pip" size={18} />
        </button>
        <button
          type="button"
          className={`${s.ctrl} ${s.ctrlIcon}`}
          aria-label="Полноэкранный режим"
          title="Фулскрин"
        >
          <Icon name="fullscreen" size={18} />
        </button>
      </div>
    </div>
  );
}
