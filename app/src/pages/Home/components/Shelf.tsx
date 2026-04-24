import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Icon } from '../../../components/icons/Icon';
import s from '../Home.module.css';

export interface ShelfProps {
  title: ReactNode;
  meta?: ReactNode;
  actionLabel?: string;
  onAction?: () => void;
  gridClass?: string;
  children: ReactNode;
}

export function Shelf({ title, meta, actionLabel = 'Всё', onAction, gridClass, children }: ShelfProps) {
  const ref = useRef<HTMLElement | null>(null);
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    if (typeof window === 'undefined' || !('IntersectionObserver' in window)) {
      setVisible(true);
      return;
    }
    const node = ref.current;
    if (!node) return;
    const io = new IntersectionObserver(
      (entries) => {
        entries.forEach((e) => {
          if (e.isIntersecting) {
            setVisible(true);
            io.unobserve(e.target);
          }
        });
      },
      { threshold: 0.1 }
    );
    io.observe(node);
    return () => io.disconnect();
  }, []);

  return (
    <section ref={ref} className={`${s.shelf} ${visible ? s.shelfIn : ''}`}>
      <div className={s.shelfHead}>
        <h2>{title}</h2>
        {meta && <div className={s.meta}>{meta}</div>}
        {onAction && (
          <button type="button" className={s.shelfMore} onClick={onAction}>
            {actionLabel} <Icon name="chevronR" size={14} />
          </button>
        )}
      </div>
      <div className={`${s.shelfGrid} ${gridClass ?? ''}`}>{children}</div>
    </section>
  );
}
