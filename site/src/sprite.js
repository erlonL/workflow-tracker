// Icon sprite: Claude spark, simplified Git mark, browser globe, editor, terminal.
// Injected once by the landing page so each language page does not repeat it.
const SPRITE = `<svg width="0" height="0" style="position:absolute" aria-hidden="true">
    <symbol id="i-claude" viewBox="0 0 24 24">
      <g stroke="#D97757" stroke-width="2.6" stroke-linecap="round">
        <path d="M12 12V2.5"/><path d="M12 12l3.3-8.4"/><path d="M12 12l6.6-6.6"/><path d="M12 12l8.4-3.3"/>
        <path d="M12 12h9.5"/><path d="M12 12l8.4 3.3"/><path d="M12 12l6.6 6.6"/><path d="M12 12l3.3 8.4"/>
        <path d="M12 12v9.5"/><path d="M12 12l-3.3 8.4"/><path d="M12 12l-6.6 6.6"/>        <path d="M12 12h-9.5"/><path d="M12 12L3.6 8.7"/><path d="M12 12L5.4 5.4"/><path d="M12 12L8.7 3.6"/>
      </g>
    </symbol>
    <symbol id="i-git" viewBox="0 0 24 24">
      <rect x="3.2" y="3.2" width="17.6" height="17.6" rx="3.2" transform="rotate(45 12 12)" fill="#0B0B0C"/>
      <g stroke="#fff" stroke-width="1.7" stroke-linecap="round" fill="none"><path d="M9.2 8.4v7.2"/><path d="M9.2 12.2c0-2 2.4-1.6 3.6-3"/></g>
      <g fill="#fff"><circle cx="9.2" cy="8.2" r="1.7"/><circle cx="9.2" cy="15.8" r="1.7"/><circle cx="14.6" cy="8.8" r="1.7"/></g>
    </symbol>
    <symbol id="i-browser" viewBox="0 0 24 24">
      <g stroke="#01A1E1" stroke-width="1.9" fill="none" stroke-linecap="round">
        <circle cx="12" cy="12" r="8.6"/><path d="M3.4 12h17.2"/><path d="M12 3.4c2.6 2.4 3.8 5.3 3.8 8.6s-1.2 6.2-3.8 8.6c-2.6-2.4-3.8-5.3-3.8-8.6S9.4 5.8 12 3.4z"/>
      </g>
    </symbol>
    <symbol id="i-editor" viewBox="0 0 24 24">
      <g stroke="#0B0B0C" stroke-width="1.9" fill="none" stroke-linecap="round" stroke-linejoin="round"><path d="M8.5 7.5L4 12l4.5 4.5"/><path d="M15.5 7.5L20 12l-4.5 4.5"/><path d="M13.2 5.5l-2.4 13"/></g>
    </symbol>
    <symbol id="i-terminal" viewBox="0 0 24 24">
      <g stroke="#0B0B0C" stroke-width="1.9" fill="none" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4.5" width="18" height="15" rx="3"/><path d="M7.5 10l3 2.5-3 2.5"/><path d="M13 15h3.5"/></g>
    </symbol>
  </svg>`;
export const injectSprite = () => document.body.insertAdjacentHTML('afterbegin', SPRITE);
