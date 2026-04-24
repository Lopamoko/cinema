import s from './MikaLoader.module.css';

export interface MikaLoaderProps {
  label?: string;
  sublabel?: string;
}

export function MikaLoader({
  label = 'Мика крутит плёнку',
  sublabel = 'собираем тёплое кино…',
}: MikaLoaderProps) {
  return (
    <div className={s.loader} role="status" aria-live="polite" aria-label={`${label}, ${sublabel}`}>
      <div className={s.reel} aria-hidden="true">
        <i /><i /><i /><i />
      </div>
      <div className={s.label}>
        {label}
        <span className={s.sub}>{sublabel}</span>
      </div>
    </div>
  );
}
