import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import Lenis from 'lenis';
import './styles.css';
import { dict } from './i18n/index.js';
import { injectSprite } from './sprite.js';

const T = dict.landing;
injectSprite();

gsap.registerPlugin(ScrollTrigger);

const $ = (sel, root = document) => root.querySelector(sel);
const NS = 'http://www.w3.org/2000/svg';
const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/* ---------- tiny SVG helpers ---------- */
const el = (tag, attrs = {}, parent) => {
  const n = document.createElementNS(NS, tag);
  for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
  if (parent) parent.appendChild(n);
  return n;
};
const text = (parent, str, attrs) => { const t = el('text', attrs, parent); t.textContent = str; return t; };
const icon = (parent, id, x, y, size = 20) => el('use', { href: `#i-${id}`, x, y, width: size, height: size }, parent);
const g = (parent, attrs = {}) => el('g', attrs, parent);

/* ---------- palette & geometry ---------- */
const INK = '#0B0B0C', BLUE = '#01A1E1', GRAY = '#858586', MUTED = '#6b6b6d';
const LINE = 'rgba(133,133,134,.30)', SOFT = 'rgba(133,133,134,.10)', SURFACE = '#F6F8F9';
const GREEN = '#0F7A52', GREEN_EDGE = '#1FB16F', GREEN_BG = '#E3F6EC', GREEN_INK = '#0B6B45';
const KIND = {
  skill: { fill: '#E6F6FD', text: '#036a96' },
  optimization: { fill: GREEN_BG, text: GREEN_INK },
  workflow: { fill: '#EDEDEE', text: INK },
  angle: { fill: '#FBE9E2', text: '#96482c' },
};
const DOT = { x: 1440, y: 116 };
const MONO = { 'font-family': 'ui-monospace, Menlo, monospace', 'font-size': 14, style: 'white-space:pre' };

const art = $('#art');

/* ---------- defs ---------- */
const defs = el('defs', {}, art);
const wall = el('linearGradient', { id: 'wall', x1: 0, y1: 0, x2: 1, y2: 1 }, defs);
el('stop', { offset: 0, 'stop-color': '#FBFDFE' }, wall);
el('stop', { offset: 1, 'stop-color': '#E3F3FB' }, wall);
const orb = el('radialGradient', { id: 'orb', cx: '34%', cy: '28%', r: '75%' }, defs);
el('stop', { offset: 0, 'stop-color': '#fff' }, orb);
el('stop', { offset: 0.3, 'stop-color': '#CDEEFB' }, orb);
el('stop', { offset: 1, 'stop-color': BLUE }, orb);
el('rect', { x: 100, y: 100, width: 1400, height: 590, rx: 16 }, el('clipPath', { id: 'screen' }, defs));

/* ================= DESKTOP (Sunday 9:00) ================= */
const desktop = g(art);
const bg = g(desktop);
el('rect', { x: 100, y: 100, width: 1400, height: 590, rx: 16, fill: 'url(#wall)', stroke: LINE }, bg);
el('circle', { cx: 1280, cy: 640, r: 270, fill: 'url(#orb)', opacity: 0.22 }, g(bg, { 'clip-path': 'url(#screen)' }));

// GNOME-style top bar
const bar = g(desktop);
el('rect', { x: 100, y: 100, width: 1400, height: 32, rx: 16, fill: INK }, bar);
el('rect', { x: 100, y: 116, width: 1400, height: 16, fill: INK }, bar);
text(bar, T.bar.activities, { x: 124, y: 121, fill: '#fff', 'font-size': 13, 'font-weight': 500 });
text(bar, T.bar.clock, { x: 800, y: 121, fill: '#fff', 'font-size': 13, 'font-weight': 500, 'text-anchor': 'middle' });
const tray = g(bar, { stroke: '#fff', 'stroke-width': 1.5, fill: 'none', 'stroke-linecap': 'round', opacity: 0.85 });
el('path', { d: 'M1318 120a9 9 0 0 1 14 0M1321 123a5 5 0 0 1 8 0' }, tray);
el('path', { d: 'M1352 118h3l4-3v10l-4-3h-3z' }, tray);
el('rect', { x: 1380, y: 114, width: 20, height: 10, rx: 3 }, tray);
el('circle', { cx: 1480, cy: 119, r: 5 }, tray);

function windowFrame(x, y, w, h, ic, title) {
  const win = g(desktop);
  el('rect', { x, y, width: w, height: h, rx: 12, fill: '#fff', stroke: LINE }, win);
  el('path', { d: `M${x} ${y + 40}V${y + 12}a12 12 0 0 1 12-12h${w - 24}a12 12 0 0 1 12 12v28z`, fill: SOFT }, win);
  if (ic) {
    icon(win, ic, x + 16, y + 10, 20);
    text(win, title, { x: x + 44, y: y + 25, 'font-size': 13, 'font-weight': 700, fill: INK });
  }
  return win;
}

// Git window: the same commit shape, over and over (the lines come from the dictionary)
const ew = windowFrame(150, 170, 540, 400, 'git', T.log.title);
T.log.lines.forEach(([line, warn], i) => {
  const y = 232 + i * 30;
  if (warn) el('rect', { x: 160, y: y - 18, width: 520, height: 26, rx: 4, fill: '#FBE9E2' }, ew);
  text(ew, line, { ...MONO, x: 180, y, fill: warn ? '#96482c' : INK });
});

// Claude Code window: the same prompt, and the same correction
const cw = windowFrame(730, 160, 720, 480, 'claude', T.chat.title);
const who = (label, y, ic) => { if (ic) icon(cw, ic, 760, y - 12, 16); text(cw, label, { x: 760 + (ic ? 22 : 0), y, 'font-size': 12, 'font-weight': 500, fill: GRAY }); };
const bubble = (str, y, w) => { el('rect', { x: 760, y, width: w, height: 34, rx: 17, fill: INK }, cw); text(cw, str, { x: 778, y: y + 22, 'font-size': 13.5, fill: '#fff', 'font-weight': 500 }); };
const say = (str, y) => text(cw, str, { x: 760, y, 'font-size': 14, fill: INK });
const step = (str, y) => text(cw, str, { x: 760, y, 'font-size': 13, fill: GRAY });
const C = T.chat;
who(C.you, 220); bubble(C.ask1, 228, C.ask1W);
who(C.claude, 292, 'claude');
say(C.say1, 316);
step(C.step1a, 340); step(C.step1b, 362);
who(C.you, 400); bubble(C.ask2, 408, C.ask2W);
who(C.claude, 470, 'claude');
say(C.say2, 494);
step(C.step2a, 518); step(C.step2b, 540);
el('rect', { x: 760, y: 590, width: 660, height: 32, rx: 16, fill: '#fff', stroke: LINE }, cw);
const caret1 = el('rect', { x: 778, y: 598, width: 2, height: 16, fill: INK }, cw);
text(cw, C.reply, { x: 788, y: 611, 'font-size': 13, fill: GRAY });

/* ---------- shared pieces ---------- */
// A card positioned in absolute stage coordinates; contents are drawn in local ones.
function card(x, y, w, h, stroke = LINE) {
  const outer = g(art, { opacity: 0 });
  const inner = g(outer, { transform: `translate(${x} ${y})` });
  el('rect', { width: w, height: h, rx: 14, fill: '#fff', stroke, 'stroke-width': stroke === LINE ? 1 : 2 }, inner);
  return { outer, inner };
}
const label = (parent, str, x, y) => text(parent, str, { x, y, 'font-size': 14, 'font-weight': 500, fill: MUTED });
const chip = (parent, kind, x, y, w = 128) => {
  const k = KIND[kind];
  el('rect', { x, y, width: w, height: 26, rx: 13, fill: k.fill }, parent);
  text(parent, T.kinds[kind], { x: x + w / 2, y: y + 17.5, 'font-size': 12, 'font-weight': 700, 'letter-spacing': 0.8, fill: k.text, 'text-anchor': 'middle' });
};

/* ---------- 1 · The popup: a green card dropping from the dot ---------- */
const PO = { x: 1140, y: 150, w: 320, h: 108 };
const popup = g(art, { opacity: 0 });
el('path', { d: `M${DOT.x - 18} ${PO.y + 1}L${DOT.x} ${PO.y - 18}L${DOT.x + 18} ${PO.y + 1}z`, fill: '#fff', stroke: GREEN_EDGE, 'stroke-width': 2, 'stroke-linejoin': 'round' }, popup);
el('rect', { x: PO.x, y: PO.y, width: PO.w, height: PO.h, rx: 16, fill: '#fff', stroke: GREEN_EDGE, 'stroke-width': 2 }, popup);
el('path', { d: `M${DOT.x - 17} ${PO.y + 1}L${DOT.x} ${PO.y - 16}L${DOT.x + 17} ${PO.y + 1}z`, fill: '#fff' }, popup);
el('circle', { cx: PO.x + 36, cy: PO.y + 40, r: 16, fill: GREEN_BG }, popup);
el('circle', { cx: PO.x + 36, cy: PO.y + 40, r: 6, fill: GREEN }, popup);
text(popup, T.popup.title, { x: PO.x + 66, y: PO.y + 38, 'font-size': 18, 'font-weight': 700, fill: INK });
text(popup, T.popup.sub, { x: PO.x + 66, y: PO.y + 60, 'font-size': 14, fill: MUTED });
el('rect', { x: PO.x + 20, y: PO.y + 72, width: 96, height: 28, rx: 14, fill: GREEN }, popup);
text(popup, T.popup.review, { x: PO.x + 68, y: PO.y + 91, 'font-size': 14, 'font-weight': 500, fill: '#fff', 'text-anchor': 'middle' });
gsap.set(popup, { svgOrigin: `${DOT.x} ${PO.y - 18}`, scale: 0.8, y: -10 });

/* ---------- 2 · The digest: six suggestions, each with the figure behind it ---------- */
const FIT = 0; // the one that fits this person's week like a shoe
const DG = { x: 350, y: 150, w: 900, h: 500 };
const digest = card(DG.x, DG.y, DG.w, DG.h);
el('circle', { cx: 32, cy: 34, r: 6, fill: GREEN }, digest.inner);
text(digest.inner, T.digest.title, { x: 50, y: 40, 'font-size': 18, 'font-weight': 700, fill: INK });
el('rect', { x: DG.w - 28 - 124, y: 20, width: 124, height: 28, rx: 14, fill: GREEN_BG }, digest.inner);
text(digest.inner, T.digest.count, { x: DG.w - 28 - 62, y: 39, 'font-size': 14, 'font-weight': 700, fill: GREEN_INK, 'text-anchor': 'middle' });
const rows = T.digest.rows.map(([kind, title, fig], i) => {
  const r = g(digest.inner);
  const y = 68 + i * 62;
  el('line', { x1: 0, x2: DG.w, y1: y, y2: y, stroke: LINE }, r);
  r.hl = el('rect', { x: 10, y: y + 4, width: DG.w - 20, height: 54, rx: 10, fill: GREEN_BG, opacity: 0 }, r);
  chip(r, kind, 28, y + 18);
  text(r, title, { x: 178, y: y + 36, 'font-size': 18, 'font-weight': 500, fill: INK });
  text(r, fig, { x: DG.w - 28, y: y + 36, 'font-size': 15, fill: MUTED, 'text-anchor': 'end' });
  return r;
});
const fitPill = g(rows[FIT]);
el('rect', { x: 660, y: 68 + FIT * 62 + 17, width: 136, height: 28, rx: 14, fill: GREEN }, fitPill);
text(fitPill, T.digest.fit, { x: 728, y: 68 + FIT * 62 + 36, 'font-size': 14, 'font-weight': 700, fill: '#fff', 'text-anchor': 'middle' });
gsap.set(fitPill, { opacity: 0 });
text(digest.inner, T.digest.source, { x: 28, y: 484, 'font-size': 14, fill: MUTED });
gsap.set(digest.outer, { svgOrigin: `${DG.x + DG.w} ${DG.y}`, scale: 0.5 });
gsap.set(rows, { opacity: 0, y: 10 });

/* ---------- 3 · The one that fits: the evidence, the proposed skill, how you will tell ---------- */
const D = T.detail;
const DT = { x: 420, y: 150, w: 760, h: 470 };
const detail = card(DT.x, DT.y, DT.w, DT.h, GREEN_EDGE);
const dHead = g(detail.inner);
chip(dHead, 'skill', 28, 26);
text(dHead, D.fit, { x: 172, y: 44, 'font-size': 14, 'font-weight': 700, fill: GREEN_INK });
const accept = g(dHead);
const acceptBg = el('rect', { x: DT.w - 28 - 120, y: 22, width: 120, height: 34, rx: 17, fill: GREEN }, accept);
const acceptLabel = text(accept, D.accept, { x: DT.w - 28 - 60, y: 44, 'font-size': 15, 'font-weight': 500, fill: '#fff', 'text-anchor': 'middle' });
const acceptDone = g(accept, { opacity: 0 });
const doneText = text(acceptDone, D.accepted, { y: 44, 'font-size': 15, 'font-weight': 500, fill: '#fff' });
const doneStart = DT.w - 28 - 60 - (14 + 8 + doneText.getComputedTextLength()) / 2;
doneText.setAttribute('x', doneStart + 22);
el('path', { d: `M${doneStart} 40l5 5 9-10`, fill: 'none', stroke: '#fff', 'stroke-width': 2.2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }, acceptDone);
text(dHead, D.title, { x: 28, y: 100, 'font-size': 30, 'font-weight': 700, 'letter-spacing': -0.6, fill: INK });
const dProblem = g(detail.inner);
label(dProblem, D.showedLabel, 28, 140);
text(dProblem, D.showed, { x: 28, y: 168, 'font-size': 18, fill: INK });
// one pill per source, as wide as its text
let sx = 28;
D.sources.forEach((str) => {
  const t = text(dProblem, str, { y: 205, 'font-size': 13, 'font-weight': 500, fill: '#fff', 'text-anchor': 'middle' });
  const w = t.getComputedTextLength() + 24;
  dProblem.insertBefore(el('rect', { x: sx, y: 186, width: w, height: 28, rx: 14, fill: INK }), t);
  t.setAttribute('x', sx + w / 2);
  sx += w + 8;
});
const dDiff = g(detail.inner);
label(dDiff, D.changeLabel, 28, 256);
el('rect', { x: 28, y: 268, width: DT.w - 56, height: 92, rx: 10, fill: SOFT }, dDiff);
text(dDiff, D.fixHead, { ...MONO, x: 42, y: 290, fill: GRAY });
el('rect', { x: 28, y: 298, width: DT.w - 56, height: 26, fill: '#DDF3E7' }, dDiff);
text(dDiff, D.fixLine1, { ...MONO, x: 42, y: 316, fill: GREEN_INK });
el('rect', { x: 28, y: 324, width: DT.w - 56, height: 26, fill: '#DDF3E7' }, dDiff);
text(dDiff, D.fixLine2, { ...MONO, x: 42, y: 342, fill: GREEN_INK });
const dHelped = g(detail.inner);
el('line', { x1: 28, x2: DT.w - 28, y1: 386, y2: 386, stroke: LINE }, dHelped);
label(dHelped, D.helpedLabel, 28, 420);
text(dHelped, D.helped, { x: 28, y: 448, 'font-size': 18, fill: INK });
const dSections = [dHead, dProblem, dDiff, dHelped];
gsap.set(dSections, { opacity: 0, y: 12 });
gsap.set(detail.outer, { y: 10 });

/* ---------- 4 · The week after: the same two counts, taken again ---------- */
const AF = { x: DT.x, y: DT.y, w: DT.w, h: 370 };
const after = card(AF.x, AF.y, AF.w, AF.h);
const aHead = g(after.inner);
label(aHead, T.after.label, 28, 40);
text(aHead, T.after.line, { x: 28, y: 84, 'font-size': 22, 'font-weight': 700, 'letter-spacing': -0.4, fill: INK });
const TILE_COLOR = [GREEN_INK, '#96482c'];
const tiles = T.after.tiles.map(([k, big, small], i) => {
  const t = g(after.inner);
  const x = 28 + i * 358, y = 120;
  el('rect', { x, y, width: 334, height: 170, rx: 12, fill: SURFACE, stroke: LINE }, t);
  text(t, k, { x: x + 22, y: y + 36, 'font-size': 13, 'font-weight': 700, 'letter-spacing': 0.8, fill: TILE_COLOR[i] });
  text(t, big, { x: x + 22, y: y + 100, 'font-size': 52, 'font-weight': 700, 'letter-spacing': -1, fill: INK });
  text(t, small, { x: x + 22, y: y + 138, 'font-size': 14.5, fill: MUTED });
  return t;
});
const aNote = text(after.inner, T.after.note, { x: 28, y: 332, 'font-size': 14, fill: MUTED });
gsap.set([aHead, ...tiles, aNote], { opacity: 0, y: 12 });
gsap.set(after.outer, { y: 10 });

/* ================= THE DOT (always on screen) ================= */
const dot = g(art);
const ripple = el('circle', { cx: DOT.x, cy: DOT.y, r: 6, fill: 'none', stroke: GREEN_EDGE, 'stroke-width': 2, opacity: 0 }, dot);
const pulse = el('circle', { cx: DOT.x, cy: DOT.y, r: 6, fill: BLUE, opacity: 0.35 }, dot);
el('circle', { cx: DOT.x, cy: DOT.y, r: 6, fill: BLUE }, dot);

/* ================= captions (small, secondary) ================= */
// Scroll time (seconds) of each caption; the text comes from the dictionary.
const CAP_AT = [0, 1.0, 3.2, 6.4, 7.6, 9.0];
const CAPS = T.caps.map((c, i) => ({ ...c, at: CAP_AT[i] }));
const caps = CAPS.map((c) => {
  const n = document.createElement('div');
  n.className = 'cap' + (c.hero ? ' hero' : '');
  n.innerHTML = `<h2>${c.h}</h2><p>${c.p}</p>`;
  $('#captions').appendChild(n);
  return n;
});
gsap.set(caps, { autoAlpha: 0, y: 20 });
gsap.set(caps[0], { autoAlpha: 1, y: 0 });

/* ================= motion ================= */

// Idle life on the desktop, independent of scroll
const idle = [
  gsap.to([caret1], { opacity: 0, duration: 0.5, repeat: -1, yoyo: true, ease: 'steps(1)', repeatDelay: 0.1 }),
  gsap.fromTo(pulse, { attr: { r: 6 }, opacity: 0.4 }, { attr: { r: 16 }, opacity: 0, duration: 1.8, repeat: -1, ease: 'power1.out' }),
];

const tl = gsap.timeline({ defaults: { ease: 'power2.inOut' }, paused: true });
const ping = (at) => tl.fromTo(ripple, { attr: { r: 6 }, opacity: 0.9 }, { attr: { r: 26 }, opacity: 0, duration: 0.9, ease: 'power1.out', immediateRender: false }, at);

CAPS.forEach((c, i) => {
  if (!i) return;
  tl.to(caps[i - 1], { autoAlpha: 0, y: -20, duration: 0.3 }, c.at - 0.25)
    .fromTo(caps[i], { autoAlpha: 0, y: 20 }, { autoAlpha: 1, y: 0, duration: 0.35 }, c.at + 0.05);
});

// 1 · Sunday: the popup drops from the dot
tl.to(popup, { opacity: 1, scale: 1, y: 0, duration: 0.7, ease: 'back.out(1.6)' }, 1.0);
ping(1.0);

// 2 · the popup opens into the digest; the desktop steps aside
tl.to([ew, cw], { opacity: 0, duration: 0.9, stagger: 0.1, ease: 'power1.in' }, 3.0)
  .to(popup, { opacity: 0, duration: 0.4 }, 3.2)
  .to(digest.outer, { opacity: 1, scale: 1, duration: 0.8, ease: 'power3.out' }, 3.3)
  .to(rows, { opacity: 1, y: 0, duration: 0.45, stagger: 0.16, ease: 'power2.out' }, 3.7);

// 3 · one fits: the rest recede, then the card opens with the evidence and the skill, and you accept a draft
tl.to(rows.filter((_, i) => i !== FIT), { opacity: 0.25, duration: 0.5 }, 5.3)
  .to(rows[FIT].hl, { opacity: 1, duration: 0.4 }, 5.3)
  .to(fitPill, { opacity: 1, duration: 0.4 }, 5.5)
  .to(digest.outer, { opacity: 0, duration: 0.5 }, 6.4)
  .to(detail.outer, { opacity: 1, y: 0, duration: 0.6, ease: 'power3.out' }, 6.5)
  .to([dHead, dProblem, dDiff], { opacity: 1, y: 0, duration: 0.5, stagger: 0.28, ease: 'power2.out' }, 6.6)
  .to(accept, { scale: 0.94, svgOrigin: `${DT.x + DT.w - 88} ${DT.y + 39}`, duration: 0.15, yoyo: true, repeat: 1 }, 7.7)
  .to(acceptLabel, { opacity: 0, duration: 0.2 }, 7.85)
  .to(acceptDone, { opacity: 1, duration: 0.3 }, 7.85)
  .to(acceptBg, { fill: GREEN_INK, duration: 0.3 }, 7.85)
  .to(dHelped, { opacity: 1, y: 0, duration: 0.5, ease: 'power2.out' }, 7.95);

// 4 · the week after: the counts, taken again
tl.to(detail.outer, { opacity: 0, duration: 0.5 }, 9.0)
  .to(after.outer, { opacity: 1, y: 0, duration: 0.6, ease: 'power3.out' }, 9.2)
  .to([aHead, ...tiles, aNote], { opacity: 1, y: 0, duration: 0.5, stagger: 0.3, ease: 'power2.out' }, 9.3);
ping(9.3);

const DUR = 11.5;
tl.to({}, { duration: 0.01 }, DUR - 0.01);
window.__total = DUR;

if (reduced) {
  document.documentElement.classList.add('static');
  idle.forEach((t) => t.kill());
  tl.time(DUR - 0.5);
} else {
  $('#scroller').style.height = `${100 + DUR * 52}svh`;
  const lenis = new Lenis({ duration: 1.15, wheelMultiplier: 0.9 });
  lenis.on('scroll', ScrollTrigger.update);
  gsap.ticker.add((t) => lenis.raf(t * 1000));
  gsap.ticker.lagSmoothing(0);

  const prog = $('#progress i');
  ScrollTrigger.create({
    trigger: '#scroller', start: 'top top', end: 'bottom bottom', scrub: true, animation: tl,
    onUpdate: (self) => { prog.style.transform = `scaleX(${self.progress})`; },
  });

  window.__goto = (step) => {
    const max = $('#scroller').offsetHeight - window.innerHeight;
    window.scrollTo(0, (step / DUR) * max);
  };
}
