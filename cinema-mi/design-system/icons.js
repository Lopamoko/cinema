/* Mika Watch icon set
   Rounded, thick, squircle-friendly. 24x24 viewBox, stroke 2.2, round caps.
   Exposed as <cm-icon name="play"> web component.
*/
(function () {
  const P = {
    play:        `<path d="M7 5.5 L19 12 L7 18.5 Z" stroke-linejoin="round" fill="currentColor"/>`,
    pause:       `<rect x="6.5" y="5.5" width="4.5" height="13" rx="1.6" fill="currentColor"/><rect x="13" y="5.5" width="4.5" height="13" rx="1.6" fill="currentColor"/>`,
    stop:        `<rect x="6" y="6" width="12" height="12" rx="2.4" fill="currentColor"/>`,
    next:        `<path d="M6 5.5 L15 12 L6 18.5 Z" fill="currentColor"/><rect x="16.5" y="5.5" width="2.2" height="13" rx="1.1" fill="currentColor"/>`,
    prev:        `<path d="M18 5.5 L9 12 L18 18.5 Z" fill="currentColor"/><rect x="5.3" y="5.5" width="2.2" height="13" rx="1.1" fill="currentColor"/>`,
    skipfwd:     `<path d="M5 5v14l10-7z" fill="none"/><path d="M5 6.5c5 0 9 2.5 9 5.5s-4 5.5-9 5.5" stroke-linecap="round"/><path d="M14 8.5 L18 12 L14 15.5"/>`,
    skipback:    `<path d="M19 6.5c-5 0-9 2.5-9 5.5s4 5.5 9 5.5" stroke-linecap="round"/><path d="M10 8.5 L6 12 L10 15.5"/>`,
    search:      `<circle cx="10.5" cy="10.5" r="5.5"/><path d="M14.7 14.7 L19 19" stroke-linecap="round"/>`,
    home:        `<path d="M4 11.2 L12 4.5 L20 11.2 V19 a1.3 1.3 0 0 1 -1.3 1.3 H5.3 A1.3 1.3 0 0 1 4 19 Z" stroke-linejoin="round"/>`,
    heart:       `<path d="M12 19.5 S4 14.5 4 9.2 A4.5 4.5 0 0 1 12 7 A4.5 4.5 0 0 1 20 9.2 C20 14.5 12 19.5 12 19.5 Z" stroke-linejoin="round"/>`,
    bookmark:    `<path d="M6 4.5 h12 v15.5 L12 15.8 L6 20 Z" stroke-linejoin="round"/>`,
    plus:        `<path d="M12 5v14M5 12h14" stroke-linecap="round"/>`,
    check:       `<path d="M5 12.5 L10 17.5 L19 7.5" stroke-linecap="round" stroke-linejoin="round"/>`,
    close:       `<path d="M6 6 L18 18 M18 6 L6 18" stroke-linecap="round"/>`,
    settings:    `<circle cx="12" cy="12" r="2.8"/><path d="M12 3.5 v2.3 M12 18.2 v2.3 M3.5 12 h2.3 M18.2 12 h2.3 M5.9 5.9 l1.7 1.7 M16.4 16.4 l1.7 1.7 M5.9 18.1 l1.7-1.7 M16.4 7.6 l1.7-1.7" stroke-linecap="round"/>`,
    user:        `<circle cx="12" cy="8.5" r="3.5"/><path d="M4.5 20 c1.8-4.3 5-5.5 7.5-5.5 s5.7 1.2 7.5 5.5" stroke-linecap="round"/>`,
    tv:          `<rect x="3" y="5" width="18" height="12" rx="2.4"/><path d="M8 20 h8" stroke-linecap="round"/>`,
    qr:          `<rect x="4" y="4" width="6" height="6" rx="1.5"/><rect x="14" y="4" width="6" height="6" rx="1.5"/><rect x="4" y="14" width="6" height="6" rx="1.5"/><path d="M14 14 h3 v3 M20 14 v6 M14 20 h3 M17 17 h3" stroke-linecap="round"/>`,
    volume:      `<path d="M4 10 h3 L12 6 v12 L7 14 H4 Z" stroke-linejoin="round"/><path d="M15 9 c1.5 1.3 1.5 4.7 0 6" stroke-linecap="round"/><path d="M17.8 6.5 c3 2.8 3 8.2 0 11" stroke-linecap="round"/>`,
    mute:        `<path d="M4 10 h3 L12 6 v12 L7 14 H4 Z" stroke-linejoin="round"/><path d="M16 9 l5 6 M21 9 l-5 6" stroke-linecap="round"/>`,
    caption:     `<rect x="3" y="5.5" width="18" height="13" rx="2.4"/><path d="M7 11.5 c0-.9.7-1.5 1.8-1.5 h1.4 M7 14 c0 .9.7 1.5 1.8 1.5 h1.4 M13.8 11.5 c0-.9.7-1.5 1.8-1.5 H17 M13.8 14 c0 .9.7 1.5 1.8 1.5 H17" stroke-linecap="round"/>`,
    fullscreen:  `<path d="M5 9 V6 a1 1 0 0 1 1-1 h3 M15 5 h3 a1 1 0 0 1 1 1 v3 M19 15 v3 a1 1 0 0 1 -1 1 h-3 M9 19 H6 a1 1 0 0 1 -1-1 v-3" stroke-linecap="round"/>`,
    star:        `<path d="M12 4.5 l2.4 4.9 5.4.8 -3.9 3.8 .9 5.4 L12 17 l-4.8 2.4 .9-5.4 -3.9-3.8 5.4-.8 Z" stroke-linejoin="round"/>`,
    download:    `<path d="M12 4 v11" stroke-linecap="round"/><path d="M7 10.5 L12 15.5 L17 10.5" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 19 h14" stroke-linecap="round"/>`,
    filter:      `<path d="M4 6 h16 M7 12 h10 M10 18 h4" stroke-linecap="round"/>`,
    grid:        `<rect x="4" y="4" width="7" height="7" rx="1.8"/><rect x="13" y="4" width="7" height="7" rx="1.8"/><rect x="4" y="13" width="7" height="7" rx="1.8"/><rect x="13" y="13" width="7" height="7" rx="1.8"/>`,
    more:        `<circle cx="6" cy="12" r="1.6" fill="currentColor" stroke="none"/><circle cx="12" cy="12" r="1.6" fill="currentColor" stroke="none"/><circle cx="18" cy="12" r="1.6" fill="currentColor" stroke="none"/>`,
    eye:         `<path d="M2.5 12 S6 5.5 12 5.5 S21.5 12 21.5 12 S18 18.5 12 18.5 S2.5 12 2.5 12 Z"/><circle cx="12" cy="12" r="2.8"/>`,
    eyeoff:      `<path d="M4 4 L20 20" stroke-linecap="round"/><path d="M6.5 7.3 C4.2 9 2.5 12 2.5 12 S6 18.5 12 18.5 c1.8 0 3.4-.4 4.8-1.1 M9.7 6 C10.4 5.7 11.2 5.5 12 5.5 c6 0 9.5 6.5 9.5 6.5 s-1 2-3 3.7"/><path d="M14.5 14.5 C13.8 15 12.9 15.3 12 15.3 C10.1 15.3 8.7 13.9 8.7 12 c0-.9.3-1.7.8-2.3"/>`,
    arrowR:      `<path d="M5 12 h14" stroke-linecap="round"/><path d="M13 6 L19 12 L13 18" stroke-linecap="round" stroke-linejoin="round"/>`,
    arrowL:      `<path d="M19 12 H5" stroke-linecap="round"/><path d="M11 6 L5 12 L11 18" stroke-linecap="round" stroke-linejoin="round"/>`,
    chevronD:    `<path d="M6 10 L12 16 L18 10" stroke-linecap="round" stroke-linejoin="round"/>`,
    chevronR:    `<path d="M10 6 L16 12 L10 18" stroke-linecap="round" stroke-linejoin="round"/>`,
    clock:       `<circle cx="12" cy="12" r="8.2"/><path d="M12 7.5 V12 L15 14" stroke-linecap="round"/>`,
    sparkle:     `<path d="M12 4 L13.3 9.3 L18.5 10.5 L13.3 11.7 L12 17 L10.7 11.7 L5.5 10.5 L10.7 9.3 Z" stroke-linejoin="round"/><path d="M19 5 L19.7 7 L21.5 7.5 L19.7 8 L19 10 L18.3 8 L16.5 7.5 L18.3 7 Z" stroke-linejoin="round" fill="currentColor"/>`,
    popcorn:     `<path d="M6 9 C6 6.5 8 5 12 5 C16 5 18 6.5 18 9" stroke-linejoin="round"/><path d="M5.5 9 h13 L17 20 a1 1 0 0 1 -1 1 H8 a1 1 0 0 1 -1-1 Z" stroke-linejoin="round"/><path d="M9 12 V19 M12 12 V19 M15 12 V19" stroke-linecap="round"/>`,
    film:        `<rect x="3.5" y="4.5" width="17" height="15" rx="2.4"/><path d="M3.5 9 H20.5 M3.5 15 H20.5 M8 4.5 V19.5 M16 4.5 V19.5" />`,
    captions:    `<rect x="3" y="5.5" width="18" height="13" rx="2.4"/><path d="M7 11.5 c0-.9.7-1.5 1.8-1.5 h1.4 M7 14 c0 .9.7 1.5 1.8 1.5 h1.4 M13.8 11.5 c0-.9.7-1.5 1.8-1.5 H17 M13.8 14 c0 .9.7 1.5 1.8 1.5 H17" stroke-linecap="round"/>`,
    audio:       `<path d="M5 10 V14 M9 7 V17 M13 5 V19 M17 8 V16 M21 11 V13" stroke-linecap="round"/>`,
    pip:         `<rect x="3" y="5" width="18" height="14" rx="2.2"/><rect x="12" y="11.5" width="7" height="5.5" rx="1.2" fill="currentColor" stroke="none"/>`,
    expand:      `<path d="M4 9 V5 a1 1 0 0 1 1-1 h4 M20 9 V5 a1 1 0 0 0 -1-1 h-4 M4 15 v4 a1 1 0 0 0 1 1 h4 M20 15 v4 a1 1 0 0 1 -1 1 h-4" stroke-linecap="round" stroke-linejoin="round"/>`,
    back10:      `<path d="M4 6 L4 10 H8" stroke-linecap="round" stroke-linejoin="round"/><path d="M4.5 9.5 A8 8 0 1 1 4 12.5" stroke-linecap="round"/><text x="12" y="15.5" font-family="JetBrains Mono, monospace" font-size="7.2" font-weight="600" text-anchor="middle" fill="currentColor" stroke="none">10</text>`,
    fwd10:       `<path d="M20 6 L20 10 H16" stroke-linecap="round" stroke-linejoin="round"/><path d="M19.5 9.5 A8 8 0 1 0 20 12.5" stroke-linecap="round"/><text x="12" y="15.5" font-family="JetBrains Mono, monospace" font-size="7.2" font-weight="600" text-anchor="middle" fill="currentColor" stroke="none">10</text>`,
    forward:     `<path d="M5 6 L13 12 L5 18 Z" fill="currentColor" stroke="none"/><path d="M14 6 L21 12 L14 18 Z" fill="currentColor" stroke="none"/>`,
  };

  class CMIcon extends HTMLElement {
    static get observedAttributes() { return ['name', 'size', 'stroke']; }
    connectedCallback() { this.render(); }
    attributeChangedCallback() { this.render(); }
    render() {
      const name = this.getAttribute('name') || 'sparkle';
      const size = this.getAttribute('size') || '24';
      const stroke = this.getAttribute('stroke') || '2.2';
      const path = P[name] || P.sparkle;
      this.innerHTML = `<svg viewBox="0 0 24 24" width="${size}" height="${size}" fill="none" stroke="currentColor" stroke-width="${stroke}" aria-hidden="true">${path}</svg>`;
      this.style.display = 'inline-flex';
      this.style.color = this.style.color || 'currentColor';
    }
  }
  if (!customElements.get('cm-icon')) customElements.define('cm-icon', CMIcon);
  window.CM_ICONS = P;
})();
