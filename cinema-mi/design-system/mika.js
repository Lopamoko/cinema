/* ==========================================================================
   MIKA — Mika Watch mascot
   Squircle creature, copper-amber body, two big film-frame eyes, caramel tuft.
   Pure CSS/SVG so it can breathe, blink, wave, hold items, react to hover.

   Usage:
     <div class="mika" data-state="idle|wave|watching|eating|sleeping|excited|sad"
          data-size="sm|md|lg|xl"></div>
     <script src="mika.js"></script>
   ========================================================================== */

(function () {
  const SVG = `
<svg viewBox="0 0 200 220" xmlns="http://www.w3.org/2000/svg" class="mika-svg" aria-hidden="true">
  <defs>
    <!-- body gradient -->
    <linearGradient id="mika-body" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%"  stop-color="#F0B168"/>
      <stop offset="55%" stop-color="#DE7A22"/>
      <stop offset="100%" stop-color="#A64E0D"/>
    </linearGradient>
    <linearGradient id="mika-belly" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#FBE9CE"/>
      <stop offset="100%" stop-color="#EED1A8"/>
    </linearGradient>
    <radialGradient id="mika-cheek" cx="50%" cy="50%" r="50%">
      <stop offset="0%" stop-color="#F28A5A" stop-opacity="0.85"/>
      <stop offset="100%" stop-color="#F28A5A" stop-opacity="0"/>
    </radialGradient>
    <!-- subtle squircle inner shadow -->
    <filter id="mika-soft" x="-10%" y="-10%" width="120%" height="120%">
      <feGaussianBlur stdDeviation="1.2"/>
    </filter>
  </defs>

  <!-- shadow on ground -->
  <ellipse class="mika-shadow" cx="100" cy="205" rx="54" ry="6" fill="#000" opacity="0.35"/>

  <!-- BODY GROUP — bobs on idle -->
  <g class="mika-body-group">

    <!-- tail tuft (caramel) -->
    <g class="mika-tail">
      <path d="M 160 145 Q 185 135 180 115 Q 170 125 158 135 Z" fill="#B8864A"/>
      <path d="M 162 146 Q 182 138 178 120" fill="none" stroke="#7E5A2D" stroke-width="2.5" stroke-linecap="round"/>
    </g>

    <!-- feet -->
    <g class="mika-feet">
      <ellipse cx="78"  cy="195" rx="15" ry="9" fill="#7E3808"/>
      <ellipse cx="122" cy="195" rx="15" ry="9" fill="#7E3808"/>
    </g>

    <!-- body: squircle -->
    <path class="mika-torso"
          d="M 40 130
             C 40 100, 55 80, 100 80
             C 145 80, 160 100, 160 130
             C 160 175, 140 195, 100 195
             C 60 195, 40 175, 40 130 Z"
          fill="url(#mika-body)"/>

    <!-- belly patch -->
    <path class="mika-belly"
          d="M 72 135
             C 72 118, 82 108, 100 108
             C 118 108, 128 118, 128 135
             C 128 162, 118 178, 100 178
             C 82 178, 72 162, 72 135 Z"
          fill="url(#mika-belly)" opacity="0.95"/>

    <!-- left arm -->
    <g class="mika-arm-l">
      <path d="M 52 128 Q 38 148 42 168 Q 48 172 56 168 Q 58 150 66 138 Z" fill="#A64E0D"/>
      <circle cx="46" cy="170" r="10" fill="#DE7A22"/>
    </g>
    <!-- right arm — this one can hold things -->
    <g class="mika-arm-r">
      <path d="M 148 128 Q 162 148 158 168 Q 152 172 144 168 Q 142 150 134 138 Z" fill="#A64E0D"/>
      <circle cx="154" cy="170" r="10" fill="#DE7A22"/>

      <!-- popcorn bucket (only shown in eating state) -->
      <g class="mika-popcorn" transform="translate(134 148)">
        <path d="M 0 8 L 4 36 Q 5 40 9 40 L 27 40 Q 31 40 32 36 L 36 8 Z" fill="#D45A3C"/>
        <path d="M 0 8 L 36 8 L 32 4 L 4 4 Z" fill="#F7EFE4"/>
        <!-- stripes -->
        <path d="M 10 10 L 12 38 M 18 10 L 18 38 M 26 10 L 24 38" stroke="#F7EFE4" stroke-width="1.5" opacity="0.4"/>
        <!-- kernels -->
        <circle cx="10" cy="4" r="4" fill="#FBE9CE"/>
        <circle cx="18" cy="0" r="4.5" fill="#F6CE97"/>
        <circle cx="26" cy="3" r="4" fill="#FBE9CE"/>
        <circle cx="14" cy="-2" r="3" fill="#F6CE97"/>
        <circle cx="22" cy="-3" r="3.5" fill="#FBE9CE"/>
      </g>

      <!-- film reel (shown in watching state) -->
      <g class="mika-reel" transform="translate(138 155)">
        <circle r="14" fill="#17100B" stroke="#F7EFE4" stroke-width="2"/>
        <circle r="4" fill="#F7EFE4"/>
        <circle cx="0" cy="-8" r="2" fill="#F7EFE4"/>
        <circle cx="7" cy="4" r="2" fill="#F7EFE4"/>
        <circle cx="-7" cy="4" r="2" fill="#F7EFE4"/>
      </g>
    </g>

    <!-- ears (tiny, rounded) -->
    <g class="mika-ears">
      <path d="M 62 82 Q 55 68 68 66 Q 78 74 78 84 Z" fill="#A64E0D"/>
      <path d="M 138 82 Q 145 68 132 66 Q 122 74 122 84 Z" fill="#A64E0D"/>
    </g>

    <!-- HEAD region is part of torso top — no separate head. Face elements sit on torso. -->

    <!-- cheeks -->
    <ellipse class="mika-cheek" cx="72" cy="128" rx="10" ry="7" fill="url(#mika-cheek)"/>
    <ellipse class="mika-cheek" cx="128" cy="128" rx="10" ry="7" fill="url(#mika-cheek)"/>

    <!-- eyes (film-frame squircles) -->
    <g class="mika-eyes">
      <g class="mika-eye mika-eye-l">
        <rect class="mika-eye-white" x="76" y="100" width="22" height="26" rx="7" ry="9" fill="#17100B"/>
        <!-- sparkle pupil -->
        <circle class="mika-pupil" cx="89" cy="115" r="5" fill="#FBE9CE"/>
        <circle class="mika-shine" cx="91" cy="113" r="1.8" fill="#fff"/>
        <!-- eyelid for blink -->
        <rect class="mika-lid" x="76" y="100" width="22" height="0" rx="7" ry="9" fill="#C86414"/>
      </g>
      <g class="mika-eye mika-eye-r">
        <rect class="mika-eye-white" x="102" y="100" width="22" height="26" rx="7" ry="9" fill="#17100B"/>
        <circle class="mika-pupil" cx="115" cy="115" r="5" fill="#FBE9CE"/>
        <circle class="mika-shine" cx="117" cy="113" r="1.8" fill="#fff"/>
        <rect class="mika-lid" x="102" y="100" width="22" height="0" rx="7" ry="9" fill="#C86414"/>
      </g>
    </g>

    <!-- mouth -->
    <g class="mika-mouth">
      <!-- smile default -->
      <path class="mika-smile" d="M 92 148 Q 100 156 108 148" fill="none" stroke="#17100B" stroke-width="3" stroke-linecap="round"/>
      <!-- o-mouth excited -->
      <ellipse class="mika-o" cx="100" cy="152" rx="5" ry="6" fill="#17100B" opacity="0"/>
    </g>

    <!-- zzz for sleeping -->
    <g class="mika-zzz" opacity="0">
      <text x="150" y="88" font-family="Recoleta, serif" font-size="18" font-weight="600" fill="#C9B6A0">z</text>
      <text x="160" y="72" font-family="Recoleta, serif" font-size="22" font-weight="600" fill="#C9B6A0">Z</text>
      <text x="174" y="52" font-family="Recoleta, serif" font-size="28" font-weight="600" fill="#C9B6A0">Z</text>
    </g>

  </g>
</svg>`;

  // Inject styles once
  const css = `
.mika {
  --mika-size: 160px;
  width: var(--mika-size);
  aspect-ratio: 200/220;
  display: inline-block;
  position: relative;
  color: inherit;
  pointer-events: auto;
}
.mika[data-size="sm"]  { --mika-size: 72px;  }
.mika[data-size="md"]  { --mika-size: 120px; }
.mika[data-size="lg"]  { --mika-size: 180px; }
.mika[data-size="xl"]  { --mika-size: 260px; }

.mika .mika-svg { width: 100%; height: 100%; overflow: visible; display: block; }

/* ---------- idle: breathing + shadow + slow blink ---------- */
.mika .mika-body-group {
  transform-box: fill-box;
  transform-origin: 50% 100%;
  animation: mika-breath 3.2s ease-in-out infinite;
}
@keyframes mika-breath {
  0%, 100% { transform: translateY(0) scaleY(1); }
  50%      { transform: translateY(-2px) scaleY(1.02); }
}
.mika .mika-shadow {
  transform-box: fill-box;
  transform-origin: 50% 50%;
  animation: mika-shadow 3.2s ease-in-out infinite;
}
@keyframes mika-shadow {
  0%, 100% { transform: scaleX(1); opacity: .35; }
  50%      { transform: scaleX(0.92); opacity: .28; }
}

/* Blink — handled by JS (sets .blinking) for crisp, non-repeating timing */
.mika .mika-lid {
  transform-origin: 50% 0;
  transition: height 80ms cubic-bezier(.4,0,.2,1);
}
.mika.blinking .mika-lid { height: 26px; }

/* Pupil idle saccade */
.mika .mika-pupil, .mika .mika-shine {
  animation: mika-saccade 5s ease-in-out infinite;
}
@keyframes mika-saccade {
  0%, 40%  { transform: translate(0, 0); }
  45%, 60% { transform: translate(-2.5px, -1px); }
  65%, 85% { transform: translate(2px, 0.5px); }
  90%, 100% { transform: translate(0, 0); }
}

/* Cheeks pulse */
.mika .mika-cheek {
  animation: mika-cheek 4s ease-in-out infinite;
  transform-box: fill-box;
  transform-origin: 50% 50%;
}
@keyframes mika-cheek {
  0%, 100% { opacity: 0.55; transform: scale(1); }
  50%      { opacity: 0.85; transform: scale(1.08); }
}

/* tail wags */
.mika .mika-tail {
  transform-box: fill-box;
  transform-origin: 80% 80%;
  animation: mika-tail 2.6s ease-in-out infinite;
}
@keyframes mika-tail {
  0%, 100% { transform: rotate(-4deg); }
  50%      { transform: rotate(8deg); }
}

/* Arms default position — left arm can wave */
.mika .mika-arm-l {
  transform-box: fill-box;
  transform-origin: 20% 10%;
}
.mika .mika-arm-r {
  transform-box: fill-box;
  transform-origin: 80% 10%;
}

/* hidden extras */
.mika .mika-popcorn, .mika .mika-reel, .mika .mika-zzz { opacity: 0; }
.mika .mika-o { opacity: 0; }

/* ---------- STATE: wave ---------- */
.mika[data-state="wave"] .mika-arm-l {
  animation: mika-wave 1.2s ease-in-out infinite;
}
@keyframes mika-wave {
  0%, 100% { transform: rotate(-90deg) translate(-4px, -44px); }
  50%      { transform: rotate(-70deg) translate(-8px, -46px); }
}

/* ---------- STATE: excited ---------- */
.mika[data-state="excited"] .mika-body-group {
  animation: mika-bounce 0.5s cubic-bezier(.34,1.56,.64,1) infinite;
}
@keyframes mika-bounce {
  0%, 100% { transform: translateY(0) scaleY(1); }
  40%      { transform: translateY(-10px) scaleY(1.06); }
  60%      { transform: translateY(-6px)  scaleY(1.02); }
  80%      { transform: translateY(-2px)  scaleY(0.96); }
}
.mika[data-state="excited"] .mika-o    { opacity: 1; }
.mika[data-state="excited"] .mika-smile { opacity: 0; }
.mika[data-state="excited"] .mika-cheek { opacity: 1; }

/* ---------- STATE: eating (popcorn) ---------- */
.mika[data-state="eating"] .mika-popcorn {
  opacity: 1;
  animation: mika-crunch 0.8s ease-in-out infinite;
  transform-origin: 50% 100%;
}
@keyframes mika-crunch {
  0%, 100% { transform: translate(0, 0); }
  50%      { transform: translate(0, -3px); }
}
.mika[data-state="eating"] .mika-arm-r {
  animation: mika-feed 0.8s ease-in-out infinite;
}
@keyframes mika-feed {
  0%, 100% { transform: translate(0, 0) rotate(0deg); }
  50%      { transform: translate(-6px, -10px) rotate(-10deg); }
}
.mika[data-state="eating"] .mika-smile {
  d: path("M 90 148 Q 100 142 110 148");
}

/* ---------- STATE: watching (reel glow) ---------- */
.mika[data-state="watching"] .mika-reel {
  opacity: 1;
  animation: mika-spin 2.4s linear infinite;
  transform-origin: 50% 50%;
  transform-box: fill-box;
}
@keyframes mika-spin {
  to { transform: rotate(360deg); }
}
.mika[data-state="watching"] .mika-pupil {
  animation: mika-watch 2s ease-in-out infinite;
}
@keyframes mika-watch {
  0%, 100% { transform: translate(-2px, 0); }
  50%      { transform: translate(2px, 0); }
}

/* ---------- STATE: sleeping ---------- */
.mika[data-state="sleeping"] .mika-lid { height: 26px; }
.mika[data-state="sleeping"] .mika-zzz {
  opacity: 1;
  animation: mika-zzz 2.4s ease-in-out infinite;
}
@keyframes mika-zzz {
  0%   { opacity: 0; transform: translateY(10px); }
  40%  { opacity: 1; }
  100% { opacity: 0; transform: translateY(-14px); }
}
.mika[data-state="sleeping"] .mika-smile {
  d: path("M 92 150 Q 100 148 108 150");
}
.mika[data-state="sleeping"] .mika-body-group {
  animation: mika-breath-slow 4.4s ease-in-out infinite;
}
@keyframes mika-breath-slow {
  0%, 100% { transform: translateY(0) scaleY(1); }
  50%      { transform: translateY(-4px) scaleY(1.03); }
}

/* ---------- STATE: sad ---------- */
.mika[data-state="sad"] .mika-body-group {
  animation: mika-droop 4s ease-in-out infinite;
}
@keyframes mika-droop {
  0%, 100% { transform: translateY(2px); }
  50%      { transform: translateY(4px); }
}
.mika[data-state="sad"] .mika-smile {
  d: path("M 90 154 Q 100 146 110 154");
  transform: translate(0, 2px) rotate(180deg);
  transform-origin: 100px 150px;
}
.mika[data-state="sad"] .mika-cheek { opacity: 0.3; }

/* ---------- Speech bubble ---------- */
.mika-wrap {
  display: inline-flex;
  align-items: flex-end;
  gap: 12px;
  position: relative;
}
.mika-wrap.left  { flex-direction: row-reverse; }

.mika-bubble {
  background: var(--c-bg-raised-3, #362820);
  color: var(--c-fg-primary, #F7EFE4);
  border: 1px solid var(--c-line-strong, rgba(247,232,210,0.18));
  border-radius: 22px;
  padding: 14px 18px;
  font-family: 'General Sans', system-ui, sans-serif;
  font-size: 14px;
  line-height: 1.4;
  max-width: 280px;
  box-shadow: 0 18px 40px rgba(0,0,0,0.35);
  position: relative;
  animation: mika-bubble-in 0.4s cubic-bezier(.34,1.56,.64,1) both;
}
.mika-bubble::after {
  content: '';
  position: absolute;
  bottom: 16px;
  right: -8px;
  width: 14px; height: 14px;
  background: var(--c-bg-raised-3, #362820);
  border-right: 1px solid var(--c-line-strong, rgba(247,232,210,0.18));
  border-bottom: 1px solid var(--c-line-strong, rgba(247,232,210,0.18));
  transform: rotate(-45deg);
  border-radius: 0 0 4px 0;
}
.mika-wrap.left .mika-bubble::after {
  right: auto; left: -8px;
  transform: rotate(135deg);
}
.mika-bubble .kicker {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10px;
  letter-spacing: 0.12em;
  color: var(--c-accent-300, #E89440);
  text-transform: uppercase;
  margin-bottom: 4px;
  display: block;
}
@keyframes mika-bubble-in {
  from { opacity: 0; transform: translateY(6px) scale(0.92); }
  to   { opacity: 1; transform: translateY(0)   scale(1); }
}
`;

  if (!document.getElementById('mika-styles')) {
    const style = document.createElement('style');
    style.id = 'mika-styles';
    style.textContent = css;
    document.head.appendChild(style);
  }

  function renderMika(el) {
    if (el.dataset.mikaRendered === 'true') return;
    el.innerHTML = SVG;
    el.dataset.mikaRendered = 'true';
    if (!el.getAttribute('data-state')) el.setAttribute('data-state', 'idle');

    // Blink loop — natural, with occasional double-blinks
    const blink = () => {
      el.classList.add('blinking');
      setTimeout(() => el.classList.remove('blinking'), 140);
      // schedule next
      const next = 2200 + Math.random() * 3800;
      el._mikaBlinkT = setTimeout(() => {
        // sometimes double-blink
        if (Math.random() < 0.22) {
          el.classList.add('blinking');
          setTimeout(() => {
            el.classList.remove('blinking');
            setTimeout(() => {
              el.classList.add('blinking');
              setTimeout(() => el.classList.remove('blinking'), 130);
            }, 140);
          }, 130);
        }
        blink();
      }, next);
    };
    setTimeout(blink, 1500 + Math.random() * 1500);
  }

  function mount() {
    document.querySelectorAll('.mika').forEach(renderMika);
  }

  // Public helpers
  window.Mika = {
    mount,
    setState(el, state) { el.setAttribute('data-state', state); },
    // small speech bubble factory: Mika.speak(container, "text", {kicker, side, size, state})
    speak(container, text, opts = {}) {
      const side = opts.side === 'left' ? 'left' : 'right';
      const size = opts.size || 'md';
      const state = opts.state || 'idle';
      const kicker = opts.kicker || 'мика рекомендует';
      const wrap = document.createElement('div');
      wrap.className = 'mika-wrap ' + (side === 'left' ? 'left' : '');
      wrap.innerHTML = `
        <div class="mika-bubble">
          <span class="kicker">${kicker}</span>
          <div>${text}</div>
        </div>
        <div class="mika" data-state="${state}" data-size="${size}"></div>
      `;
      container.appendChild(wrap);
      mount();
      return wrap;
    }
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', mount);
  } else {
    mount();
  }
})();
