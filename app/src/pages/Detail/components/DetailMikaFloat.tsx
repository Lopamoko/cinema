import { Mika } from '../../../components/mika/Mika';
import s from '../Detail.module.css';

export function DetailMikaFloat({ note }: { note: string }) {
  return (
    <div className={s.mikaFloat}>
      <Mika state="wave" size="lg" />
      <div className={s.pop}>
        <span className={s.k}>мика шепчет</span>
        <p>{note}</p>
      </div>
    </div>
  );
}
