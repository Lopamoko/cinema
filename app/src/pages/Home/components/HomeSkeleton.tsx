import { SkChip, SkCardCont, SkEditorial, SkHero, SkPoster, SkShelfHead } from '../../../components/skeleton/Skeleton';
import s from '../Home.module.css';

export function HomeSkeleton() {
  return (
    <main className={s.main}>
      <SkHero />

      <div className={s.chipsRow} style={{ marginBottom: 48 }}>
        <SkChip stagger={1} />
        <SkChip stagger={2} width={100} />
        <SkChip stagger={3} />
        <SkChip stagger={4} width={110} />
        <SkChip stagger={5} width={140} />
        <SkChip stagger={6} width={90} />
        <SkChip stagger={1} width={130} />
      </div>

      <section className={s.shelf + ' ' + s.shelfIn} aria-busy="true">
        <SkShelfHead />
        <div className={`${s.shelfGrid} ${s.gridCont}`}>
          <SkCardCont stagger={1} widths={[80, 40]} />
          <SkCardCont stagger={2} widths={[60, 40]} />
          <SkCardCont stagger={3} widths={[80, 30]} />
          <SkCardCont stagger={4} widths={[60, 40]} />
        </div>
      </section>

      <section className={s.shelf + ' ' + s.shelfIn} aria-busy="true">
        <SkShelfHead titleWidth={260} />
        <div className={`${s.shelfGrid} ${s.gridEditorial}`}>
          <SkEditorial />
          <SkEditorial />
          <SkEditorial />
        </div>
      </section>

      <section className={s.shelf + ' ' + s.shelfIn} aria-busy="true">
        <SkShelfHead titleWidth={220} />
        <div className={`${s.shelfGrid} ${s.gridPosters}`}>
          <SkPoster stagger={1} widths={[80, 40]} />
          <SkPoster stagger={2} widths={[60, 40]} />
          <SkPoster stagger={3} widths={[80, 30]} />
          <SkPoster stagger={4} widths={[60, 40]} />
          <SkPoster stagger={5} widths={[80, 40]} />
          <SkPoster stagger={6} widths={[60, 30]} />
        </div>
      </section>
    </main>
  );
}
