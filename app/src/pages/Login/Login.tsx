import { useEffect, useRef, useState } from 'react';
import { Atmos } from '../../components/atmos/Atmos';
import { Icon } from '../../components/icons/Icon';
import { Logo } from '../../components/Logo';
import { Mika } from '../../components/mika/Mika';
import { QRDisplay } from './QRDisplay';
import s from './Login.module.css';

type Pane = 'email' | 'qr';

function formatMMSS(total: number): string {
  const m = Math.floor(total / 60);
  const ss = String(total % 60).padStart(2, '0');
  return `${m}:${ss}`;
}

export function Login() {
  const [pane, setPane] = useState<Pane>('email');
  const [showPw, setShowPw] = useState(false);
  const [email, setEmail] = useState('masha@mikawatch.ru');
  const [password, setPassword] = useState('warmpopcorn');
  const [remember, setRemember] = useState(true);
  const [qrSeconds, setQrSeconds] = useState(158);
  const qrSeedRef = useRef('MIKA-WATCH-AUTH-2026-WARM');
  const [qrSeed, setQrSeed] = useState(qrSeedRef.current);

  useEffect(() => {
    if (pane !== 'qr') return;
    const interval = setInterval(() => {
      setQrSeconds((prev) => {
        if (prev <= 1) {
          const fresh = 'MIKA-WATCH-' + Math.random().toString(36).slice(2, 10).toUpperCase();
          qrSeedRef.current = fresh;
          setQrSeed(fresh);
          return 180;
        }
        return prev - 1;
      });
    }, 1000);
    return () => clearInterval(interval);
  }, [pane]);

  const onSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    // Back-end not wired yet — just log for now
    console.info('login submit', { email, remember });
  };

  return (
    <div className={s.stage}>
      <Atmos />

      <header className={s.nav}>
        <Logo size="lg" />
        <div className={s.navRight}>
          <a href="#help">Нужна помощь?</a>
          <button className={s.lang} type="button" aria-label="Язык">
            RU <Icon name="chevronD" size={12} />
          </button>
        </div>
      </header>

      <main className={s.shell}>
        <div className={s.copy}>
          <div className={s.kicker}>
            <Icon name="sparkle" size={12} />
            <span>кино, которое ждёт</span>
          </div>
          <h1 className={s.headline}>
            Тёплый вечер<br />
            начинается <em>здесь.</em>
          </h1>
          <p>
            Входите, чтобы продолжить «Радиомолчание» с 42 минуты. Или посмотреть,
            что Мика собрал вам пока вас не было.
          </p>
          <div className={s.nowPlaying}>
            <div className={s.eq} aria-hidden="true"><i /><i /><i /><i /></div>
            <span>сейчас у Маши · <b>Радиомолчание</b> · 42:17 из 1:48:00</span>
          </div>

          <div className={s.mikaCorner}>
            <Mika state="wave" size="lg" />
            <div className={s.mikaBubble}>
              <span className={s.kicker} style={{ display: 'block' }}>мика ждал</span>
              <p>
                С возвращением, Маша. У вас <b>3 новых</b> фильма в подборке и
                «Радиомолчание» на 42-й минуте.
              </p>
            </div>
          </div>
        </div>

        <form className={s.card} onSubmit={onSubmit}>
          <div className={s.segmented} role="tablist" aria-label="Способ входа">
            <button
              type="button"
              className={`${s.segBtn} ${pane === 'email' ? s.active : ''}`}
              onClick={() => setPane('email')}
              role="tab"
              aria-selected={pane === 'email'}
            >
              <Icon name="user" size={16} />
              Почта и пароль
            </button>
            <button
              type="button"
              className={`${s.segBtn} ${pane === 'qr' ? s.active : ''}`}
              onClick={() => setPane('qr')}
              role="tab"
              aria-selected={pane === 'qr'}
            >
              <Icon name="qr" size={16} />
              QR со смарт-ТВ
            </button>
          </div>

          {pane === 'email' && (
            <div className={s.pane} role="tabpanel">
              <div className={s.paneHead}>
                <div className={s.title}>С возвращением.</div>
                <div className={s.sub}>Кино уже нагрелось.</div>
              </div>

              <div className={s.field}>
                <label htmlFor="email">E-mail</label>
                <div className={s.inputWrap}>
                  <input
                    id="email"
                    className={s.input}
                    type="email"
                    placeholder="вы@пример.ру"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    autoComplete="email"
                    inputMode="email"
                  />
                </div>
              </div>

              <div className={s.field}>
                <label htmlFor="pw">Пароль</label>
                <div className={s.inputWrap}>
                  <input
                    id="pw"
                    className={s.input}
                    type={showPw ? 'text' : 'password'}
                    placeholder="••••••••"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    autoComplete="current-password"
                  />
                  <button
                    type="button"
                    className={s.eye}
                    onClick={() => setShowPw((v) => !v)}
                    aria-label={showPw ? 'Скрыть пароль' : 'Показать пароль'}
                  >
                    <Icon name={showPw ? 'eyeoff' : 'eye'} size={18} />
                  </button>
                </div>
                <div className={s.rowSub}>
                  <label className={s.checkbox}>
                    <input
                      type="checkbox"
                      checked={remember}
                      onChange={(e) => setRemember(e.target.checked)}
                    />
                    <span className={s.box} />
                    <span>Запомнить меня</span>
                  </label>
                  <a href="#forgot" className={s.forgot}>Забыли пароль?</a>
                </div>
              </div>

              <button type="submit" className={s.btnPrimary}>
                <Icon name="play" size={18} />
                Войти и продолжить
              </button>

              <div className={s.divider}>или</div>

              <button
                type="button"
                className={`${s.btnPrimary} ${s.btnSecondary}`}
                onClick={() => setPane('qr')}
              >
                <Icon name="tv" size={18} />
                Войти с помощью смарт-ТВ
              </button>

              <div className={s.signupRow}>
                Нет аккаунта? <a href="#signup">Попробовать 7 дней</a>
              </div>
            </div>
          )}

          {pane === 'qr' && (
            <div className={s.pane} role="tabpanel">
              <div className={s.paneHead}>
                <div className={s.title}>Наведите камеру.</div>
                <div className={s.sub}>Код показан на экране телевизора.</div>
              </div>

              <div className={s.qrInner}>
                <QRDisplay seed={qrSeed} />
                <div className={s.qrDesc}>
                  <h3>Сканируйте с телевизора</h3>
                  <p>
                    На Smart-TV откройте Mika Watch → «Профиль» → «Привязать».
                    Наведите камеру ТВ на этот QR.
                  </p>
                  <div className={s.qrSteps}>
                    <div className={s.step}><span className={s.n}>1</span><span>Включите Mika Watch на ТВ</span></div>
                    <div className={s.step}><span className={s.n}>2</span><span>В профиле выберите «Привязать устройство»</span></div>
                    <div className={s.step}><span className={s.n}>3</span><span>Наведите камеру — код обновится, вход произойдёт сам</span></div>
                  </div>
                </div>
              </div>

              <div className={s.qrStatus}>
                <span className={s.ping} aria-hidden="true" />
                <span>
                  Ожидаем сканирование · код обновится через <b>{formatMMSS(qrSeconds)}</b>
                </span>
              </div>

              <div className={s.signupRow}>
                Или{' '}
                <a href="#email" onClick={(e) => { e.preventDefault(); setPane('email'); }}>
                  войти почтой и паролем
                </a>
              </div>
            </div>
          )}
        </form>
      </main>
    </div>
  );
}

export default Login;
