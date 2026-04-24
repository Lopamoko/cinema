import s from './Atmos.module.css';

export interface AtmosProps {
  showLetterbox?: boolean;
  showMotes?: boolean;
  showGrain?: boolean;
  showOrbs?: boolean;
  className?: string;
}

const MOTE_POSITIONS: { left: string; delay: string }[] = [
  { left: '6%', delay: '0s' },
  { left: '14%', delay: '2.2s' },
  { left: '22%', delay: '5.8s' },
  { left: '31%', delay: '8.1s' },
  { left: '39%', delay: '11.4s' },
  { left: '48%', delay: '3.2s' },
  { left: '57%', delay: '6.7s' },
  { left: '66%', delay: '9.3s' },
  { left: '74%', delay: '12.8s' },
  { left: '82%', delay: '1.4s' },
  { left: '90%', delay: '4.9s' },
  { left: '96%', delay: '7.6s' },
];

export function Atmos({
  showLetterbox = false,
  showMotes = true,
  showGrain = true,
  showOrbs = true,
  className,
}: AtmosProps) {
  return (
    <>
      <div className={`${s.cinemagraph} ${className ?? ''}`} aria-hidden="true" />
      {showOrbs && (
        <>
          <div className={`${s.orb} ${s.orbA}`} aria-hidden="true" />
          <div className={`${s.orb} ${s.orbB}`} aria-hidden="true" />
          <div className={`${s.orb} ${s.orbC}`} aria-hidden="true" />
        </>
      )}
      {showMotes && (
        <div className={s.motes} aria-hidden="true">
          {MOTE_POSITIONS.map((m, idx) => (
            <i key={idx} style={{ left: m.left, animationDelay: m.delay }} />
          ))}
        </div>
      )}
      {showGrain && <div className={s.grain} aria-hidden="true" />}
      {showLetterbox && (
        <>
          <div className={`${s.letterbox} ${s.letterboxTop}`} aria-hidden="true" />
          <div className={`${s.letterbox} ${s.letterboxBot}`} aria-hidden="true" />
        </>
      )}
    </>
  );
}
