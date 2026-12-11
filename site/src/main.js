import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import Lenis from 'lenis';
import './styles.css';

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
const INK = '#0B0B0C', BLUE = '#01A1E1', GRAY = '#858586';
const LINE = 'rgba(133,133,134,.30)', SOFT = 'rgba(133,133,134,.10)';
const LANE = {
  browser: { y: 230, fill: '#E6F6FD', text: '#036a96', name: 'Browser' },
  claude: { y: 330, fill: '#FBE9E2', text: '#96482c', name: 'Claude' },
  git: { y: 430, fill: '#EDEDEE', text: INK, name: 'Git', sub: 'run by Claude' },
};
const X0 = 330, MIN = 142.5, BH = 56, CW = 200, CH = 64;
const DOT = { x: 1440, y: 116 };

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

/* ================= DESKTOP ================= */
const desktop = g(art);
const bg = g(desktop);
el('rect', { x: 100, y: 100, width: 1400, height: 590, rx: 16, fill: 'url(#wall)', stroke: LINE }, bg);
el('circle', { cx: 1280, cy: 640, r: 270, fill: 'url(#orb)', opacity: 0.22 }, g(bg, { 'clip-path': 'url(#screen)' }));

// GNOME-style top bar
const bar = g(desktop);
el('rect', { x: 100, y: 100, width: 1400, height: 32, rx: 16, fill: INK }, bar);
el('rect', { x: 100, y: 116, width: 1400, height: 16, fill: INK }, bar);
text(bar, 'Activities', { x: 124, y: 121, fill: '#fff', 'font-size': 13, 'font-weight': 500 });
text(bar, 'Tue 9:04', { x: 800, y: 121, fill: '#fff', 'font-size': 13, 'font-weight': 500, 'text-anchor': 'middle' });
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

// Browser window: the user inspects what the agent built and spots what is wrong
const bw = windowFrame(150, 170, 540, 400);
for (let i = 0; i < 3; i++) el('circle', { cx: 172 + i * 16, cy: 190, r: 4.5, fill: 'rgba(133,133,134,.45)' }, bw);
el('rect', { x: 236, y: 178, width: 150, height: 32, rx: 8, fill: SOFT }, bw);
icon(bw, 'browser', 246, 186, 16);
text(bw, 'pytest docs', { x: 268, y: 198, 'font-size': 12.5, fill: GRAY });
el('rect', { x: 394, y: 178, width: 156, height: 32, rx: 8, fill: '#fff', stroke: LINE }, bw);
icon(bw, 'browser', 404, 186, 16);
text(bw, 'localhost:5173', { x: 426, y: 198, 'font-size': 12.5, fill: INK, 'font-weight': 500 });
el('rect', { x: 172, y: 224, width: 496, height: 30, rx: 15, fill: SOFT }, bw);
text(bw, 'localhost:5173 / checkout', { x: 192, y: 243, 'font-size': 12.5, fill: GRAY });
text(bw, 'Checkout', { x: 180, y: 302, 'font-size': 20, 'font-weight': 700, fill: INK });
const shimmer = [];
[['Standard plan', '$29.00', 336], ['Support add-on', '$13.00', 372]].forEach(([n, pr, y]) => {
  shimmer.push(el('rect', { x: 180, y: y - 8, width: 150, height: 8, rx: 4, fill: SOFT }, bw));
  text(bw, pr, { x: 660, y, 'font-size': 14, fill: GRAY, 'text-anchor': 'end' });
});
el('line', { x1: 180, x2: 660, y1: 396, y2: 396, stroke: LINE }, bw);
text(bw, 'Total', { x: 196, y: 434, 'font-size': 15, 'font-weight': 700, fill: INK });
text(bw, '$0.00', { x: 646, y: 436, 'font-size': 18, 'font-weight': 700, fill: INK, 'text-anchor': 'end' });
el('rect', { x: 180, y: 408, width: 480, height: 42, rx: 6, fill: 'rgba(1,161,225,.08)', stroke: BLUE, 'stroke-width': 2 }, bw);
el('rect', { x: 180, y: 386, width: 122, height: 20, rx: 4, fill: BLUE }, bw);
text(bw, 'div.total · 480 × 42', { x: 190, y: 400, 'font-size': 11, 'font-weight': 500, fill: '#fff' });
el('rect', { x: 470, y: 462, width: 190, height: 28, rx: 14, fill: INK }, bw);
text(bw, 'Should be $42.00', { x: 565, y: 481, 'font-size': 12.5, 'font-weight': 500, fill: '#fff', 'text-anchor': 'middle' });

// Claude Code window: you prompt, the agent answers (too optimistically) and acts
const cw = windowFrame(730, 160, 720, 480, 'claude', 'Claude Code');
const who = (label, y, ic) => { if (ic) icon(cw, ic, 760, y - 12, 16); text(cw, label, { x: 760 + (ic ? 22 : 0), y, 'font-size': 12, 'font-weight': 500, fill: GRAY }); };
const bubble = (str, y, w) => { el('rect', { x: 760, y, width: w, height: 34, rx: 17, fill: INK }, cw); text(cw, str, { x: 778, y: y + 22, 'font-size': 13.5, fill: '#fff', 'font-weight': 500 }); };
const say = (str, y) => text(cw, str, { x: 760, y, 'font-size': 14, fill: INK });
const step = (str, y) => text(cw, str, { x: 760, y, 'font-size': 13, fill: GRAY });
who('You', 220); bubble('Fix the flaky checkout test', 228, 290);
who('Claude', 292, 'claude');
say('Easy fix! I’ll just mock the clock so the test is deterministic.', 316);
step('● Edited checkout_test.py · mocked time', 340); step('● Ran pytest · 1 failed', 362);
who('You', 400); bubble('No, don’t mock the clock. Use the shared fixture.', 408, 380);
who('Claude', 470, 'claude');
say('You’re absolutely right! All fixed. Committing now.', 494);
step('● Ran pytest · 5 runs, still failing', 518); step('● Ran git commit · hook failed', 540);
el('rect', { x: 760, y: 590, width: 660, height: 32, rx: 16, fill: '#fff', stroke: LINE }, cw);
const caret1 = el('rect', { x: 778, y: 598, width: 2, height: 16, fill: INK }, cw);
text(cw, 'Reply to Claude…', { x: 788, y: 611, 'font-size': 13, fill: GRAY });

/* ================= WORLD (the timeline) ================= */
const world = g(art);
const scaffold = g(world, { opacity: 0 });
for (let k = 0; k <= 4; k++) {
  const x = X0 + k * 2 * MIN;
  el('line', { x1: x, x2: x, y1: 180, y2: 470, stroke: LINE, 'stroke-dasharray': '2 6' }, scaffold);
  text(scaffold, `9:0${k * 2}`, { x, y: 164, 'font-size': 12.5, fill: GRAY, 'text-anchor': 'middle' });
}
for (const [k, l] of Object.entries(LANE)) {
  el('line', { x1: 120, x2: 1470, y1: l.y + 50, y2: l.y + 50, stroke: LINE }, scaffold);
  icon(scaffold, k, 120, l.y - 10, 20);
  text(scaffold, l.name, { x: 150, y: l.y + (l.sub ? -2 : 5), 'font-size': 14, 'font-weight': 500, fill: INK });
  if (l.sub) text(scaffold, l.sub, { x: 150, y: l.y + 15, 'font-size': 11.5, fill: GRAY });
}

const items = [
  { id: 'b1', lane: 'browser', t: 1.0, d: 2.0, card: 'Reading pytest docs', block: 'pytest docs', ev: 1 },
  { id: 'b2', lane: 'browser', t: 3.6, d: 1.1, card: 'Inspecting the result', block: 'Inspect' },
  { id: 'c1', lane: 'claude', t: 0.3, d: 0.7, card: '“Fix the flaky test”', block: 'Ask' },
  { id: 'c2', lane: 'claude', t: 1.1, d: 1.0, card: 'Reading the code', block: 'Read' },
  { id: 'c3', lane: 'claude', t: 2.3, d: 0.7, card: 'Running the test', block: 'Test', flag: 1, ev: 1 },
  { id: 'c4', lane: 'claude', t: 3.2, d: 0.7, card: 'Running it again', block: 'Test', flag: 1, ev: 1 },
  { id: 'c5', lane: 'claude', t: 4.1, d: 0.8, card: 'Editing the test', block: 'Edit' },
  { id: 'c6', lane: 'claude', t: 5.1, d: 0.55, card: '“No, don’t mock it”', block: 'Fix', flag: 1, ev: 1 },
  { id: 'c7', lane: 'claude', t: 5.8, d: 2.0, card: 'Running it ×5', block: 'Test ×5', flag: 1, ev: 1 },
  { id: 'g1', lane: 'git', t: 2.4, d: 0.7, card: 'git status', block: 'status' },
  { id: 'g2', lane: 'git', t: 7.0, d: 0.9, card: 'git commit', block: 'Commit', flag: 1, ev: 1 },
];
// Every card starts inside the window it came from
const WIN_CENTER = { browser: [420, 370], claude: [1090, 400], git: [1090, 520] };
items.forEach((it, i) => {
  const L = LANE[it.lane];
  it.bx = X0 + it.t * MIN; it.bw = it.d * MIN; it.by = L.y - BH / 2;
  const [cx, cy] = WIN_CENTER[it.lane];
  it.sx = cx - CW / 2 + ((i % 3) - 1) * 14; it.sy = cy - CH / 2 + ((i % 4) - 1.5) * 10;
  it.g = g(world, { opacity: 0 });
  it.body = el('rect', { width: CW, height: CH, rx: 14, fill: '#fff', stroke: LINE, 'stroke-width': 1 }, it.g);
  it.icon = icon(it.g, it.lane, 14, 20, 24);
  it.tc = text(it.g, it.card, { x: 48, y: 38, 'font-size': 14, 'font-weight': 500, fill: INK });
  it.tb = text(it.g, it.block, { x: 10, y: BH / 2 + 4, 'font-size': 12, 'font-weight': 500, fill: L.text, opacity: 0 });
  gsap.set(it.g, { x: it.sx, y: it.sy, scale: 0.5, transformOrigin: `${CW / 2}px ${CH / 2}px` });
});
const byId = Object.fromEntries(items.map((i) => [i.id, i]));

// Evidence thread through the cited moments
const evItems = ['b1', 'c3', 'c4', 'c6', 'c7', 'g2'].map((id) => byId[id]);
const pts = evItems.map((i) => [i.bx + i.bw / 2, LANE[i.lane].y]);
let d = `M${pts[0][0]} ${pts[0][1]}`;
for (let i = 1; i < pts.length; i++) {
  const [x0, y0] = pts[i - 1], [x1, y1] = pts[i], m = (x1 - x0) / 2;
  d += ` C${x0 + m} ${y0} ${x1 - m} ${y1} ${x1} ${y1}`;
}
const thread = el('path', { d, fill: 'none', stroke: BLUE, 'stroke-width': 2.5, 'stroke-linecap': 'round' }, world);
const dots = pts.map(([x, y]) => el('circle', { cx: x, cy: y, r: 6, fill: BLUE, stroke: '#fff', 'stroke-width': 2 }, world));
const tlen = thread.getTotalLength();
gsap.set(thread, { strokeDasharray: tlen, strokeDashoffset: tlen });
gsap.set(dots, { attr: { r: 0 } });
world.insertBefore(thread, items[0].g); // thread runs behind the blocks

// Friction pills
const pills = [['c3', 'Retry ×2', 74], ['c6', 'You corrected', 100], ['c7', 'Loop ×5', 66], ['g2', 'Failed', 56]].map(([id, label, w]) => {
  const it = byId[id];
  const x = id === 'c7' ? it.bx + 6 : it.bx, y = it.by - 28;
  const p = g(world, { opacity: 0 });
  el('rect', { x, y, width: w, height: 22, rx: 11, fill: INK }, p);
  text(p, label, { x: x + w / 2, y: y + 15, 'font-size': 11.5, 'font-weight': 500, fill: '#fff', 'text-anchor': 'middle' });
  gsap.set(p, { transformOrigin: `${x}px ${y + 22}px`, scale: 0 });
  return p;
});

/* ---------- other days (week view) ---------- */
const WK = { s: 0.3, x: 111, y: 85, pitch: 112 };
const jitter = [0, -0.15, 0.12, -0.1, 0.08];
const days = [], dayFix = [], dayLoop = [];
for (let k = 1; k < 5; k++) {
  const dg = g(art, { opacity: 0 });
  items.forEach((it) => {
    if (it.id === 'b2' && k % 2) return;
    const isFix = it.id === 'c6';
    const dt = isFix ? jitter[k] : Math.sin(k * 7 + it.t * 3) * 0.25;
    const r = el('rect', { x: it.bx + dt * MIN, y: it.by, width: it.bw, height: BH, rx: 8, fill: LANE[it.lane].fill,
      stroke: isFix ? INK : 'none', 'stroke-width': 7, opacity: isFix ? 1 : 0.55 }, dg);
    if (isFix) dayFix.push(r);
    if (it.id === 'c7') dayLoop.push(r);
  });
  gsap.set(dg, { svgOrigin: '0 0', scale: WK.s, x: WK.x, y: WK.y });
  days.push(dg);
}
const weekHead = text(art, 'This week', { x: 150, y: 104, 'font-size': 14, 'font-weight': 700, fill: INK, opacity: 0 });
const weekHead2 = text(art, 'With the fix', { x: 150, y: 104, 'font-size': 14, 'font-weight': 700, fill: BLUE, opacity: 0 });
const dayLabels = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri'].map((n, k) =>
  text(art, n, { x: 150, y: WK.y + k * WK.pitch + 56, 'font-size': 14, 'font-weight': 500, fill: GRAY, opacity: 0 }));
const weekThread = el('line', { x1: 440, x2: 440, y1: WK.y + 62, y2: WK.y + 4 * WK.pitch + 62, stroke: BLUE,
  'stroke-width': 2.5, 'stroke-dasharray': '4 6', 'stroke-linecap': 'round', opacity: 0 }, art);

/* ---------- shared pieces ---------- */
const dm = { 'font-family': 'ui-monospace, Menlo, monospace', 'font-size': 13 };
const label = (parent, str, x, y) => text(parent, str, { x, y, 'font-size': 12.5, 'font-weight': 500, fill: GRAY });
const stat = (parent, big, small, x, y, color = INK, size = 30) => {
  text(parent, big, { x, y, 'font-size': size, 'font-weight': 700, fill: color, 'letter-spacing': '-0.5' });
  text(parent, small, { x, y: y + 22, 'font-size': 13, fill: GRAY });
};

/* ---------- Session retro: what went wrong, why, the fix, what it would have saved ---------- */
const retro = g(art, { opacity: 0 });
el('rect', { width: 700, height: 404, rx: 12, fill: '#fff', stroke: LINE }, retro);
const rHead = g(retro);
text(rHead, 'Session retro', { x: 32, y: 42, 'font-size': 15, 'font-weight': 700, fill: INK });
el('rect', { x: 408, y: 22, width: 260, height: 28, rx: 14, fill: '#fff', stroke: LINE }, rHead);
text(rHead, 'Fix the flaky checkout test', { x: 538, y: 40.5, 'font-size': 12.5, fill: GRAY, 'text-anchor': 'middle' });
const rProblem = g(retro);
label(rProblem, 'What went wrong', 32, 84);
text(rProblem, 'Claude mocked the clock, you corrected it, and the test ran 7 times.', { x: 32, y: 108, 'font-size': 16, fill: INK });
const rCause = g(retro);
label(rCause, 'Why', 32, 144);
text(rCause, 'Nothing told the agent to use the shared clock fixture.', { x: 32, y: 168, 'font-size': 16, fill: INK });
const rFix = g(retro);
label(rFix, 'What would have prevented it · AGENTS.md', 32, 204);
el('rect', { x: 32, y: 214, width: 636, height: 68, rx: 10, fill: SOFT }, rFix);
text(rFix, '  ## Testing', { ...dm, x: 44, y: 235, fill: GRAY });
el('rect', { x: 32, y: 243, width: 636, height: 28, fill: '#DDF1FB' }, rFix);
text(rFix, '+ Use the shared clock fixture. Never mock time.', { ...dm, x: 44, y: 262, fill: '#036a96' });
const rPay = g(retro);
el('line', { x1: 32, x2: 668, y1: 304, y2: 304, stroke: LINE }, rPay);
stat(rPay, '25 min', 'you would have saved', 32, 348, BLUE, 38);
stat(rPay, '7 → 2', 'test runs', 270, 348);
stat(rPay, '≈ 30k', 'fewer tokens', 430, 348);
const rSections = [rHead, rProblem, rCause, rFix, rPay];
gsap.set(rSections, { opacity: 0, y: 14 });
gsap.set(retro, { x: 770, y: 226 });
const feedR = el('path', { d: 'M705 333H770', fill: 'none', stroke: BLUE, 'stroke-width': 2.5, 'stroke-dasharray': '4 6', 'stroke-linecap': 'round', opacity: 0 }, art);

/* ---------- Weekly report: the same retro, added up ---------- */
const report = g(art, { opacity: 0 });
el('rect', { width: 660, height: 316, rx: 12, fill: '#fff', stroke: LINE }, report);
label(report, 'Weekly report', 32, 42);
text(report, 'The same retro,', { x: 32, y: 92, 'font-size': 30, 'font-weight': 700, fill: INK, 'letter-spacing': '-0.6' });
text(report, 'five times.', { x: 32, y: 128, 'font-size': 30, 'font-weight': 700, fill: INK, 'letter-spacing': '-0.6' });
text(report, 'One line in AGENTS.md would have prevented every one.', { x: 32, y: 166, 'font-size': 15, fill: '#4a4a4d' });
el('line', { x1: 32, x2: 628, y1: 196, y2: 196, stroke: LINE }, report);
stat(report, '≈ 2 h', 'you would have saved this week', 32, 250, BLUE, 38);
stat(report, '25', 'fewer test runs', 330, 250);
stat(report, '≈ 150k', 'fewer tokens', 460, 250);
gsap.set(report, { x: 780, y: 224 });

const feed = el('path', { d: 'M570 340H780', fill: 'none', stroke: BLUE, 'stroke-width': 2.5, 'stroke-dasharray': '4 6', 'stroke-linecap': 'round', opacity: 0 }, art);
const dotLink = el('path', { d: `M${DOT.x} ${DOT.y + 12}C${DOT.x} 170 1110 140 1110 200`, fill: 'none', stroke: BLUE, 'stroke-width': 2.5, 'stroke-linecap': 'round' }, art);
const linkLen = dotLink.getTotalLength();
gsap.set(dotLink, { strokeDasharray: linkLen, strokeDashoffset: linkLen, opacity: 0 });

/* ================= THE DOT (always on screen) ================= */
const dot = g(art);
const ripple = el('circle', { cx: DOT.x, cy: DOT.y, r: 6, fill: 'none', stroke: BLUE, 'stroke-width': 2, opacity: 0 }, dot);
const pulse = el('circle', { cx: DOT.x, cy: DOT.y, r: 6, fill: BLUE, opacity: 0.35 }, dot);
el('circle', { cx: DOT.x, cy: DOT.y, r: 6, fill: BLUE }, dot);
const labelAttrs = { x: DOT.x - 16, y: DOT.y + 5, 'font-size': 13, 'font-weight': 500, fill: BLUE, 'text-anchor': 'end', opacity: 0 };
const dotLabel = text(dot, 'Recording', labelAttrs);
const dotLabel2 = text(dot, 'Report ready', labelAttrs);

/* ================= captions (small, secondary) ================= */
const CAPS = [
  { at: 0, hero: 1, h: 'See where your work really goes.', p: 'You prompt your coding agent. A small dot in the top bar follows what it does, and where you spend your time.' },
  { at: 1.0, h: 'You prompt. The agent acts.', p: 'Your research, your prompts and every command it runs, as they happen.' },
  { at: 3.0, h: 'Laid out in order.', p: 'One session, minute by minute.' },
  { at: 5.0, h: 'The slow parts stand out.', p: 'Retries, corrections and loops are marked for you.' },
  { at: 7.0, h: 'Findings come with receipts.', p: 'Each one traces back to the moments that prove it.' },
  { at: 8.9, h: 'A retro after every session.', p: 'What went wrong, why, and the one change that would have prevented it, with what it would have saved.' },
  { at: 11.9, h: 'Across a week, the same retro.', p: 'Five sessions, one cause. Added up, the fix is obvious.' },
  { at: 14.7, h: 'The week you could have had.', p: 'The same work, without the corrections.' },
];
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
  gsap.to(shimmer, { opacity: 0.45, duration: 1.4, stagger: { each: 0.25, repeat: -1, yoyo: true }, ease: 'sine.inOut' }),
  gsap.fromTo(pulse, { attr: { r: 6 }, opacity: 0.4 }, { attr: { r: 16 }, opacity: 0, duration: 1.8, repeat: -1, ease: 'power1.out' }),
];

// The timeline's "camera": plain numbers written straight to the group's transform
const cam = { s: 1, x: 0, y: 0 };
const applyCam = () => world.setAttribute('transform', `matrix(${cam.s} 0 0 ${cam.s} ${cam.x} ${cam.y})`);

const tl = gsap.timeline({ defaults: { ease: 'power2.inOut' }, paused: true });

CAPS.forEach((c, i) => {
  if (!i) return;
  tl.to(caps[i - 1], { autoAlpha: 0, y: -20, duration: 0.3 }, c.at - 0.25)
    .fromTo(caps[i], { autoAlpha: 0, y: 20 }, { autoAlpha: 1, y: 0, duration: 0.35 }, c.at + 0.05);
});

// 1 · the desktop gives way: each window hands its activity to blocks on one timeline
tl.to([bw, cw], { opacity: 0, duration: 1.0, stagger: 0.1, ease: 'power1.in' }, 1.1)
  .to(bar, { opacity: 0, duration: 0.8 }, 1.4)
  .to(bg, { opacity: 0, duration: 1.0 }, 1.8)
  .to(dotLabel, { opacity: 1, duration: 0.5 }, 2.3);

[...items].sort((a, b) => a.bx - b.bx).forEach((it, i) => {
  const L = LANE[it.lane], at = 1.0 + i * 0.07;
  tl.to(it.g, { opacity: 1, duration: 0.25, ease: 'none' }, at)
    .to(it.g, { x: it.bx, y: it.by, scale: 1, duration: 1.4, ease: 'power3.inOut' }, at)
    .to(it.body, { attr: { width: it.bw, height: BH, rx: 8 }, fill: L.fill, stroke: 'rgba(11,11,12,0)', duration: 1.4, ease: 'power3.inOut' }, at)
    .to([it.icon, it.tc], { opacity: 0, duration: 0.3 }, at + 0.4)
    .to(it.tb, { opacity: 1, duration: 0.4 }, at + 1.0);
});
tl.to(scaffold, { opacity: 1, duration: 1.0 }, 2.2);

// 2 · friction is marked on the same blocks
tl.to(items.filter((i) => i.flag).map((i) => i.body), { stroke: INK, strokeWidth: 2, duration: 0.4, stagger: 0.08 }, 5.05)
  .to(pills, { scale: 1, opacity: 1, duration: 0.4, stagger: 0.1, ease: 'back.out(2)' }, 5.2);

// 3 · receipts: the rest recedes, a thread connects the moments that prove it
tl.to(items.filter((i) => !i.ev).map((i) => i.g), { opacity: 0.28, duration: 0.6 }, 7.0)
  .to(pills, { opacity: 0, duration: 0.4 }, 7.0)
  .to(thread, { strokeDashoffset: 0, duration: 1.4, ease: 'none' }, 7.2)
  .to(dots, { attr: { r: 6 }, duration: 0.3, stagger: 0.24, ease: 'back.out(2.5)' }, 7.2);

// 4 · the retro: the session steps aside, the card builds one answer at a time
tl.to(scaffold, { opacity: 0, duration: 0.5 }, 8.6)
  .to(cam, { s: 0.46, x: 15, y: 181, duration: 1.2, ease: 'power3.inOut', onUpdate: applyCam }, 8.6)
  .to(retro, { opacity: 1, y: 200, duration: 0.6, ease: 'power3.out' }, 9.2)
  .to(feedR, { opacity: 1, duration: 0.4 }, 9.4)
  .to(rSections, { opacity: 1, y: 0, duration: 0.5, stagger: 0.3, ease: 'power2.out' }, 9.4);

// 5 · the week: the session shrinks into Monday, four more slide in, the retro repeats
tl.to([retro, feedR, thread, ...dots], { opacity: 0, duration: 0.5 }, 11.9)
  .to(cam, { s: WK.s, x: WK.x, y: WK.y, duration: 1.4, ease: 'power3.inOut', onUpdate: applyCam }, 12.0)
  .to(items.filter((i) => i.id !== 'c6').map((i) => i.g), { opacity: 0.55, duration: 0.6 }, 12.2)
  .to(byId.c6.g, { opacity: 1, duration: 0.3 }, 12.2)
  .to(byId.c6.body, { strokeWidth: 7, duration: 0.6 }, 12.2);
days.forEach((dg, k) => tl.to(dg, { opacity: 1, y: WK.y + (k + 1) * WK.pitch, duration: 1.1, ease: 'power3.inOut' }, 12.5 + k * 0.12));
tl.to(dayLabels, { opacity: 1, duration: 0.5, stagger: 0.08 }, 13.1)
  .to(weekHead, { opacity: 1, duration: 0.5 }, 13.1)
  .to(weekThread, { opacity: 1, duration: 0.8 }, 13.4)
  .to(report, { opacity: 1, y: 200, duration: 0.7, ease: 'power3.out' }, 13.6)
  .to(feed, { opacity: 1, duration: 0.5 }, 13.6)
  .to(dotLink, { opacity: 1, duration: 0.1, ease: 'none' }, 13.6)
  .to(dotLink, { strokeDashoffset: 0, duration: 0.9, ease: 'power1.inOut' }, 13.6)
  .to(dotLabel, { opacity: 0, duration: 0.3 }, 13.5)
  .to(dotLabel2, { opacity: 1, duration: 0.4 }, 13.8)
  .fromTo(ripple, { attr: { r: 6 }, opacity: 0.8 }, { attr: { r: 24 }, opacity: 0, duration: 0.9, ease: 'power1.out' }, 13.6);

// 6 · the same week, with the fix: the corrections and loops are gone
tl.to([...dayFix, byId.c6.g], { opacity: 0, duration: 0.8 }, 15.1)
  .to([...dayLoop, byId.c7.body], { attr: { width: 0.8 * MIN }, duration: 1.0, ease: 'power2.inOut' }, 15.1)
  .to(byId.c7.tb, { opacity: 0, duration: 0.3 }, 15.1)
  .to(weekThread, { opacity: 0, duration: 0.5 }, 15.1)
  .to(weekHead, { opacity: 0, duration: 0.4 }, 15.1)
  .to(weekHead2, { opacity: 1, duration: 0.5 }, 15.3);

const DUR = 16.6;
tl.to({}, { duration: 0.01 }, DUR - 0.01);
window.__total = DUR;

if (reduced) {
  document.documentElement.classList.add('static');
  idle.forEach((t) => t.kill());
  tl.time(14.5);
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
