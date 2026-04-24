import { useEffect, useMemo, useRef, useState, type CSSProperties } from 'react';
import s from '../Player.module.css';

export interface Chapter {
  id: string;
  label: string;
  startPct: number;
}

export interface Frame {
  a: string;
  b: string;
  glow?: string;
  chapter?: boolean;
}

export interface ScrubberProps {
  progress: number; // 0..1
  chapters: Chapter[];
  frames: Frame[];
  onSeek(p: number): void;
  onScrubStart?: () => void;
  onScrubEnd?: () => void;
  duration: string; // "24:00"
  previewTitle: string;
  hoveringOverrideTime?: string; // optional override for preview time display
}

function pctFromPointer(el: HTMLElement, clientX: number): number {
  const r = el.getBoundingClientRect();
  return Math.max(0, Math.min(1, (clientX - r.left) / r.width));
}

export function Scrubber({
  progress,
  // chapters is accepted for future use (e.g., snap-to-chapter) but not read here yet
  chapters: _chapters,
  frames,
  onSeek,
  onScrubStart,
  onScrubEnd,
  duration,
  previewTitle,
}: ScrubberProps) {
  void _chapters;
  const ref = useRef<HTMLDivElement | null>(null);
  const [hovering, setHovering] = useState(false);
  const [hoverPct, setHoverPct] = useState(0);
  const [dragging, setDragging] = useState(false);

  const onMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!ref.current) return;
    const p = pctFromPointer(ref.current, e.clientX);
    setHoverPct(p);
    if (dragging) onSeek(p);
  };

  const onDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!ref.current) return;
    (e.currentTarget as HTMLDivElement).setPointerCapture(e.pointerId);
    const p = pctFromPointer(ref.current, e.clientX);
    setDragging(true);
    setHovering(true);
    setHoverPct(p);
    onSeek(p);
    onScrubStart?.();
  };

  const onUp = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!ref.current) return;
    (e.currentTarget as HTMLDivElement).releasePointerCapture(e.pointerId);
    setDragging(false);
    onScrubEnd?.();
  };

  // Mouse only: show preview on hover (no tap-preview on touch)
  const onEnter = (e: React.PointerEvent<HTMLDivElement>) => {
    if (e.pointerType === 'mouse') setHovering(true);
  };
  const onLeave = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!dragging) setHovering(false);
    void e;
  };

  // Keyboard
  const onKey = (e: React.KeyboardEvent<HTMLDivElement>) => {
    if (e.key === 'ArrowLeft') {
      e.preventDefault();
      onSeek(Math.max(0, progress - 0.01));
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      onSeek(Math.min(1, progress + 0.01));
    } else if (e.key === 'Home') {
      onSeek(0);
    } else if (e.key === 'End') {
      onSeek(1);
    }
  };

  // Cleanup drag on unmount
  useEffect(() => () => setDragging(false), []);

  const hoverTime = useMemo(() => {
    // duration "24:00" → total seconds
    const [m, s] = duration.split(':').map(Number);
    const total = (m ?? 0) * 60 + (s ?? 0);
    const sec = Math.round(total * hoverPct);
    const mm = Math.floor(sec / 60);
    const ss = String(sec % 60).padStart(2, '0');
    return `${mm}:${ss} / ${duration}`;
  }, [hoverPct, duration]);

  const stripClass = [s.strip, hovering || dragging ? s.hovering : ''].filter(Boolean).join(' ');
  const pvLeft = `${(hovering || dragging ? hoverPct : progress) * 100}%`;

  return (
    <div
      ref={ref}
      className={stripClass}
      onPointerMove={onMove}
      onPointerDown={onDown}
      onPointerUp={onUp}
      onPointerEnter={onEnter}
      onPointerLeave={onLeave}
      onKeyDown={onKey}
      role="slider"
      aria-label="Прогресс"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(progress * 100)}
      tabIndex={0}
    >
      <div className={s.stripInner} aria-hidden="true">
        {frames.map((f, i) => (
          <div
            key={i}
            className={s.frame}
            data-chapter={f.chapter ? 'true' : undefined}
            style={{
              '--f-a': f.a,
              '--f-b': f.b,
              '--f-glow': f.glow ?? undefined,
            } as CSSProperties}
          />
        ))}
      </div>

      <div className={s.played} style={{ width: `${progress * 100}%` }} />

      <div className={s.preview} style={{ left: pvLeft }}>
        <div className={s.pvFrame} />
        <div className={s.pvMeta}>
          <span className={s.t}>{previewTitle}</span>
          <span className={s.ts}>{hoverTime}</span>
        </div>
      </div>

    </div>
  );
}
