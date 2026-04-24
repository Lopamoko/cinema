import { Mika } from '../../../components/mika/Mika';
import type { MikaFact } from '../../../data/detailData';
import s from '../Detail.module.css';

export function MikaTells({ facts, audio, title = 'Что я узнал об этом фильме' }: {
  facts: MikaFact[];
  audio?: string;
  title?: string;
}) {
  return (
    <section className={s.block}>
      <div className={s.mikaTells}>
        <div className={s.mtHead}>
          <Mika state="excited" size="sm" />
          <div className={s.mtLbl}>
            <span className={s.k}>мика рассказывает</span>
            <div className={s.t}>{title}</div>
          </div>
          {audio && (
            <button type="button" className={s.mtAudio} aria-label={audio}>
              <span className={s.wave} aria-hidden="true">
                <i /><i /><i /><i /><i />
              </span>
              <span>{audio}</span>
            </button>
          )}
        </div>
        <ul>
          {facts.map((f) => (
            <li key={f.n}>
              <span className={s.n}>{f.n}</span>
              <span className={s.bodyTxt}>
                <b>{f.bold}</b>
                {f.rest}
              </span>
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
