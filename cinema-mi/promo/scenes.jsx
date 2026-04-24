// Mika Watch — 30s vertical promo (1080x1920)
// Scenes:
//  0.0 – 3.5  Night → pulse wakes Mika
//  3.5 – 7.5  Mika greets + speech bubble «вечер.»
//  7.5 – 13   "Continue watching" card slides in; progress fills
//  13 – 18    Poster carousel scrolls; mood chips pop
//  18 – 23    Player HUD expands; timecode ticks
//  23 – 27    Logo reveal (squircle mark + wordmark)
//  27 – 30    QR + URL; Mika waves & winks

// ────────────────────────────────────────────────────────────────
// Shared atmospheric layer — warm backdrop, orbs, motes, grain, letterbox
// ────────────────────────────────────────────────────────────────
function Atmosphere() {
  const t = useTime();
  // Warm tint intensifies after wakeup (≈3.5s)
  const warm = interpolate([0, 3.5, 6, 30], [0.4, 0.55, 0.9, 1], Easing.easeInOutCubic)(t);

  return (
    <div style={{ position:'absolute', inset:0, overflow:'hidden' }}>
      {/* base gradient */}
      <div style={{ position:'absolute', inset:0,
        background: 'linear-gradient(160deg, #2a1d14 0%, #17100B 55%, #0E0906 100%)',
        opacity: 1
      }}/>
      {/* amber wash that brightens */}
      <div style={{ position:'absolute', inset:0,
        background: 'radial-gradient(circle at 65% 30%, rgba(232,148,64,0.28) 0 20%, transparent 45%)',
        opacity: warm,
        transition: 'opacity 200ms linear',
      }}/>
      <div style={{ position:'absolute', inset:0,
        background: 'radial-gradient(circle at 22% 80%, rgba(196,107,136,0.18) 0 22%, transparent 45%)',
        opacity: warm,
      }}/>

      {/* drifting orbs */}
      <Orb x={-160} y={-200} size={560} color="#DE7A22" delay={0}  />
      <Orb x={760}  y={1600} size={660} color="#C46B88" delay={-8} />
      <Orb x={500}  y={900}  size={380} color="#F0B168" delay={-4} op={0.25} />

      {/* film-grain */}
      <div style={{
        position:'absolute', inset:0, pointerEvents:'none',
        opacity: 0.08, mixBlendMode: 'overlay',
        backgroundImage:
          'repeating-radial-gradient(circle at 20% 30%, rgba(247,232,210,1) 0 1px, transparent 1px 3px),' +
          'repeating-radial-gradient(circle at 70% 80%, rgba(247,232,210,1) 0 1px, transparent 1px 3px)',
        backgroundSize: '4px 4px, 7px 7px',
        transform: `translate(${Math.sin(t*13)*3}px, ${Math.cos(t*11)*3}px)`
      }}/>

      {/* dust motes */}
      <Motes count={14} />

      {/* letterbox bars */}
      <div style={{position:'absolute', top:0, left:0, right:0, height:44, background:'#050302', zIndex:10}}/>
      <div style={{position:'absolute', bottom:0, left:0, right:0, height:44, background:'#050302', zIndex:10}}/>
    </div>
  );
}

function Orb({ x, y, size, color, delay=0, op=0.45 }) {
  const t = useTime() + delay;
  const dx = Math.sin(t * 0.35) * 60;
  const dy = Math.cos(t * 0.28) * 40;
  const s  = 1 + Math.sin(t * 0.4) * 0.08;
  return (
    <div style={{
      position:'absolute', left:x, top:y,
      width:size, height:size, borderRadius:'50%',
      background: color, opacity: op,
      filter:'blur(80px)',
      transform: `translate(${dx}px, ${dy}px) scale(${s})`,
    }}/>
  );
}

function Motes({ count }) {
  const t = useTime();
  const motes = React.useMemo(() =>
    Array.from({length: count}, (_, i) => ({
      x: (i * 73) % 100,
      dly: (i * 1.7) % 6,
      spd: 6 + (i % 4) * 1.3,
      size: 2 + (i % 3),
    })), [count]);
  return (
    <>
      {motes.map((m, i) => {
        const cyc = ((t + m.dly) % m.spd) / m.spd; // 0..1
        const opacity = Math.sin(cyc * Math.PI) * 0.7;
        const yTop = (1 - cyc) * 1920 - 40;
        return (
          <div key={i} style={{
            position:'absolute',
            left: `${m.x}%`, top: yTop,
            width: m.size, height: m.size,
            background: '#F6CE97',
            borderRadius: '50%',
            opacity,
            filter:'blur(0.6px)',
          }}/>
        );
      })}
    </>
  );
}

// ────────────────────────────────────────────────────────────────
// Mika — SVG mascot with configurable pose
// ────────────────────────────────────────────────────────────────
function Mika({ x=0, y=0, size=260, pose='idle', rotate=0, opacity=1 }) {
  const t = useTime();
  // Gentle breathing + blink
  const breath = 1 + Math.sin(t*2.1) * 0.02;
  const blink = (Math.sin(t*1.3 + 1) > 0.97) ? 0.12 : 1;

  // Pose mods
  let armL = 0, armR = 0, tilt = 0, eyeScale = 1, mouthW = 24, mouthH = 10;
  if (pose === 'sleep')  { tilt = -6; eyeScale = 0.05; mouthH = 4; }
  if (pose === 'wake')   { eyeScale = 1.15; mouthH = 14; tilt = 2 + Math.sin(t*4)*2; }
  if (pose === 'wave')   { armR = -40 + Math.sin(t*6)*22; mouthW = 28; }
  if (pose === 'excited'){ armL = -14; armR = -24 + Math.sin(t*8)*10; eyeScale = 1.2; mouthH = 16; tilt = Math.sin(t*5)*3; }
  if (pose === 'wink')   { mouthW = 30; mouthH = 12; }

  const winkL = pose === 'wink' ? 0.08 : blink;
  const winkR = pose === 'wink' ? 1    : blink;

  return (
    <div style={{
      position:'absolute', left:x, top:y, width:size, height:size,
      transform: `rotate(${rotate + tilt}deg) scale(${breath})`,
      transformOrigin: 'center',
      opacity,
      willChange:'transform, opacity',
    }}>
      <svg viewBox="0 0 260 260" width={size} height={size}>
        <defs>
          <linearGradient id="mika-body" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0" stopColor="#F0A554"/>
            <stop offset="1" stopColor="#C86414"/>
          </linearGradient>
          <radialGradient id="mika-glow" cx="0.5" cy="0.45" r="0.6">
            <stop offset="0"   stopColor="rgba(246,206,151,0.55)"/>
            <stop offset="1"   stopColor="rgba(246,206,151,0)"/>
          </radialGradient>
        </defs>

        {/* soft glow */}
        <ellipse cx="130" cy="140" rx="120" ry="110" fill="url(#mika-glow)"/>

        {/* tuft */}
        <path d="M108 42 Q118 18 132 36 Q142 14 156 38 Q168 22 176 46"
              stroke="#F6CE97" strokeWidth="12" strokeLinecap="round" fill="none"/>

        {/* body — squircle */}
        <path d="M40 70
                 Q40 40 80 40
                 L180 40
                 Q220 40 220 80
                 L220 190
                 Q220 230 170 230
                 L90 230
                 Q40 230 40 190 Z"
              fill="url(#mika-body)"
              stroke="rgba(0,0,0,0.25)" strokeWidth="1.5"/>

        {/* belly highlight */}
        <path d="M72 150 Q130 180 188 150 Q188 210 130 214 Q72 210 72 150 Z" fill="rgba(255,255,255,0.08)"/>

        {/* arms */}
        <g transform={`translate(44 145) rotate(${armL})`} style={{ transformOrigin:'0 0' }}>
          <rect x="-12" y="-6" width="26" height="34" rx="12" fill="#C86414"/>
        </g>
        <g transform={`translate(216 145) rotate(${armR})`} style={{ transformOrigin:'0 0' }}>
          <rect x="-14" y="-6" width="26" height="34" rx="12" fill="#C86414"/>
        </g>

        {/* eye backs — film-frame squircles */}
        <rect x="68"  y="98" width="54" height="62" rx="20" ry="24" fill="#1a120c"/>
        <rect x="138" y="98" width="54" height="62" rx="20" ry="24" fill="#1a120c"/>

        {/* film perforation dots */}
        {[0,1,2,3].map(i => (
          <React.Fragment key={i}>
            <rect x={72}  y={103 + i*14} width="4" height="4" rx="1" fill="#F6CE97"/>
            <rect x={114} y={103 + i*14} width="4" height="4" rx="1" fill="#F6CE97"/>
            <rect x={142} y={103 + i*14} width="4" height="4" rx="1" fill="#F6CE97"/>
            <rect x={184} y={103 + i*14} width="4" height="4" rx="1" fill="#F6CE97"/>
          </React.Fragment>
        ))}

        {/* pupils */}
        <g transform={`translate(95 129) scale(${eyeScale} ${eyeScale * winkL})`} style={{transformOrigin:'center'}}>
          <circle r="8" fill="#F7E8D2"/>
          <circle r="3" cx="2" cy="-2" fill="#fff"/>
        </g>
        <g transform={`translate(165 129) scale(${eyeScale} ${eyeScale * winkR})`} style={{transformOrigin:'center'}}>
          <circle r="8" fill="#F7E8D2"/>
          <circle r="3" cx="2" cy="-2" fill="#fff"/>
        </g>

        {/* cheeks */}
        <circle cx="82"  cy="175" r="10" fill="rgba(196,107,136,0.45)"/>
        <circle cx="178" cy="175" r="10" fill="rgba(196,107,136,0.45)"/>

        {/* mouth */}
        <rect x={130 - mouthW/2} y="188" width={mouthW} height={mouthH} rx={mouthH/2} fill="#1a120c"/>

        {/* focus dot — the amber pip */}
        <circle cx="210" cy="72" r="6" fill="#F6CE97">
          <animate attributeName="opacity" values="1;0.4;1" dur="1.8s" repeatCount="indefinite"/>
        </circle>
      </svg>
    </div>
  );
}

// ────────────────────────────────────────────────────────────────
// Speech bubble — tail bottom-left, appears near Mika
// ────────────────────────────────────────────────────────────────
function Bubble({ x, y, children, tail='bl', maxW=560, kicker }) {
  return (
    <div style={{
      position:'absolute', left:x, top:y, width:maxW,
      padding:'26px 32px',
      background:'rgba(14,9,6,0.92)',
      backdropFilter:'blur(18px)',
      border:'1px solid rgba(247,232,210,0.2)',
      borderRadius:32,
      boxShadow:'0 26px 60px rgba(0,0,0,0.6)',
      color:'#F7E8D2',
      fontFamily:'General Sans',
    }}>
      {kicker && <div style={{
        fontFamily:'JetBrains Mono', fontSize:18, letterSpacing:'0.12em',
        textTransform:'uppercase', color:'#F0A554', marginBottom:8,
      }}>{kicker}</div>}
      <div style={{ fontFamily:'Recoleta', fontWeight:600, fontSize:46, lineHeight:1.08, letterSpacing:'-0.02em' }}>
        {children}
      </div>
      {/* tail */}
      <div style={{
        position:'absolute',
        ...(tail==='bl' ? { bottom: -12, left: 46 } : { bottom: -12, right: 46 }),
        width:24, height:24,
        background:'rgba(14,9,6,0.92)',
        borderRight: tail==='bl' ? 'none' : '1px solid rgba(247,232,210,0.2)',
        borderLeft:  tail==='bl' ? '1px solid rgba(247,232,210,0.2)' : 'none',
        borderBottom:'1px solid rgba(247,232,210,0.2)',
        transform: tail==='bl' ? 'rotate(-45deg)' : 'rotate(45deg)',
      }}/>
    </div>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 1: Night — dark, breathing, a slow amber pulse wakes Mika
// ────────────────────────────────────────────────────────────────
function SceneNight() {
  const { localTime } = useSprite();
  // Pulse rings after 1.5s
  const pulseT = Math.max(0, localTime - 1.5);
  const pulseA = (pulseT % 1.2) / 1.2;
  const ringOp = Math.max(0, 1 - pulseA) * 0.55;
  const ringR  = 80 + pulseA * 220;

  // Mika sleeps, then wakes at ~2.8s (inside scene)
  const pose = localTime < 2.9 ? 'sleep' : 'wake';

  return (
    <>
      {/* pulse rings */}
      {pulseT > 0 && (
        <svg style={{position:'absolute', inset:0, width:'100%', height:'100%', zIndex:2}} viewBox="0 0 1080 1920">
          <circle cx="540" cy="960" r={ringR} fill="none" stroke="#F0A554" strokeWidth="3" opacity={ringOp}/>
          <circle cx="540" cy="960" r={ringR*0.6} fill="none" stroke="#E89440" strokeWidth="2" opacity={ringOp*0.7}/>
        </svg>
      )}

      <Mika x={410} y={830} size={260} pose={pose} />

      {/* tiny status caption */}
      <div style={{
        position:'absolute', left:80, bottom:120, zIndex:5,
        fontFamily:'JetBrains Mono', fontSize:22, letterSpacing:'0.16em',
        textTransform:'uppercase', color:'rgba(247,232,210,0.45)',
      }}>
        · тихо ·
      </div>
    </>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 2: Mika greets — wave + bubble "вечер."
// ────────────────────────────────────────────────────────────────
function SceneGreet() {
  const { localTime, progress } = useSprite();
  // Bubble appears at 0.6s
  const bubbleOpacity = interpolate([0, 0.6, 1.1], [0, 0, 1], Easing.easeOutCubic)(localTime);
  const bubbleY = interpolate([0, 0.6, 1.1], [1200, 1200, 1150], Easing.easeOutBack)(localTime);

  return (
    <>
      <Mika x={120} y={560} size={320} pose="wave" />
      <div style={{ position:'absolute', left:240, top:bubbleY, opacity:bubbleOpacity }}>
        <Bubble x={0} y={0} tail="bl" kicker="мика">
          <span style={{fontStyle:'italic', color:'#F0A554'}}>Вечер.</span><br/>
          Я нашёл тебе<br/>кое-что.
        </Bubble>
      </div>
    </>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 3: "Continue watching" card — slides up, progress fills
// ────────────────────────────────────────────────────────────────
function SceneContinue() {
  const { localTime } = useSprite();
  const slideY = interpolate([0, 0.9], [1920, 540], Easing.easeOutCubic)(localTime);
  const progressPct = interpolate([1.2, 4.8], [32, 64], Easing.easeInOutCubic)(localTime);

  return (
    <>
      {/* Mika peeks from left */}
      <Mika x={-60} y={1180} size={200} pose="idle" rotate={-6}/>

      <div style={{
        position:'absolute', left:80, top:slideY, width:920,
        background:'rgba(29,20,14,0.94)',
        border:'1px solid rgba(247,232,210,0.12)',
        borderRadius:32,
        padding:32,
        boxShadow:'0 40px 100px rgba(0,0,0,0.7)',
        fontFamily:'General Sans',
        color:'#F7E8D2',
      }}>
        <div style={{
          fontFamily:'JetBrains Mono', fontSize:18, letterSpacing:'0.14em',
          textTransform:'uppercase', color:'#F0A554', marginBottom:16,
        }}>Продолжить просмотр</div>

        <div style={{ display:'flex', gap:24, alignItems:'center' }}>
          {/* poster */}
          <div style={{
            width:180, height:260, borderRadius:18,
            background: 'linear-gradient(155deg, #6a3a1b 0%, #2a1810 100%)',
            position:'relative', overflow:'hidden', flexShrink:0,
          }}>
            <div style={{position:'absolute', inset:0,
              background:'radial-gradient(circle at 60% 30%, rgba(246,206,151,0.35) 0 30%, transparent 60%)'}}/>
            <div style={{position:'absolute', left:14, top:16,
              fontFamily:'JetBrains Mono', fontSize:11, letterSpacing:'0.12em',
              color:'rgba(247,232,210,0.6)', textTransform:'uppercase'}}>2025 · драма</div>
            <div style={{position:'absolute', left:14, right:14, bottom:18,
              fontFamily:'Recoleta', fontWeight:600, fontSize:28, lineHeight:0.95,
              letterSpacing:'-0.02em'}}>Радио-<br/>молчание</div>
          </div>

          <div style={{flex:1}}>
            <div style={{fontFamily:'Recoleta', fontWeight:600, fontSize:44, lineHeight:1, letterSpacing:'-0.02em'}}>
              Радиомолчание
            </div>
            <div style={{fontSize:20, color:'rgba(247,232,210,0.7)', marginTop:10}}>
              на 42:17 из 1:48:00
            </div>

            {/* progress */}
            <div style={{marginTop:26, height:8, background:'rgba(247,232,210,0.1)', borderRadius:999, overflow:'hidden'}}>
              <div style={{
                width:`${progressPct}%`, height:'100%',
                background:'linear-gradient(90deg, #E89440, #C86414)',
                borderRadius:999,
                boxShadow:'0 0 12px rgba(232,148,64,0.5)',
                transition:'none',
              }}/>
            </div>

            {/* play button */}
            <div style={{
              marginTop:22, display:'inline-flex', alignItems:'center', gap:14,
              padding:'14px 26px 14px 20px', borderRadius:999,
              background:'linear-gradient(180deg, #E89440, #C86414)',
              color:'#1a120c', fontWeight:600, fontSize:20,
              boxShadow:'0 10px 24px rgba(200,100,20,0.5)',
            }}>
              <svg width="20" height="20" viewBox="0 0 20 20"><path d="M5 3l12 7-12 7V3z" fill="currentColor"/></svg>
              Продолжить
            </div>
          </div>
        </div>
      </div>
    </>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 4: Poster carousel + mood chips
// ────────────────────────────────────────────────────────────────
const POSTERS = [
  { title: 'Тёплый ветер',    year:'2024', genre:'роман', g:'155deg, #4e2a18, #17100B' },
  { title: 'Поздний трамвай', year:'2023', genre:'драма', g:'145deg, #5c2a45, #1a0d18' },
  { title: 'Письма с моря',   year:'2025', genre:'инди',  g:'165deg, #6a4018, #1f1610' },
  { title: 'Абажур',          year:'2024', genre:'комедия', g:'155deg, #7c5e28, #251a10' },
  { title: 'Запах хлеба',     year:'2022', genre:'док',    g:'150deg, #3d2c20, #130d09' },
  { title: 'Снегопад',        year:'2025', genre:'драма',  g:'160deg, #385066, #0d1520' },
];

function ScenePosters() {
  const { localTime } = useSprite();
  // carousel drifts left
  const drift = -localTime * 180;

  // chips pop-in at specific times
  const chips = ['уютно', 'осень', 'тихо', 'медленно'];

  return (
    <>
      {/* Kicker */}
      <div style={{
        position:'absolute', top:240, left:80,
        fontFamily:'JetBrains Mono', fontSize:20, letterSpacing:'0.14em',
        textTransform:'uppercase', color:'#F0A554',
      }}>Новое в каталоге</div>
      <div style={{
        position:'absolute', top:280, left:80, maxWidth:820,
        fontFamily:'Recoleta', fontWeight:600, fontSize:56, lineHeight:1,
        color:'#F7E8D2', letterSpacing:'-0.02em',
      }}>Мика знает,<br/>что ты ищешь.</div>

      {/* Carousel */}
      <div style={{ position:'absolute', top:620, left:0, right:0, height:460, overflow:'hidden' }}>
        <div style={{ display:'flex', gap:28, paddingLeft:80, transform:`translateX(${drift}px)` }}>
          {POSTERS.concat(POSTERS).map((p, i) => (
            <Poster key={i} {...p}/>
          ))}
        </div>
      </div>

      {/* chips */}
      <div style={{ position:'absolute', top:1180, left:80, right:80, display:'flex', flexWrap:'wrap', gap:14 }}>
        {chips.map((c, i) => {
          const startT = 0.4 + i * 0.25;
          const o = interpolate([startT, startT+0.35], [0, 1], Easing.easeOutBack)(localTime);
          const y = interpolate([startT, startT+0.35], [24, 0], Easing.easeOutBack)(localTime);
          const emph = i === 1;
          return (
            <div key={c} style={{
              opacity:o, transform:`translateY(${y}px)`,
              padding:'14px 24px', borderRadius:999,
              background: emph ? 'linear-gradient(180deg, #E89440, #C86414)' : 'rgba(14,9,6,0.7)',
              color: emph ? '#1a120c' : '#F7E8D2',
              border: emph ? 'none' : '1px solid rgba(247,232,210,0.15)',
              fontWeight:500, fontSize:24,
              boxShadow: emph ? '0 10px 24px rgba(200,100,20,0.45)' : 'none',
            }}>#{c}</div>
          );
        })}
      </div>

      {/* Mika at corner, ticking eyes */}
      <Mika x={820} y={1320} size={180} pose="excited"/>
    </>
  );
}

function Poster({ title, year, genre, g }) {
  return (
    <div style={{
      flexShrink:0, width:300, height:440,
      borderRadius:22, overflow:'hidden',
      background:`linear-gradient(${g})`,
      position:'relative',
      boxShadow:'0 20px 48px rgba(0,0,0,0.5)',
      border:'1px solid rgba(247,232,210,0.08)',
    }}>
      <div style={{position:'absolute', inset:0,
        background:'radial-gradient(circle at 55% 30%, rgba(246,206,151,0.28) 0 28%, transparent 60%)'}}/>
      <div style={{position:'absolute', left:22, top:22,
        fontFamily:'JetBrains Mono', fontSize:13, letterSpacing:'0.12em',
        textTransform:'uppercase', color:'rgba(247,232,210,0.6)'}}>{year} · {genre}</div>
      <div style={{position:'absolute', left:22, right:22, bottom:28,
        fontFamily:'Recoleta', fontWeight:600, fontSize:36, lineHeight:0.95,
        color:'#F7E8D2', letterSpacing:'-0.02em'}}>{title}</div>
    </div>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 5: Player HUD expands
// ────────────────────────────────────────────────────────────────
function ScenePlayer() {
  const { localTime, duration } = useSprite();
  const open = interpolate([0, 0.7], [0, 1], Easing.easeOutCubic)(localTime);
  // Timecode ticking
  const sec = Math.floor(localTime * 10) + 2537;
  const h = Math.floor(sec/3600);
  const m = Math.floor((sec%3600)/60);
  const s = sec % 60;
  const tc = `${String(h).padStart(2,'0')}:${String(m).padStart(2,'0')}:${String(s).padStart(2,'0')}`;
  const progressPct = 38 + localTime * 2.5;

  return (
    <div style={{position:'absolute', inset:0}}>
      {/* Backdrop dim */}
      <div style={{position:'absolute', inset:0, background:'rgba(5,3,2,0.75)', opacity:open}}/>

      {/* Full-bleed film frame */}
      <div style={{
        position:'absolute',
        left:`${(1-open)*50}%`, right:`${(1-open)*50}%`,
        top:`${180 + (1-open)*400}px`, bottom:`${180 + (1-open)*400}px`,
        background:'linear-gradient(160deg, #3a1d10 0%, #0E0906 100%)',
        overflow:'hidden', borderRadius: 18 + (1-open)*30,
        boxShadow:'0 40px 100px rgba(0,0,0,0.8)',
        border:'1px solid rgba(247,232,210,0.12)',
      }}>
        {/* Fake film scene — warm glow + silhouette */}
        <div style={{position:'absolute', inset:0,
          background:'radial-gradient(ellipse at 65% 45%, rgba(246,206,151,0.55) 0 25%, transparent 60%)'}}/>
        <div style={{position:'absolute', bottom:'15%', left:'30%', right:'30%', height:'35%',
          background:'radial-gradient(ellipse at center top, rgba(10,6,4,0.85) 0 40%, transparent 70%)'}}/>

        {/* HUD top */}
        <div style={{ position:'absolute', top:28, left:32, right:32,
          display:'flex', justifyContent:'space-between', alignItems:'center', opacity:open,
          fontFamily:'JetBrains Mono', fontSize:18, color:'rgba(247,232,210,0.75)',
          letterSpacing:'0.12em', textTransform:'uppercase',
        }}>
          <div>Радиомолчание</div>
          <div style={{display:'flex', alignItems:'center', gap:10}}>
            <span style={{width:10, height:10, background:'#E89440', borderRadius:'50%',
              boxShadow:'0 0 12px #E89440'}}/>
            live · 4K · HDR
          </div>
        </div>

        {/* Timecode bottom */}
        <div style={{position:'absolute', left:32, right:32, bottom:32, opacity:open}}>
          <div style={{
            fontFamily:'JetBrains Mono', fontSize:28, color:'#F6CE97',
            letterSpacing:'0.08em', marginBottom:14, fontVariantNumeric:'tabular-nums',
          }}>{tc} / 01:48:00</div>
          <div style={{height:6, background:'rgba(247,232,210,0.15)', borderRadius:999, overflow:'hidden'}}>
            <div style={{width:`${progressPct}%`, height:'100%',
              background:'linear-gradient(90deg, #E89440, #C86414)',
              boxShadow:'0 0 12px rgba(232,148,64,0.6)'}}/>
          </div>
        </div>
      </div>
    </div>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 6: Logo reveal — squircle mark draws, wordmark slides in
// ────────────────────────────────────────────────────────────────
function SceneLogo() {
  const { localTime } = useSprite();
  // mark scales in
  const markS = interpolate([0, 0.7], [0, 1], Easing.easeOutBack)(localTime);
  // dot lights up
  const dotO = interpolate([0.6, 1.0], [0, 1], Easing.easeOutCubic)(localTime);
  // wordmark slides
  const wordO = interpolate([0.7, 1.2], [0, 1], Easing.easeOutCubic)(localTime);
  const wordY = interpolate([0.7, 1.2], [40, 0],  Easing.easeOutCubic)(localTime);
  // sublabel
  const subO  = interpolate([1.4, 1.9], [0, 1], Easing.easeOutCubic)(localTime);

  return (
    <div style={{position:'absolute', inset:0, display:'flex', flexDirection:'column',
      alignItems:'center', justifyContent:'center', gap:40}}>
      {/* mark */}
      <div style={{
        width:260, height:260,
        borderRadius:'44px / 50px',
        background:'linear-gradient(160deg, #E89440, #A64E0D)',
        transform:`scale(${markS})`,
        display:'grid', placeItems:'center', position:'relative',
        boxShadow:'inset 0 2px 0 rgba(255,255,255,0.25), 0 30px 60px rgba(200,100,20,0.5)',
      }}>
        <div style={{width:96, height:96, background:'#0E0906', borderRadius:22}}/>
        {/* amber focus pip */}
        <div style={{
          position:'absolute', right:32, bottom:32,
          width:28, height:28, borderRadius:'50%',
          background:'#F6CE97', opacity:dotO,
          boxShadow:'0 0 28px #F0A554',
        }}/>
      </div>

      {/* wordmark */}
      <div style={{
        opacity:wordO, transform:`translateY(${wordY}px)`,
        fontFamily:'Recoleta', fontWeight:600, fontSize:120,
        letterSpacing:'-0.035em', color:'#F7E8D2',
      }}>
        Mika Watch
      </div>

      {/* slogan */}
      <div style={{ opacity:subO,
        fontFamily:'General Sans', fontSize:38, color:'rgba(247,232,210,0.75)',
        letterSpacing:'-0.01em',
      }}>
        кино, которое ждёт.
      </div>
    </div>
  );
}

// ────────────────────────────────────────────────────────────────
// SCENE 7: QR + URL + Mika waves & winks
// ────────────────────────────────────────────────────────────────
function SceneCTA() {
  const { localTime } = useSprite();
  const qrO = interpolate([0, 0.6], [0, 1], Easing.easeOutBack)(localTime);
  const qrS = interpolate([0, 0.6], [0.6, 1], Easing.easeOutBack)(localTime);
  const urlO = interpolate([0.4, 0.9], [0, 1], Easing.easeOutCubic)(localTime);

  // Mika pose: wave first second, then wink
  const pose = localTime < 1.5 ? 'wave' : 'wink';

  return (
    <div style={{position:'absolute', inset:0}}>
      {/* mika top */}
      <Mika x={410} y={340} size={260} pose={pose}/>

      {/* QR card */}
      <div style={{
        position:'absolute', left:'50%', top:820,
        transform:`translateX(-50%) scale(${qrS})`, opacity:qrO,
        width:520,
        background:'rgba(247,232,210,0.97)',
        borderRadius:36, padding:36,
        boxShadow:'0 40px 100px rgba(0,0,0,0.7)',
      }}>
        <QRDecorative/>
      </div>

      {/* URL + slogan below */}
      <div style={{
        position:'absolute', left:0, right:0, bottom:180,
        textAlign:'center', opacity:urlO,
      }}>
        <div style={{
          fontFamily:'JetBrains Mono', fontSize:28, letterSpacing:'0.14em',
          textTransform:'uppercase', color:'#F0A554', marginBottom:18,
        }}>mikawatch.ru</div>
        <div style={{
          fontFamily:'Recoleta', fontWeight:600, fontSize:54, color:'#F7E8D2',
          letterSpacing:'-0.02em', lineHeight:1.02,
        }}>7 дней тепла —<br/><span style={{fontStyle:'italic', color:'#F0A554'}}>бесплатно.</span></div>
      </div>
    </div>
  );
}

function QRDecorative() {
  // Generate a fake QR pattern, stable
  const N = 19;
  const pattern = React.useMemo(() => {
    let seed = 2026;
    const rng = () => {
      seed = (seed * 1664525 + 1013904223) >>> 0;
      return seed / 0xFFFFFFFF;
    };
    const cells = [];
    for (let y = 0; y < N; y++) {
      for (let x = 0; x < N; x++) {
        const corner = (x<4 && y<4) || (x>N-5 && y<4) || (x<4 && y>N-5);
        const centre = (x>=8 && x<=10 && y>=8 && y<=10);
        cells.push(!corner && !centre && rng() > 0.52);
      }
    }
    return cells;
  }, []);

  return (
    <div style={{position:'relative', width:'100%', aspectRatio:'1'}}>
      <div style={{
        width:'100%', height:'100%', display:'grid',
        gridTemplateColumns:`repeat(${N}, 1fr)`, gridTemplateRows:`repeat(${N}, 1fr)`, gap:2,
      }}>
        {pattern.map((on, i) => (
          <div key={i} style={{background: on ? '#0E0906' : 'transparent', borderRadius:2}}/>
        ))}
      </div>
      {/* corners */}
      {['tl','tr','bl'].map(c => (
        <div key={c} style={{
          position:'absolute',
          width: '18%', height:'18%',
          background:'#0E0906',
          borderRadius:14,
          ...(c==='tl' ? {top:0, left:0}      : {}),
          ...(c==='tr' ? {top:0, right:0}     : {}),
          ...(c==='bl' ? {bottom:0, left:0}   : {}),
        }}>
          <div style={{
            position:'absolute', inset:'20%',
            background:'#F7E8D2', borderRadius:8,
          }}>
            <div style={{
              position:'absolute', inset:'20%',
              background:'#0E0906', borderRadius:4,
            }}/>
          </div>
        </div>
      ))}
      {/* centre logo */}
      <div style={{
        position:'absolute', left:'50%', top:'50%', transform:'translate(-50%, -50%)',
        width:90, height:90, borderRadius:22,
        background:'linear-gradient(160deg, #E89440, #C86414)',
        display:'grid', placeItems:'center',
        boxShadow:'0 0 0 10px #F7E8D2',
      }}>
        <div style={{width:28, height:28, background:'#0E0906', borderRadius:7}}/>
      </div>
    </div>
  );
}

// ────────────────────────────────────────────────────────────────
// Chrome — subtle safe-area brand line & progress dots
// ────────────────────────────────────────────────────────────────
function Chrome() {
  const t = useTime();
  const total = 30;
  const p = (t / total) * 100;
  return (
    <>
      {/* top thin brand bar */}
      <div style={{
        position:'absolute', top:56, left:80, zIndex:20,
        display:'flex', alignItems:'center', gap:10,
      }}>
        <div style={{
          width:26, height:26, borderRadius:'9px / 10px',
          background:'linear-gradient(160deg, #E89440, #C86414)',
          display:'grid', placeItems:'center',
          boxShadow:'0 0 0 1px rgba(247,232,210,0.2), 0 4px 10px rgba(200,100,20,0.5)',
        }}>
          <div style={{width:10, height:10, background:'#0E0906', borderRadius:3}}/>
        </div>
        <div style={{fontFamily:'Recoleta', fontWeight:600, fontSize:22, color:'#F7E8D2', letterSpacing:'-0.02em'}}>
          Mika Watch
        </div>
      </div>

      {/* timeline dots at bottom */}
      <div style={{position:'absolute', bottom:64, left:80, right:80, zIndex:20,
        height:3, background:'rgba(247,232,210,0.12)', borderRadius:999}}>
        <div style={{width:`${p}%`, height:'100%',
          background:'linear-gradient(90deg, #E89440, #C86414)', borderRadius:999}}/>
      </div>
    </>
  );
}

// ────────────────────────────────────────────────────────────────
// Master composition
// ────────────────────────────────────────────────────────────────
function PromoScenes() {
  return (
    <>
      <Atmosphere/>

      <Sprite start={0}   end={3.5} >{() => <SceneNight/>}</Sprite>
      <Sprite start={3.5} end={7.5} >{() => <SceneGreet/>}</Sprite>
      <Sprite start={7.5} end={13}  >{() => <SceneContinue/>}</Sprite>
      <Sprite start={13}  end={18}  >{() => <ScenePosters/>}</Sprite>
      <Sprite start={18}  end={23}  >{() => <ScenePlayer/>}</Sprite>
      <Sprite start={23}  end={27}  >{() => <SceneLogo/>}</Sprite>
      <Sprite start={27}  end={30}  >{() => <SceneCTA/>}</Sprite>

      <Chrome/>
    </>
  );
}

Object.assign(window, { PromoScenes });
