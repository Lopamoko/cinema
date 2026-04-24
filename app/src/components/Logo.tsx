import { Link } from 'react-router-dom';
import s from './Logo.module.css';

export interface LogoProps {
  size?: 'md' | 'lg';
  to?: string;
  className?: string;
}

export function Logo({ size = 'md', to = '/', className }: LogoProps) {
  return (
    <Link to={to} className={`${s.logo} ${s[`size-${size}`]} ${className ?? ''}`} aria-label="Mika Watch">
      <span className={s.mark} aria-hidden="true" />
      <span className={s.word}>
        Mika<span className={s.dot}> </span>Watch
      </span>
    </Link>
  );
}
