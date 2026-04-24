import type { CSSProperties } from 'react';
import { Icon } from '../../../components/icons/Icon';
import { Mika } from '../../../components/mika/Mika';
import s from '../Player.module.css';

const RING_CIRC = 2 * Math.PI * 12; // r=12 → ~75.4

export function SkipIntroCard({
  secondsLeft,
  onSkip,
  onAlways,
}: {
  secondsLeft: number;
  onSkip(): void;
  onAlways(): void;
}) {
  return (
    <div className={`${s.mikaCard} ${s.skip}`}>
      <div className={s.holder}>
        <Mika state="excited" size="md" />
      </div>
      <div className={s.body}>
        <div className={s.k}>мика · заставка</div>
        <h4>Пропустить интро? Оно идёт ещё {secondsLeft} сек</h4>
        <p>Ты пропустила её на прошлых двух сериях — могу сделать это по умолчанию.</p>
        <div className={s.actions}>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnPrimary}`}
            onClick={onSkip}
          >
            <Icon name="forward" size={14} />
            Пропустить
          </button>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnGhost}`}
            onClick={onAlways}
          >
            Всегда
          </button>
        </div>
      </div>
    </div>
  );
}

export function NextUpCard({
  secondsLeft,
  nextMeta,
  nextTitle,
  thumbFrom = '#7BA05B',
  onPlayNext,
  onCredits,
}: {
  secondsLeft: number; // 0..30 typical
  nextMeta: string;
  nextTitle: string;
  thumbFrom?: string;
  onPlayNext(): void;
  onCredits(): void;
}) {
  // Assume countdown starts at 30s max
  const countTotal = 30;
  const pct = Math.max(0, Math.min(1, secondsLeft / countTotal));
  const offset = RING_CIRC * (1 - pct);

  return (
    <div className={`${s.mikaCard} ${s.nextup}`}>
      <div className={s.ringTiny} aria-hidden="true">
        <svg width="28" height="28">
          <circle className={s.tr} cx="14" cy="14" r="12" />
          <circle
            className={s.pr}
            cx="14"
            cy="14"
            r="12"
            strokeDasharray={RING_CIRC}
            strokeDashoffset={offset}
          />
        </svg>
        <div className={s.num}>{secondsLeft}</div>
      </div>
      <div className={s.holder}>
        <Mika state="wave" size="md" />
      </div>
      <div className={s.body} style={{ paddingRight: 34 }}>
        <div className={s.k}>мика · дальше</div>
        <h4>Следующий эпизод через {secondsLeft}</h4>
        <p>Или останься с финальными титрами — музыка сегодня особенно тёплая.</p>
        <div
          className={s.nextupThumb}
          style={{ '--next-from': thumbFrom } as CSSProperties}
        >
          <div className={s.t} />
          <div className={s.tm}>
            <span className={s.n}>{nextMeta}</span>
            <span className={s.tt}>{nextTitle}</span>
          </div>
        </div>
        <div className={s.actions} style={{ marginTop: 10 }}>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnPrimary}`}
            onClick={onPlayNext}
          >
            <Icon name="play" size={14} />
            Запустить сейчас
          </button>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnGhost}`}
            onClick={onCredits}
          >
            Титры
          </button>
        </div>
      </div>
    </div>
  );
}

export function ExplainCard({
  title,
  body,
  quote,
  onBookmark,
  onMoreFact,
  onClose,
}: {
  title: string;
  body: string;
  quote?: string;
  onBookmark(): void;
  onMoreFact(): void;
  onClose(): void;
}) {
  return (
    <div className={`${s.mikaCard} ${s.explain}`}>
      <div className={s.holder}>
        <Mika state="watching" size="lg" />
      </div>
      <div className={s.body}>
        <div className={s.k}>мика рассказывает</div>
        <h4>{title}</h4>
        <p>{body}</p>
        {quote && <div className={s.quote}>{quote}</div>}
        <div className={s.actions} style={{ marginTop: 10 }}>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnGhost}`}
            onClick={onBookmark}
          >
            <Icon name="bookmark" size={14} />
            Закладка
          </button>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnGhost}`}
            onClick={onMoreFact}
          >
            Ещё факт
          </button>
          <button
            type="button"
            className={`${s.mcBtn} ${s.mcBtnGhost}`}
            onClick={onClose}
          >
            Закрыть
          </button>
        </div>
      </div>
    </div>
  );
}
