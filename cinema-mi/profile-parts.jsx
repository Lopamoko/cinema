// profile-parts.jsx — Mika Watch Profile "Уютная комната"

const { useState } = React;

// ─── Icons ───────────────────────────────────────────────────
const Ic = ({ d, size=20, sw=1.6, fill='none' }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill={fill} stroke="currentColor" strokeWidth={sw} strokeLinecap="round" strokeLinejoin="round">
    <path d={d}/>
  </svg>
);
const IcSearch = () => <Ic d="M11 4a7 7 0 1 1 0 14 7 7 0 0 1 0-14zM20 20l-3.5-3.5"/>;
const IcBell = () => <Ic d="M6 19h12l-1-2v-5a5 5 0 0 0-10 0v5l-1 2zM10 22a2 2 0 0 0 4 0"/>;
const IcChevR = ({s=18}) => <Ic size={s} d="M9 6l6 6-6 6"/>;
const IcChevL = ({s=20}) => <Ic size={s} d="M15 6l-6 6 6 6"/>;
const IcEdit = () => <Ic d="M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>;
const IcMore = () => <Ic d="M5 12h.01M12 12h.01M19 12h.01" sw={3}/>;
const IcPlus = ({s=20}) => <Ic size={s} d="M12 5v14M5 12h14"/>;
const IcTV = () => <Ic d="M3 5h18v12H3zM8 21h8M12 17v4"/>;
const IcPhone = () => <Ic d="M7 2h10a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2zM11 18h2"/>;
const IcLap = () => <Ic d="M3 5h18v11H3zM1 20h22"/>;
const IcX = () => <Ic d="M6 6l12 12M18 6L6 18"/>;
const IcDl = () => <Ic d="M12 4v12m0 0l-4-4m4 4l4-4M5 20h14"/>;
const IcShield = () => <Ic d="M12 3l8 3v6c0 5-4 8-8 9-4-1-8-4-8-9V6z"/>;
const IcHistory = () => <Ic d="M12 8v4l3 2M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5"/>;
const IcStar = () => <Ic d="M12 3l2.7 6.2L21 10l-5 4.3 1.5 6.7L12 17.5 6.5 21 8 14.3 3 10l6.3-.8z"/>;

// Mika SVG — smaller reusable
function MikaMini({ size=80, state='idle' }) {
  return (
    <svg width={size} height={size*1.1} viewBox="0 0 200 220">
      <defs>
        <linearGradient id={`mb-${size}`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%"  stopColor="#F0B168"/>
          <stop offset="55%" stopColor="#DE7A22"/>
          <stop offset="100%" stopColor="#A64E0D"/>
        </linearGradient>
        <linearGradient id={`mby-${size}`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor="#FBE9CE"/><stop offset="100%" stopColor="#EED1A8"/>
        </linearGradient>
        <radialGradient id={`mk-${size}`} cx="50%" cy="50%" r="50%">
          <stop offset="0%" stopColor="#F28A5A" stopOpacity=".85"/>
          <stop offset="100%" stopColor="#F28A5A" stopOpacity="0"/>
        </radialGradient>
      </defs>
      <ellipse cx="100" cy="205" rx="54" ry="6" fill="#000" opacity=".35"/>
      <path d="M 160 145 Q 185 135 180 115 Q 170 125 158 135 Z" fill="#B8864A"/>
      <ellipse cx="78" cy="195" rx="15" ry="9" fill="#7E3808"/>
      <ellipse cx="122" cy="195" rx="15" ry="9" fill="#7E3808"/>
      <path d="M 40 130 C 40 100, 55 80, 100 80 C 145 80, 160 100, 160 130 C 160 175, 140 195, 100 195 C 60 195, 40 175, 40 130 Z" fill={`url(#mb-${size})`}/>
      <path d="M 72 135 C 72 118, 82 108, 100 108 C 118 108, 128 118, 128 135 C 128 162, 118 178, 100 178 C 82 178, 72 162, 72 135 Z" fill={`url(#mby-${size})`} opacity=".95"/>
      <path d="M 52 128 Q 38 148 42 168 Q 48 172 56 168 Q 58 150 66 138 Z" fill="#A64E0D"/>
      <circle cx="46" cy="170" r="10" fill="#DE7A22"/>
      <path d="M 148 128 Q 162 148 158 168 Q 152 172 144 168 Q 142 150 134 138 Z" fill="#A64E0D"/>
      <circle cx="154" cy="170" r="10" fill="#DE7A22"/>
      <path d="M 62 82 Q 55 68 68 66 Q 78 74 78 84 Z" fill="#A64E0D"/>
      <path d="M 138 82 Q 145 68 132 66 Q 122 74 122 84 Z" fill="#A64E0D"/>
      <ellipse cx="72" cy="128" rx="10" ry="7" fill={`url(#mk-${size})`}/>
      <ellipse cx="128" cy="128" rx="10" ry="7" fill={`url(#mk-${size})`}/>
      <rect x="76" y="100" width="22" height="26" rx="7" ry="9" fill="#17100B"/>
      <circle cx="89" cy="115" r="5" fill="#FBE9CE"/>
      <circle cx="91" cy="113" r="1.8" fill="#fff"/>
      <rect x="102" y="100" width="22" height="26" rx="7" ry="9" fill="#17100B"/>
      <circle cx="115" cy="115" r="5" fill="#FBE9CE"/>
      <circle cx="117" cy="113" r="1.8" fill="#fff"/>
      {state === 'wave' ? (
        <ellipse cx="100" cy="152" rx="5" ry="6" fill="#17100B"/>
      ) : (
        <path d="M 92 148 Q 100 156 108 148" fill="none" stroke="#17100B" strokeWidth="3" strokeLinecap="round"/>
      )}
    </svg>
  );
}

// Sticker emblems (SVG)
function Emblem({ kind, size=56 }) {
  const common = { width:size, height:size, viewBox:"0 0 64 64" };
  const maps = {
    marathon: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#C86414" stroke="#FBE9CE" strokeWidth="2"/>
      <path d="M20 32 L28 40 L46 22" stroke="#FBE9CE" strokeWidth="4" fill="none" strokeLinecap="round" strokeLinejoin="round"/>
      <circle cx="32" cy="32" r="26" fill="none" stroke="rgba(255,255,255,.3)" strokeWidth=".5"/>
    </svg>,
    owl: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#6E7BA3"/>
      <circle cx="24" cy="30" r="8" fill="#17100B"/><circle cx="40" cy="30" r="8" fill="#17100B"/>
      <circle cx="24" cy="30" r="3" fill="#FBE9CE"/><circle cx="40" cy="30" r="3" fill="#FBE9CE"/>
      <path d="M28 42 l4 4 l4-4" fill="#B8864A"/>
    </svg>,
    heart: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#A94C3A"/>
      <path d="M32 48 s-12-8-12-18 a6 6 0 0 1 12-2 a6 6 0 0 1 12 2 c0 10 -12 18 -12 18z" fill="#FBE9CE"/>
    </svg>,
    mika: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#DE7A22"/>
      <rect x="22" y="26" width="7" height="9" rx="2" fill="#17100B"/>
      <rect x="35" y="26" width="7" height="9" rx="2" fill="#17100B"/>
      <circle cx="25.5" cy="30.5" r="1.5" fill="#FBE9CE"/>
      <circle cx="38.5" cy="30.5" r="1.5" fill="#FBE9CE"/>
      <path d="M26 42 Q32 46 38 42" stroke="#17100B" strokeWidth="2" fill="none" strokeLinecap="round"/>
    </svg>,
    toon: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#D8A85A"/>
      <path d="M20 26 Q32 18 44 26" stroke="#17100B" strokeWidth="2.5" fill="none" strokeLinecap="round"/>
      <circle cx="24" cy="32" r="2.5" fill="#17100B"/><circle cx="40" cy="32" r="2.5" fill="#17100B"/>
      <path d="M24 42 Q32 48 40 42" stroke="#17100B" strokeWidth="2" fill="none" strokeLinecap="round"/>
    </svg>,
    director: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#17100B" stroke="#FBE9CE" strokeWidth="2"/>
      <path d="M14 24 l36 0 l-6 12 l-24 0 z" fill="#FBE9CE"/>
      <circle cx="20" cy="44" r="3" fill="#FBE9CE"/><circle cx="44" cy="44" r="3" fill="#FBE9CE"/>
    </svg>,
    sakura: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#C46B88"/>
      {[0,72,144,216,288].map((a,i)=>(
        <ellipse key={i} cx="32" cy="22" rx="5" ry="8" fill="#FBE9CE" transform={`rotate(${a} 32 32)`}/>
      ))}
      <circle cx="32" cy="32" r="3" fill="#E4B24A"/>
    </svg>,
    pop: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#7BA05B"/>
      <path d="M20 22 l24 0 l-3 24 l-18 0 z" fill="#FBE9CE"/>
      <path d="M20 22 l24 0 l-2 -4 l-20 0 z" fill="#D45A3C"/>
      <path d="M26 22 v24 M32 22 v24 M38 22 v24" stroke="#D45A3C" strokeWidth="1" opacity=".4"/>
    </svg>,
    moon: <svg {...common}>
      <circle cx="32" cy="32" r="26" fill="#2A2E44"/>
      <path d="M40 18 a16 16 0 1 0 0 28 a12 12 0 1 1 0 -28z" fill="#FBE9CE"/>
      <circle cx="18" cy="20" r="1" fill="#FBE9CE"/>
      <circle cx="48" cy="48" r="1" fill="#FBE9CE"/>
    </svg>,
  };
  return maps[kind] || maps.heart;
}

// ─── Desktop: "Уютная комната" ───────────────────────────────
function Room() {
  const [period, setPeriod] = useState('week');
  const [tone, setTone] = useState('warm');
  const [mute, setMute] = useState(false);

  const barsByPeriod = {
    week:  [1.2, 2.5, 3.8, 0.5, 5.2, 6.4, 3.1],
    month: [12, 18, 24, 30, 22, 26, 31, 28, 19, 25, 34, 29, 18, 22, 27, 30, 33, 28, 24, 26, 32, 35, 29, 22, 28, 31, 27, 24, 30, 28],
    year:  [42, 38, 54, 48, 62, 58, 71, 64, 52, 76, 82, 68],
  };
  const labels = {
    week: ['пн','вт','ср','чт','пт','сб','вс'],
    month: Array.from({length:30},(_,i)=>i+1),
    year: ['янв','фев','мар','апр','май','июн','июл','авг','сен','окт','ноя','дек'],
  };
  const hoursByPeriod = { week: 22.7, month: 84.5, year: 747 };
  const deltaByPeriod  = { week: '+2.3 ч к прошлой', month: '+11 ч к прошлому', year: '+82 ч к прошлому' };

  const bars = barsByPeriod[period];
  const labs = labels[period];
  const maxBar = Math.max(...bars);
  const peakIdx = bars.indexOf(maxBar);

  return (
    <div className="room">
      {/* top nav */}
      <div className="room-nav">
        <a className="logo"><span className="mark"/><span className="word">Mika<span className="dot"> </span>Watch</span></a>
        <nav className="nav-links">
          <a>Главная</a><a>Фильмы</a><a>Сериалы</a><a>Мультфильмы</a><a>Моё</a>
        </nav>
        <div className="right">
          <div style={{color:'var(--c-fg-tertiary)'}}><IcSearch/></div>
          <div style={{color:'var(--c-fg-tertiary)', position:'relative'}}>
            <IcBell/>
            <span style={{position:'absolute', top:-2, right:-2, width:8, height:8, borderRadius:'50%', background:'var(--c-accent-400)'}}/>
          </div>
          <div className="nav-avatar">А</div>
        </div>
      </div>

      {/* hello */}
      <div className="room-title">
        <h1>Твоя комната<span style={{color:'var(--c-accent-300)'}}>.</span></h1>
        <div className="sub">
          Добрый вечер, Аня <span className="wave">👋</span> — <b>11 ч</b> уютного смотра на этой неделе, <b>2 новых стикера</b> от Мики и&nbsp;кино, которое ждёт на полке «продолжить».
        </div>
      </div>

      <div className="grid">
        {/* PIECE 1 — profile card */}
        <section className="item i-profile">
          <div className="hint" style={{top:22, right:22, cursor:'pointer'}}><IcEdit/></div>
          <div className="prof-inner">
            <div className="prof-mika"><MikaMini size={200}/></div>
            <div className="prof-main">
              <div className="prof-name">Аня.</div>
              <div className="prof-nick">@anya_watches · с 2022</div>
              <div className="prof-plan">
                <span className="dot"/> Тёплый семейный <span className="sep"/> уровень 7
              </div>
              <div className="prof-mood">
                <b>Мика говорит:</b> на этой неделе ты полюбила тихие драмы. Готова к сложному сюжету на выходных или лучше что-то обнимающее?
              </div>
              <div className="prof-actions">
                <button className="btn primary">Редактировать</button>
                <button className="btn ghost">Сменить профиль</button>
              </div>
            </div>
          </div>
        </section>

        {/* PIECE 2 — family */}
        <section className="item i-family">
          <div className="fam-head">
            <h3>Семейный альбом</h3>
            <span className="count">4 профиля · из 5 в плане</span>
            <span className="manage">управлять →</span>
          </div>
          <div className="fam-row">
            <div className="fam-card active">
              <div className="av" style={{background:'linear-gradient(145deg, #D4A571, #7E5A2D)'}}>А</div>
              <div className="nm">Аня</div>
              <div className="rl">сейчас здесь</div>
            </div>
            <div className="fam-card">
              <div className="av" style={{background:'linear-gradient(145deg, #6E7BA3, #2A2E44)'}}>М</div>
              <div className="nm">Миша</div>
              <div className="rl">взрослый</div>
            </div>
            <div className="fam-card">
              <div className="av" style={{background:'linear-gradient(145deg, #D8A85A, #8B6B2A)', fontSize:22}}>🧸</div>
              <div className="nm">Лёва</div>
              <div className="rl kid">ребёнок · 5</div>
            </div>
            <div className="fam-card">
              <div className="av" style={{background:'linear-gradient(145deg, #C46B88, #6a3548)'}}>К</div>
              <div className="nm">Катя</div>
              <div className="rl">подросток · 13</div>
            </div>
            <div className="fam-card add">
              <div className="av"><IcPlus s={24}/></div>
              <div className="nm" style={{color:'var(--c-fg-tertiary)'}}>Добавить</div>
            </div>
          </div>
          <div className="fam-foot">
            <span><b>92</b> общих просмотра</span>
            <span><b>12</b> семейных вечеров</span>
            <span>последний раз вместе · <b>суб, «Мой сосед-кот»</b></span>
          </div>
        </section>

        {/* PIECE 3 — lamp / mika tone */}
        <section className="item i-lamp">
          <div className="tag">радиолампа</div>
          <h3>Тон&nbsp;Мики</h3>
          <div className="lamp-stage">
            <div className="lamp-bulb">
              <div className="lamp-glass">
                <div className="lamp-filament"/>
              </div>
              <div className="lamp-base"/>
            </div>
          </div>
          <div className="lamp-tones">
            {['бодрый','тёплый','тихий'].map((t,i) => {
              const k = ['warm-up','warm','quiet'][i];
              return (
                <button key={k} className={tone===k?'on':''} onClick={()=>setTone(k)}>{t}</button>
              );
            })}
          </div>
          <div className="lamp-mute" onClick={()=>setMute(m=>!m)}>
            <span>молчать 2 недели</span>
            <span className={`sw${mute?' on':''}`} style={mute?{background:'var(--c-accent-500)', borderColor:'transparent'}:{}}>
              <span style={{position:'absolute', top:2, left: mute?16:2, width:14, height:14, borderRadius:'50%', background: mute?'#fff':'var(--c-fg-secondary)', transition:'all .22s'}}/>
            </span>
          </div>
        </section>

        {/* PIECE 4 — stats */}
        <section className="item i-stats">
          <div className="st-head">
            <h3>Смотрелось</h3>
            <div className="st-seg">
              {['week','month','year'].map(p => (
                <button key={p} className={period===p?'on':''} onClick={()=>setPeriod(p)}>
                  {p==='week'?'неделя':p==='month'?'месяц':'год'}
                </button>
              ))}
            </div>
          </div>
          <div className="st-row">
            <div className="st-left">
              <div className="st-hours">{hoursByPeriod[period]}<span className="unit">ч</span></div>
              <div className="st-delta">↑ {deltaByPeriod[period]}</div>
              <div className="st-kv">
                <div className="r"><span>фильмов</span><b>{period==='week'?4:period==='month'?18:142}</b></div>
                <div className="r"><span>эпизодов</span><b>{period==='week'?11:period==='month'?47:386}</b></div>
                <div className="r"><span>любимый день</span><b>воскр</b></div>
                <div className="r"><span>подряд дней</span><b>23 🔥</b></div>
              </div>
            </div>
            <div className="st-chart">
              {bars.map((v,i) => (
                <div key={i} className={`st-bar${i===peakIdx?' peak':''}`}
                  style={{height: `${(v/maxBar)*100}%`}}
                  data-d={period==='month' && (i+1)%5!==0 ? '' : labs[i]}>
                  {i===peakIdx && <span className="v">{v}ч</span>}
                </div>
              ))}
            </div>
          </div>
          <div className="st-genres">
            <span style={{flex: 42, background:'var(--c-genre-drama)'}}/>
            <span style={{flex: 22, background:'var(--c-accent-400)'}}/>
            <span style={{flex: 16, background:'var(--c-genre-anime)'}}/>
            <span style={{flex: 12, background:'var(--c-genre-kids)'}}/>
            <span style={{flex: 8,  background:'var(--c-genre-doc)'}}/>
          </div>
          <div className="st-genres-l">
            <span><i className="sw" style={{background:'var(--c-genre-drama)'}}/>драма 42%</span>
            <span><i className="sw" style={{background:'var(--c-accent-400)'}}/>комедия 22%</span>
            <span><i className="sw" style={{background:'var(--c-genre-anime)'}}/>аниме 16%</span>
            <span><i className="sw" style={{background:'var(--c-genre-kids)'}}/>мульт 12%</span>
            <span><i className="sw" style={{background:'var(--c-genre-doc)'}}/>док 8%</span>
          </div>
        </section>

        {/* PIECE 5 — stickers */}
        <section className="item i-stick">
          <div className="sh-wrap">
            <div className="sh-head">
              <h3>Коробка стикеров</h3>
              <div className="caption">Мика дарит за хорошие привычки · 7 из 12 собрано</div>
              <div className="score"><b>7</b><span className="t">/12</span></div>
            </div>
            <div className="sh-grid">
              <div className="stk earned">
                <div className="tape"/>
                <span className="new">new</span>
                <div className="badge"><Emblem kind="marathon" size={56}/></div>
                <div className="name">Марафонец</div>
                <div className="cond">посмотреть сезон за выходные</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk earned">
                <span className="new">new</span>
                <div className="badge"><Emblem kind="owl" size={56}/></div>
                <div className="name">Ночная сова</div>
                <div className="cond">5 сеансов после 23:00</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk earned">
                <div className="badge"><Emblem kind="heart" size={56}/></div>
                <div className="name">Доброе сердце</div>
                <div className="cond">10 добавлений в «понравилось»</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk earned">
                <div className="badge"><Emblem kind="mika" size={56}/></div>
                <div className="name">Друг Мики</div>
                <div className="cond">послушать 20 подсказок</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk earned">
                <div className="badge"><Emblem kind="sakura" size={56}/></div>
                <div className="name">Весна в сердце</div>
                <div className="cond">8 аниме подряд</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk earned">
                <div className="badge"><Emblem kind="pop" size={56}/></div>
                <div className="name">Попкорн-суббота</div>
                <div className="cond">3 семейных вечера</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk earned">
                <div className="badge"><Emblem kind="toon" size={56}/></div>
                <div className="name">Юный зритель</div>
                <div className="cond">10 мультфильмов</div>
                <div className="prog"><span style={{width:'100%'}}/></div>
                <div className="pct">100%</div>
              </div>
              <div className="stk locked">
                <div className="badge"><Emblem kind="director" size={56}/></div>
                <div className="name">Режиссёр</div>
                <div className="cond">создать список на 25 фильмов</div>
                <div className="prog"><span style={{width:'72%'}}/></div>
                <div className="pct">18 / 25</div>
              </div>
            </div>
          </div>
        </section>

        {/* PIECE 6 — film timeline */}
        <section className="item i-film">
          <div className="film-wrap">
            <div className="film-head">
              <h3>Плёнка года</h3>
              <div className="cap">нелинейная карта твоего 2025</div>
              <div className="year-seg">
                <IcChevL s={14}/>
                <b>2025</b>
                <IcChevR s={14}/>
              </div>
            </div>
            <div className="film-strip">
              <div className="film-track">
                <div className="frame small"><div className="poster" style={{background:'linear-gradient(160deg, #D4A571, #4a3020)'}}/></div>
                <div className="frame small"><div className="poster" style={{background:'linear-gradient(160deg, #6E7BA3, #2A2E44)'}}/></div>
                <div className="frame milestone">
                  <div className="poster" style={{background:'radial-gradient(80% 60% at 50% 40%, #E89440, #7E3808 60%, #1f120c)'}}>
                    <div className="t">Лето перед дождём</div>
                  </div>
                  <div className="label">★ фильм года<small>4 просмотра · апр</small></div>
                </div>
                <div className="frame"><div className="poster" style={{background:'linear-gradient(160deg, #A94C3A, #4a1c15)'}}><div className="t">Чайная лавка</div></div><div className="lbl">май</div></div>
                <div className="frame"><div className="poster" style={{background:'linear-gradient(160deg, #8A3A2A, #2a140f)'}}><div className="t">Долгий путь</div></div><div className="lbl">май</div></div>
                <div className="frame mika">
                  <div className="bubble">
                    <b>июнь:</b> резко влюбилась в&nbsp;аниме
                  </div>
                </div>
                <div className="frame"><div className="poster" style={{background:'linear-gradient(160deg, #C46B88, #4a1f2e)'}}><div className="t">Сакура уходит</div></div><div className="lbl">июн</div></div>
                <div className="frame"><div className="poster" style={{background:'linear-gradient(160deg, #C46B88, #6a3548)'}}><div className="t">Голос ветра</div></div><div className="lbl">июл</div></div>
                <div className="frame small"><div className="poster" style={{background:'linear-gradient(160deg, #7BA05B, #2a3a1e)'}}/></div>
                <div className="frame milestone" style={{alignSelf:'flex-end', marginTop:0, marginBottom: 14}}>
                  <div className="poster" style={{background:'radial-gradient(80% 80% at 70% 20%, #F0B168, #7E3808 60%, #1f120c)', transform:'rotate(2deg)'}}>
                    <div className="t">Медленный поезд</div>
                  </div>
                  <div className="label">сериал года<small>все 8 серий · сен</small></div>
                </div>
                <div className="frame"><div className="poster" style={{background:'linear-gradient(160deg, #D8A85A, #8B6B2A)'}}><div className="t">Мой сосед-кот</div></div><div className="lbl">окт</div></div>
                <div className="frame small"><div className="poster" style={{background:'linear-gradient(160deg, #E4B24A, #8B6B2A)'}}/></div>
                <div className="frame mika">
                  <div className="bubble">
                    <b>дек:</b> снова потянуло на зимние драмы
                  </div>
                </div>
                <div className="frame"><div className="poster" style={{background:'linear-gradient(160deg, #2a2e44, #0e1020)'}}><div className="t">Северный путь</div></div><div className="lbl">дек</div></div>
              </div>
            </div>
            <div className="film-foot">
              <span><span className="k">142</span> кадра в этом году</span>
              <span><span className="k">27</span> повторных просмотра</span>
              <span><span className="k">3</span> вехи · <span style={{color:'var(--c-accent-200)'}}>2 от Мики</span></span>
              <div className="act">
                <button className="btn">скачать как постер</button>
                <button className="btn primary">поделиться годом</button>
              </div>
            </div>
          </div>
        </section>

        {/* PIECE 7 — subscription ticket */}
        <section className="item i-sub">
          <div className="ticket">
            <div className="sub-top">
              <h3>Тёплый билет</h3>
              <div className="badge-plan">активна</div>
            </div>
            <div className="sub-price">799 ₽<span className="per"> / мес</span></div>
            <div className="sub-next">Следующее списание · <b>14 дек, через 23 дня</b> · visa ••71</div>
            <div className="sub-bonus">
              <b>Мика заметила:</b> ты смотришь чаще <b>6 ч в неделю</b>. Семейный план окупается — 4 человека уже подключены.
            </div>
            <div className="sub-actions">
              <button className="btn primary">Управлять</button>
              <button className="btn">История оплат</button>
              <button className="btn ghost" style={{marginLeft:'auto', color:'var(--c-fg-tertiary)', borderColor:'transparent'}}>промокод</button>
            </div>
          </div>
        </section>

        {/* PIECE 8 — devices */}
        <section className="item i-dev">
          <div className="tag">устройства · 4 из 5</div>
          <h3>Где ты сейчас</h3>
          <div className="dv-list">
            <div className="dv active">
              <div className="ic"><IcLap/></div>
              <div>
                <div className="nm">MacBook Air · Safari</div>
                <div className="loc">Тбилиси · IP 5.152.•</div>
              </div>
              <div className="lc">сейчас</div>
            </div>
            <div className="dv">
              <div className="ic"><IcPhone/></div>
              <div>
                <div className="nm">iPhone 15</div>
                <div className="loc">Тбилиси · 4G</div>
              </div>
              <div className="lc">2 ч назад</div>
              <div className="x"><IcX/></div>
            </div>
            <div className="dv">
              <div className="ic"><IcTV/></div>
              <div>
                <div className="nm">LG OLED · гостиная</div>
                <div className="loc">домашний wi-fi</div>
              </div>
              <div className="lc">вчера</div>
              <div className="x"><IcX/></div>
            </div>
            <div className="dv">
              <div className="ic"><IcPhone/></div>
              <div>
                <div className="nm">iPad mini · Лёвы</div>
                <div className="loc">детский профиль</div>
              </div>
              <div className="lc">3 дня</div>
              <div className="x"><IcX/></div>
            </div>
          </div>
          <div className="dv-foot">
            <span>лимит: <b style={{color:'var(--c-fg-primary)'}}>4 из 5</b></span>
            <span className="end">выйти со всех →</span>
          </div>
        </section>

        {/* PIECE 9 — playback settings */}
        <section className="item i-play">
          <div className="tag">проигрыватель</div>
          <h3>Как смотреть</h3>
          <div className="pl-grid">
            <div className="pl-row"><span className="lbl">качество</span><span className="val">Авто <small>до 4K</small></span></div>
            <div className="pl-row"><span className="lbl">аудио</span><span className="val">Оригинал <small>en</small></span></div>
            <div className="pl-row"><span className="lbl">субтитры</span><span className="val">Русские <small>18pt</small></span></div>
            <div className="pl-row"><span className="lbl">язык сайта</span><span className="val">Русский</span></div>
            <div className="pl-row"><span className="lbl">скорость</span><span className="val">1.0×</span></div>
            <div className="pl-row"><span className="lbl">загрузки</span><span className="val">Wi-Fi только</span></div>
            <div className="pl-row toggle"><div><div className="val" style={{fontSize:13}}>Автозапуск следующей</div><div className="lbl" style={{textTransform:'none', letterSpacing:0, color:'var(--c-fg-tertiary)'}}>через 10 сек</div></div><div className="sw on"/></div>
            <div className="pl-row toggle"><div><div className="val" style={{fontSize:13}}>Пропуск заставок</div><div className="lbl" style={{textTransform:'none', letterSpacing:0, color:'var(--c-fg-tertiary)'}}>после 1-й серии</div></div><div className="sw on"/></div>
            <div className="pl-row toggle"><div><div className="val" style={{fontSize:13}}>Снижать звук ночью</div><div className="lbl" style={{textTransform:'none', letterSpacing:0, color:'var(--c-fg-tertiary)'}}>с 23:00 до 7:00</div></div><div className="sw"/></div>
          </div>
        </section>

        {/* PIECE 10 — kids / parental */}
        <section className="item i-kids">
          <div className="kid-head">
            <div className="icon">🧸</div>
            <div>
              <h3 style={{margin:0}}>Детский режим</h3>
              <div className="s">Лёва, 5 лет · ключик у тебя</div>
            </div>
            <div className="sw on" style={{marginLeft:'auto'}}/>
          </div>
          <div className="pin-dots">
            <div className="d on"/>
            <div className="d on"/>
            <div className="d on"/>
            <div className="d cur">|</div>
          </div>
          <div className="kid-opts">
            <div className="kid-opt">
              <div className="l">Максимальный возраст</div>
              <div className="v">6+ · мягко</div>
              <IcChevR/>
            </div>
            <div className="kid-opt">
              <div className="l">Время на сеанс</div>
              <div className="v">45 мин</div>
              <IcChevR/>
            </div>
            <div className="kid-opt">
              <div className="l">Сменить PIN</div>
              <div className="v">4 цифры</div>
              <IcChevR/>
            </div>
          </div>
        </section>

        {/* PIECE 11 — mika note */}
        <section className="item i-note">
          <div className="note-head">
            <div className="av"/>
            <strong>Мика</strong>
            <span>2&nbsp;мин</span>
          </div>
          <div className="note-body">
            <b>С&nbsp;днём аккаунта!</b> Ты&nbsp;со&nbsp;мной <em>3 года 2 месяца</em>. За&nbsp;это время&nbsp;— <b>747 часов</b> и&nbsp;<b>142 фильма</b>. Я&nbsp;сохранила подборку «что мы&nbsp;с&nbsp;тобой любили больше всего».
          </div>
        </section>

        {/* PIECE 12 — privacy */}
        <section className="item i-priv">
          <div className="tag">данные</div>
          <h3>Приватность</h3>
          <div className="priv-list">
            <div className="priv-row"><div className="ic"><IcHistory/></div><span>Рекомендации на основе истории</span><span className="chev"><IcChevR/></span></div>
            <div className="priv-row"><div className="ic"><IcStar/></div><span>Видимость в&nbsp;активности друзей</span><span className="chev"><IcChevR/></span></div>
            <div className="priv-row"><div className="ic"><IcDl/></div><span>Экспортировать мои данные</span><span className="chev"><IcChevR/></span></div>
            <div className="priv-row"><div className="ic"><IcX/></div><span style={{color:'var(--c-danger)'}}>Удалить аккаунт</span><span className="chev"><IcChevR/></span></div>
          </div>
        </section>

        {/* PIECE 13 — notifications */}
        <section className="item i-not">
          <div className="tag">как связываться</div>
          <h3>Уведомления</h3>
          <div className="not-grid">
            <div className="not-row"><div className="l"><b>Push</b><span className="s">новые серии, «продолжить»</span></div><div className="sw on"/></div>
            <div className="not-row"><div className="l"><b>Email</b><span className="s">дайджест раз в неделю</span></div><div className="sw on"/></div>
            <div className="not-row"><div className="l"><b>Мика-напоминалки</b><span className="s">«вы остановились на 42:17»</span></div><div className="sw on"/></div>
            <div className="not-row"><div className="l"><b>Акции и промо</b><span className="s">тёплые скидки</span></div><div className="sw"/></div>
          </div>
        </section>

      </div>

      <div className="room-foot">
        <span>Mika Watch · <b style={{color:'var(--c-fg-secondary)', fontWeight:500}}>v3.4.1</b> · тёплый релиз</span>
        <span>с нами с 2022 · 3 года 2 месяца 11 дней</span>
        <span className="danger">выйти из аккаунта</span>
      </div>
    </div>
  );
}

// ─── Mobile variants ─────────────────────────────────────────
function MobileMain() {
  return (
    <div className="mph">
      <div className="mph-nav">
        <div className="back"><IcChevL/></div>
        <h2>Профиль</h2>
        <div className="more"><IcMore/></div>
      </div>
      <div className="mph-scroll">
        <div className="mph-hero">
          <div className="mi"><MikaMini size={90}/></div>
          <div style={{flex:1}}>
            <div className="name">Аня.</div>
            <div className="nick">@anya_watches · уровень 7</div>
            <div className="plan">Тёплый семейный</div>
          </div>
        </div>
        <div className="mph-kpi">
          <div className="b"><div className="v">22.7ч</div><div className="l">неделя</div></div>
          <div className="b"><div className="v">23🔥</div><div className="l">дней подряд</div></div>
          <div className="b"><div className="v">7/12</div><div className="l">стикеров</div></div>
        </div>

        <div className="mph-section">
          <h4>Коробка стикеров <span className="c">всё →</span></h4>
          <div className="mph-stk-strip">
            <div className="s"><Emblem kind="marathon" size={42}/><div className="nm">Марафонец</div><div className="pct">100%</div></div>
            <div className="s"><Emblem kind="owl" size={42}/><div className="nm">Ночная сова</div><div className="pct">100%</div></div>
            <div className="s"><Emblem kind="heart" size={42}/><div className="nm">Доброе сердце</div><div className="pct">100%</div></div>
            <div className="s locked"><Emblem kind="director" size={42}/><div className="nm">Режиссёр</div><div className="pct">72%</div></div>
          </div>
        </div>

        <div className="mph-section">
          <h4>Семья · 4 <span className="c">управлять →</span></h4>
          <div className="mph-row"><div className="ic" style={{background:'linear-gradient(145deg, #6E7BA3, #2A2E44)', color:'#fff'}}>М</div><div className="l"><b>Миша</b> <span style={{color:'var(--c-fg-tertiary)', fontSize:11}}>взрослый</span></div><IcChevR/></div>
          <div className="mph-row"><div className="ic" style={{background:'linear-gradient(145deg, #D8A85A, #8B6B2A)'}}>🧸</div><div className="l"><b>Лёва</b> <span style={{color:'var(--c-genre-kids)', fontSize:11}}>детский · 5</span></div><IcChevR/></div>
          <div className="mph-row"><div className="ic" style={{background:'linear-gradient(145deg, #C46B88, #6a3548)', color:'#fff'}}>К</div><div className="l"><b>Катя</b> <span style={{color:'var(--c-fg-tertiary)', fontSize:11}}>подросток · 13</span></div><IcChevR/></div>
        </div>

        <div className="mph-section">
          <h4>Подписка</h4>
          <div className="mph-row"><div className="ic" style={{background:'rgba(232,148,64,.14)', color:'var(--c-accent-300)'}}>◉</div><div className="l"><b>Тёплый семейный</b> · 799 ₽ / мес<br/><span className="v">след. списание — 14 дек</span></div><IcChevR/></div>
          <div className="mph-row"><div className="ic"><IcDl/></div><div className="l"><b>История оплат</b></div><IcChevR/></div>
        </div>

        <div className="mph-section">
          <h4>Настройки воспроизведения</h4>
          <div className="mph-row"><div className="ic">HD</div><div className="l">Качество</div><span className="v">Авто</span><IcChevR/></div>
          <div className="mph-row"><div className="ic">CC</div><div className="l">Субтитры</div><span className="v">Русский</span><IcChevR/></div>
          <div className="mph-row"><div className="ic">♪</div><div className="l">Аудио</div><span className="v">Оригинал</span><IcChevR/></div>
          <div className="mph-row"><div className="ic">⏭</div><div className="l">Автозапуск</div><div className="sw on" style={{marginLeft:'auto'}}/></div>
        </div>

        <div className="mph-section" style={{background: 'linear-gradient(160deg, rgba(216,168,90,.14), rgba(23,16,11,.6))', borderColor:'rgba(216,168,90,.22)'}}>
          <h4>🧸 Детский режим <span className="c">включён</span></h4>
          <div className="mph-row"><div className="ic"><IcShield/></div><div className="l"><b>PIN</b> · 4 цифры</div><IcChevR/></div>
          <div className="mph-row"><div className="ic">⏱</div><div className="l"><b>Лимит времени</b></div><span className="v">45 мин</span><IcChevR/></div>
        </div>

        <div className="mph-section" style={{marginBottom: 28}}>
          <h4>Ещё</h4>
          <div className="mph-row"><div className="ic"><IcBell/></div><div className="l">Уведомления</div><IcChevR/></div>
          <div className="mph-row"><div className="ic"><IcHistory/></div><div className="l">Приватность и данные</div><IcChevR/></div>
          <div className="mph-row" style={{color:'var(--c-danger)'}}><div className="ic" style={{color:'var(--c-danger)'}}><IcX/></div><div className="l">Выйти из аккаунта</div></div>
        </div>
      </div>
    </div>
  );
}

function MobileSwitch() {
  return (
    <div className="mph">
      <div className="mph-nav">
        <div className="back"><IcX/></div>
        <h2>Кто смотрит?</h2>
        <div className="more" style={{fontSize:12, color:'var(--c-accent-300)', width:'auto', padding:'0 10px'}}>править</div>
      </div>
      <div className="mph-scroll" style={{padding:'20px 24px'}}>
        <div style={{display:'grid', gridTemplateColumns:'1fr 1fr', gap:20, marginTop:20}}>
          {[
            {nm:'Аня', bg:'linear-gradient(145deg, #D4A571, #7E5A2D)', lbl:'сейчас', active:true},
            {nm:'Миша', bg:'linear-gradient(145deg, #6E7BA3, #2A2E44)', lbl:'взрослый'},
            {nm:'Лёва', bg:'linear-gradient(145deg, #D8A85A, #8B6B2A)', lbl:'ребёнок · 5', kid:true, emoji:'🧸'},
            {nm:'Катя', bg:'linear-gradient(145deg, #C46B88, #6a3548)', lbl:'13'},
            {nm:'+', bg:'transparent', add:true},
          ].map((p,i)=>(
            <div key={i} style={{
              display:'flex', flexDirection:'column', alignItems:'center', gap:10,
              padding:16, borderRadius: 20,
              border: p.active?'2px solid var(--c-accent-400)':'1px solid var(--c-line)',
              background: p.active?'linear-gradient(160deg, rgba(232,148,64,.15), rgba(23,16,11,.4))':(p.add?'transparent':'var(--c-bg-raised)'),
              borderStyle: p.add?'dashed':'solid',
              boxShadow: p.active?'0 12px 28px rgba(200,100,20,.25)':'none',
            }}>
              <div style={{
                width:120, height:120, borderRadius:'28px / 34px',
                background: p.bg,
                display:'grid', placeItems:'center',
                color:'#fff', fontFamily:'var(--font-display)', fontWeight:600, fontSize: p.emoji?48:44,
                border: p.add?'1px dashed var(--c-line-strong)':'none',
                boxShadow: p.add?'none':'inset 0 -10px 20px rgba(0,0,0,.2), 0 8px 20px rgba(0,0,0,.3)',
              }}>{p.emoji || (p.add?<IcPlus s={34}/>:p.nm[0])}</div>
              <div style={{fontFamily:'var(--font-display)', fontWeight:600, fontSize:18}}>{p.add?'Добавить':p.nm}</div>
              {p.lbl && <div style={{fontSize:11, color: p.kid?'var(--c-genre-kids)':'var(--c-fg-tertiary)', textTransform:'uppercase', letterSpacing:'.1em', fontWeight:600}}>{p.lbl}</div>}
            </div>
          ))}
        </div>
        <div style={{marginTop: 30, display:'flex', gap:10, justifyContent:'center'}}>
          <button className="btn ghost" style={{fontSize:12}}>управлять профилями</button>
        </div>
        <div style={{marginTop: 24, padding:14, borderRadius: 'var(--r-lg)', background:'rgba(247,232,210,.04)', border:'1px solid var(--c-line)', display:'flex', gap:10, alignItems:'flex-start'}}>
          <div style={{flexShrink:0, width:36, height:40}}><MikaMini size={36}/></div>
          <div style={{fontSize:12, color:'var(--c-fg-secondary)', lineHeight:1.4}}>
            <b style={{color:'var(--c-fg-primary)'}}>Мика:</b> детский профиль Лёвы защищён ключиком. Я не покажу ему ничего страшного — честное-пречестное.
          </div>
        </div>
      </div>
    </div>
  );
}

// ─── Modals: sub states & parental PIN ───────────────────────
function SubState({ state }) {
  const cfg = {
    active:  { cls:'', title:'активна', price:'799 ₽', per:'/ мес', line:'Следующее списание · 14 дек, через 23 дня', bonus:<><b>Мика заметила:</b> ты смотришь чаще 6 ч в неделю. Семейный план окупается.</>, primary:'Управлять', sec:'История оплат' },
    trial:   { cls:'trial', title:'пробный', price:'0 ₽', per:'· 7 дней', line:'Закончится через 3 дня · потом 799 ₽/мес', bonus:<><b>Мика:</b> осталось три дня бесплатного уюта. Можно включить автопродление в настройках.</>, primary:'Подключить', sec:'Отменить пробу' },
    expired: { cls:'expired', title:'истекла', price:'—', per:'', line:'Была активна до 22 ноя · посмотрела 747 ч', bonus:<><b>Возвращайся:</b> твоя «полка» сохранена, 3 недосмотренных ждут. Первый месяц — минус 50%.</>, primary:'Продлить со скидкой', sec:'Напомнить позже' },
  }[state];
  return (
    <div style={{padding:40, background:'#0e0906', width:'100%', height:'100%', display:'flex', alignItems:'center', justifyContent:'center'}}>
      <div style={{width: 420}}>
        <div className={`ticket ${cfg.cls}`} style={{borderRadius:'var(--r-xl)', padding:28}}>
          <div className="sub-top">
            <h3 style={{margin:0, fontFamily:'var(--font-display)', fontWeight:600, fontSize:24}}>Тёплый билет</h3>
            <div className="badge-plan">{cfg.title}</div>
          </div>
          <div className="sub-price" style={{marginTop:18}}>{cfg.price}<span className="per"> {cfg.per}</span></div>
          <div className="sub-next">{cfg.line}</div>
          <div className="sub-bonus">{cfg.bonus}</div>
          <div className="sub-actions">
            <button className="btn primary">{cfg.primary}</button>
            <button className="btn">{cfg.sec}</button>
          </div>
        </div>
      </div>
    </div>
  );
}

function ParentalPin() {
  const [pin, setPin] = useState('••••');
  const n = pin.replace(/[^•0-9]/g,'').length;
  const keys = ['1','2','3','4','5','6','7','8','9','','0','⌫'];
  return (
    <div style={{padding:40, background:'#0e0906', width:'100%', height:'100%', display:'flex', alignItems:'center', justifyContent:'center'}}>
      <div style={{width: 380, background:'var(--c-bg-raised)', border:'1px solid var(--c-line)', borderRadius:'var(--r-xl)', padding:28}}>
        <div style={{display:'flex', alignItems:'center', gap:12, marginBottom:14}}>
          <div style={{width:48, height:48, borderRadius:14, background:'linear-gradient(160deg, #EED1A8, #B8864A)', display:'grid', placeItems:'center', fontSize:24}}>🧸</div>
          <div>
            <div style={{fontFamily:'var(--font-display)', fontWeight:600, fontSize:20}}>Ключик, пожалуйста</div>
            <div style={{fontSize:12, color:'var(--c-fg-tertiary)', marginTop:2}}>Вход в детский профиль Лёвы</div>
          </div>
        </div>
        <div style={{display:'flex', gap:10, justifyContent:'center', padding:'18px 0'}}>
          {[0,1,2,3].map(i => (
            <div key={i} style={{
              width:48, height:56, borderRadius:14,
              background: i<n?'linear-gradient(160deg, rgba(216,168,90,.3), rgba(168,108,40,.2))':'rgba(247,232,210,.04)',
              border: i===n?'1.5px solid var(--c-accent-400)':'1px solid var(--c-line-strong)',
              display:'grid', placeItems:'center',
              fontFamily:'var(--font-mono)', fontSize:28, fontWeight:600,
              boxShadow: i===n?'0 0 0 2px rgba(232,148,64,.2)':'none',
            }}>{i<n?'•':''}</div>
          ))}
        </div>
        <div style={{display:'grid', gridTemplateColumns:'repeat(3, 1fr)', gap:10, marginTop:10}}>
          {keys.map((k,i)=>(
            <button key={i} disabled={!k} style={{
              aspectRatio:'1.5/1', borderRadius:14,
              background: k?'var(--c-bg-raised-2)':'transparent',
              border: k?'1px solid var(--c-line)':'none',
              color:'var(--c-fg-primary)',
              fontFamily:'var(--font-display)', fontWeight:500, fontSize:22,
              cursor: k?'pointer':'default',
            }}>{k}</button>
          ))}
        </div>
        <div style={{marginTop:14, textAlign:'center'}}>
          <a style={{fontSize:12, color:'var(--c-fg-tertiary)'}}>забыл ключик?</a>
        </div>
        <div style={{marginTop:18, padding:12, borderRadius:'var(--r-lg)', background:'rgba(247,232,210,.04)', border:'1px solid var(--c-line)', display:'flex', gap:10, alignItems:'flex-start'}}>
          <div style={{flexShrink:0, width:32, height:36}}><MikaMini size={32}/></div>
          <div style={{fontSize:11, color:'var(--c-fg-secondary)', lineHeight:1.4}}>
            Подсказка: ключик придумала Аня. Обычно это день рождения, перевёрнутый задом наперёд.
          </div>
        </div>
      </div>
    </div>
  );
}

// ─── Canvas ──────────────────────────────────────────────────
function App() {
  return (
    <DesignCanvas>
      <DCSection
        id="desktop"
        title="Desktop · Комната"
        subtitle="Нелинейная раскладка: каждый блок — «предмет на полке». Мика — активный голос, витрина из 8 стикеров, плёнка года."
      >
        <DCArtboard id="room" label="A · Полный экран" width={1440} height={2080}>
          <Room/>
        </DCArtboard>
      </DCSection>

      <DCSection
        id="mobile"
        title="Mobile · Профиль в iOS"
        subtitle="Стек карточек + экран переключения профилей."
      >
        <DCArtboard id="m-main" label="A · Главный экран профиля" width={402} height={874}>
          <IOSDevice width={402} height={874} dark>
            <MobileMain/>
          </IOSDevice>
        </DCArtboard>
        <DCArtboard id="m-switch" label="B · Кто смотрит" width={402} height={874}>
          <IOSDevice width={402} height={874} dark>
            <MobileSwitch/>
          </IOSDevice>
        </DCArtboard>
      </DCSection>

      <DCSection
        id="sub"
        title="Подписка · 3 состояния"
        subtitle="Билет-перфорация с тремя сценариями: активна, пробная, истекла."
      >
        <DCArtboard id="s-active" label="A · Активна" width={560} height={520}>
          <SubState state="active"/>
        </DCArtboard>
        <DCArtboard id="s-trial" label="B · Trial" width={560} height={520}>
          <SubState state="trial"/>
        </DCArtboard>
        <DCArtboard id="s-expired" label="C · Истекла" width={560} height={520}>
          <SubState state="expired"/>
        </DCArtboard>
      </DCSection>

      <DCSection
        id="pin"
        title="Родительский PIN"
        subtitle="Модал для входа в детский профиль Лёвы."
      >
        <DCArtboard id="pin" label="A · Ключик" width={560} height={680}>
          <ParentalPin/>
        </DCArtboard>
      </DCSection>
    </DesignCanvas>
  );
}

ReactDOM.createRoot(document.getElementById('root')).render(<App/>);
