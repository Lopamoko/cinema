import type { CSSProperties, ReactNode } from 'react';
import s from './Skeleton.module.css';

type Stagger = 1 | 2 | 3 | 4 | 5 | 6;
type LineWidth = 30 | 40 | 60 | 80 | 100;

export function SkLine({
  width,
  tall,
  title,
  style,
  className,
}: {
  width?: LineWidth | string;
  tall?: boolean;
  title?: boolean;
  style?: CSSProperties;
  className?: string;
}) {
  const wClass = typeof width === 'number' ? s[`w${width}`] : undefined;
  const widthStyle = typeof width === 'string' ? { width } : undefined;
  return (
    <div
      className={[s.line, wClass, tall ? s.tall : '', title ? s.title : '', className]
        .filter(Boolean)
        .join(' ')}
      style={{ ...widthStyle, ...style }}
    />
  );
}

export function SkPill({ width, style }: { width?: number | string; style?: CSSProperties }) {
  const widthStyle = width !== undefined ? { width: typeof width === 'number' ? `${width}px` : width } : undefined;
  return <div className={s.pill} style={{ ...widthStyle, ...style }} />;
}

export function SkChip({ width, stagger = 1, style }: { width?: number; stagger?: Stagger; style?: CSSProperties }) {
  const widthStyle = width !== undefined ? { width: `${width}px` } : undefined;
  return <div className={[s.chip, s[`s${stagger}`]].join(' ')} style={{ ...widthStyle, ...style }} />;
}

export function SkHero({ children }: { children?: ReactNode }) {
  return (
    <section className={s.hero}>
      {children ?? (
        <>
          <SkPill width={220} />
          <SkLine title style={{ width: '60%', background: 'rgba(14,9,6,0.55)' }} />
          <SkLine title style={{ width: '44%', background: 'rgba(14,9,6,0.55)' }} />
          <div style={{ display: 'flex', gap: 14, marginTop: 8 }}>
            <SkPill width={96} style={{ height: 28 }} />
            <SkPill width={120} style={{ height: 28 }} />
            <SkPill width={80} style={{ height: 28 }} />
          </div>
        </>
      )}
    </section>
  );
}

export function SkShelfHead({ metaWidth = 120, titleWidth }: { metaWidth?: number; titleWidth?: number }) {
  return (
    <div className={s.shelfHead}>
      <SkLine title style={titleWidth ? { width: titleWidth } : undefined} />
      <SkLine className="meta" style={{ width: metaWidth, height: 14, marginBottom: 0 }} />
    </div>
  );
}

export function SkCardCont({ stagger = 1, widths = [80, 40] }: { stagger?: Stagger; widths?: [LineWidth, LineWidth] }) {
  return (
    <div className={s.cardCont}>
      <div className={[s.thumb, s[`s${stagger}`]].join(' ')} />
      <div className={s.lines}>
        <SkLine width={widths[0]} />
        <SkLine width={widths[1]} />
      </div>
    </div>
  );
}

export function SkPoster({ stagger = 1, widths = [80, 40] }: { stagger?: Stagger; widths?: [LineWidth, LineWidth] }) {
  return (
    <div className={s.poster}>
      <div className={[s.thumb, s[`s${stagger}`]].join(' ')} />
      <div className={s.lines}>
        <SkLine width={widths[0]} />
        <SkLine width={widths[1]} />
      </div>
    </div>
  );
}

export function SkEditorial() {
  return (
    <div className={s.editorial}>
      <div className={s.top}>
        <SkPill width={100} style={{ height: 22, marginBottom: 14 }} />
        <SkLine title style={{ width: '80%' }} />
        <SkLine title style={{ width: '55%' }} />
        <SkLine width={80} style={{ marginTop: 12 }} />
        <SkLine width={60} />
        <div className={s.miniPosters}>
          <div className={s.mp} />
          <div className={s.mp} />
          <div className={s.mp} />
          <div className={s.mp} />
          <div className={s.mp} />
        </div>
      </div>
      <div className={s.bottom}>
        <SkPill width={140} style={{ height: 38 }} />
      </div>
    </div>
  );
}

export const Skeleton = {
  Line: SkLine,
  Pill: SkPill,
  Chip: SkChip,
  Hero: SkHero,
  ShelfHead: SkShelfHead,
  CardCont: SkCardCont,
  Poster: SkPoster,
  Editorial: SkEditorial,
};
