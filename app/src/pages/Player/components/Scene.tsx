import s from '../Player.module.css';

const PARTICLES = [
  { left: '8%', delay: '0s' },
  { left: '17%', delay: '2.4s' },
  { left: '24%', delay: '5.1s' },
  { left: '36%', delay: '8.2s' },
  { left: '48%', delay: '11.4s' },
  { left: '58%', delay: '1.8s' },
  { left: '68%', delay: '4.7s' },
  { left: '78%', delay: '7.9s' },
  { left: '88%', delay: '10.2s' },
];

export function Scene() {
  return (
    <>
      <div className={s.scene} aria-hidden="true" />
      <div className={s.particles} aria-hidden="true">
        {PARTICLES.map((p, i) => (
          <i key={i} style={{ left: p.left, animationDelay: p.delay }} />
        ))}
      </div>
    </>
  );
}
