// A port of the render logic in ../workflow-tracker@erlonl/analyze-window.js.
// Names follow the GJS methods (_render, _subtitle, ...).
import { NOW, mondayOf, sessionsFor, LOG, REPORT_ID } from './fixtures.js';

const DAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const MODELS = ['default', 'haiku', 'sonnet', 'opus'];
const EFFORTS = ['default', 'low', 'medium', 'high', 'xhigh', 'max'];

const pad = n => String(n).padStart(2, '0');
const dateKey = d => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
const dayLabel = d => `${DAYS[d.getDay()]} ${d.getDate()} ${MONTHS[d.getMonth()]}`;
const clock = d => `${pad(d.getHours())}:${pad(d.getMinutes())}`;
const esc = s => s.replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);

function addDays(d, n) {
  const r = new Date(d.getFullYear(), d.getMonth(), d.getDate());
  r.setDate(r.getDate() + n);
  return r;
}

const $ = id => document.getElementById(id);

// Dev-only scenarios, applied on top of the live state.
const SCENARIOS = {
  idle: 'Idle',
  running: 'Running',
  done: 'Done',
  failed: 'Failed',
  cancelled: 'Cancelled',
  listError: 'List error',
  empty: 'Empty week',
};

// Dev-only: open the Timeline page in one of its states.
const TL_STATES = { loaded: 'Loaded', loading: 'Loading', failed: 'Failed' };
function setTimelineState(name) {
  clearTimeout(tlTimer);
  state.page = 'timeline';
  state.tlFail = name === 'failed';
  state.tlWeek = null;
  if (name === 'loading') {
    state.tl = 'loading';
    state.tlWeek = dateKey(state.weekStart); // stays until the dev picks another state
    renderTimeline();
  } else {
    ensureTimeline();
  }
  document.querySelectorAll('#dev button[data-t]').forEach(b => b.classList.toggle('on', b.dataset.t === name));
}

const state = {
  weekStart: mondayOf(NOW),
  min: 4,
  parallel: 3,
  combos: { sessionModel: 0, sessionEffort: 0, synthModel: 0, synthEffort: 0 },
  scenario: 'idle',
  sessions: [],
  checks: new Map(), // session ID -> boolean
  expanded: new Set(), // day keys whose fold is open
  page: 'sessions', // _pages.visible_child_name
  tl: 'view', // _tlStack.visible_child_name: loading | view | error
  tlWeek: null, // _tlWeek, the week the timeline page shows
  tlFail: false, // dev only: make the timeline command fail
};

const FOLD_AFTER = 3; // sessions shown per day before the rest fold

const running = () => state.scenario === 'running';

// Every session can be ticked by hand. Only new ones start ticked.
const status = s => (!s.valid ? 'short' : s.covered_by ? 'done' : 'new');
const tip = s => (s.covered_by ? `Analyzed by run ${s.covered_by}` : !s.valid ? `Too short, needs at least ${state.min} messages` : '');

function subtitle(s) {
  let t = `${clock(s.start)}–${clock(s.end)} · ${s.user_messages} messages`;
  if (!s.valid) t += ` · too short (needs at least ${state.min})`;
  return t;
}

function load() {
  state.sessions = sessionsFor(state.weekStart, state.min, state.scenario === 'empty');
  // _render creates every CheckButton again, so each load resets the ticks.
  state.checks = new Map();
  for (const s of state.sessions)
    state.checks.set(s.id, status(s) === 'new');
  render();
}

function selectDay(list) {
  for (const s of list)
    if (status(s) === 'new') state.checks.set(s.id, true);
  render();
}

function levelClass(done) {
  // GtkLevelBar offsets are absolute values: low 0.25, high 0.75, full 1.0.
  // Counts are whole numbers, so only a value of exactly 1 lands on "full"
  // (green); 0 is empty and 2 or more is past every offset (the accent).
  return done === 1 ? 'full' : '';
}

function render() {
  const start = state.weekStart;
  const end = addDays(start, 7);
  $('next').disabled = !(start < mondayOf(NOW));
  $('week-label').textContent = `Week of ${dayLabel(start)} – ${dayLabel(addDays(end, -1))}`;
  $('form').classList.toggle('insensitive', running());
  $('weekbar').classList.toggle('insensitive', running()); // _setBusy

  const byDay = new Map();
  for (let i = 0; i < 7; i++) byDay.set(dateKey(addDays(start, i)), []);
  for (const s of state.sessions) {
    const k = dateKey(s.start);
    if (!byDay.has(k)) byDay.set(k, []);
    byDay.get(k).push(s);
  }

  // Coverage per day: analyzed of the sessions that are long enough.
  const strip = $('strip');
  strip.replaceChildren();
  for (let i = 0; i < 7; i++) {
    const day = addDays(start, i);
    const list = byDay.get(dateKey(day));
    const valid = list.filter(s => s.valid);
    const done = valid.filter(s => s.covered_by);
    const col = document.createElement('button');
    col.className = 'flat';
    col.dataset.gtk = 'Gtk.Button (flat)';
    col.dataset.day = dateKey(day);
    col.dataset.gjs = '_render: coverage strip column, _selectDay';
    col.title = `${list.length} sessions, ${valid.length} long enough, ${done.length} analyzed`;
    const max = Math.max(valid.length, 1);
    col.innerHTML = `
      <span class="day" data-gtk="Gtk.Label (caption-heading)" data-gjs="_render: strip day label">${DAYS[day.getDay()]} ${day.getDate()}</span>
      <span class="levelbar" data-day="${dateKey(day)}" role="progressbar" data-gtk="Gtk.LevelBar" data-gjs="_render: strip level bar"><i class="${levelClass(done.length)}" style="width:${(done.length / max) * 100}%"></i></span>
      <span class="count" data-gtk="Gtk.Label (caption, dim-label)" data-gjs="_render: strip count">${valid.length ? `${done.length} of ${valid.length}` : '·'}</span>`;
    col.onclick = () => selectDay(list);
    strip.append(col);
  }

  const days = [...byDay.keys()].sort().reverse().filter(k => byDay.get(k).length > 0);
  const box = $('sessions');
  box.replaceChildren();
  if (days.length === 0) {
    const none = document.createElement('div');
    none.className = 'empty';
    none.dataset.gtk = 'Gtk.Label (dim-label)';
    none.dataset.gjs = '_render: No sessions this week';
    none.textContent = 'No sessions this week';
    box.append(none);
  }
  const head = document.createElement('div');
  head.className = 'sessions-head';
  head.dataset.gtk = 'Gtk.Box';
  head.dataset.gjs = '_render: head';
  head.innerHTML = '<span class="heading" data-gtk="Gtk.Label (heading)" data-gjs="_render: head label">Sessions</span><button data-gtk="Gtk.Button" data-gjs="_render: selectNew, _selectDay">Select new ones</button>';
  head.querySelector('button').onclick = () => selectDay(state.sessions);
  box.append(head);

  for (const k of days) {
    const sessions = byDay.get(k).sort((a, b) => a.start - b.start);
    const group = document.createElement('section');
    group.className = 'group';
    group.dataset.gtk = 'Adw.PreferencesGroup';
    group.dataset.gjs = '_render: day group';
    group.innerHTML = `<h2 class="group-title">${esc(dayLabel(sessions[0].start))}</h2><div class="rows"></div>`;
    const rows = group.querySelector('.rows');
    const open = state.expanded.has(k);
    for (const s of open ? sessions : sessions.slice(0, FOLD_AFTER)) {
      const row = document.createElement('div');
      const on = !!state.checks.get(s.id);
      row.className = `row clickable status-${status(s)}${on ? ' picked' : ''}`;
      row.title = tip(s);
      row.dataset.gtk = 'Adw.ActionRow';
      row.dataset.sessionId = s.id;
      row.dataset.gjs = '_render: session row, _subtitle, status css class, tooltip';
      row.innerHTML = `
        <span class="check${state.checks.get(s.id) ? ' on' : ''}" data-session-id="${s.id}" role="checkbox" aria-checked="${!!state.checks.get(s.id)}" data-gtk="Gtk.CheckButton (row prefix)" data-gjs="_render: check, stored in _checks by session ID (read by _chosen)"></span>
        <span class="text"><span class="row-title">${esc(s.project || 'unassigned')}</span>
        <span class="row-subtitle">${esc(subtitle(s))}</span></span>`;
      row.onclick = () => { state.checks.set(s.id, !state.checks.get(s.id)); render(); };
      rows.append(row);
    }
    if (sessions.length > FOLD_AFTER) {
      const more = document.createElement('div');
      more.className = 'row clickable fold';
      more.dataset.gtk = 'Adw.ActionRow (activatable)';
      more.dataset.gjs = '_render: fold row, _expanded';
      more.setAttribute('role', 'button');
      more.setAttribute('aria-expanded', String(open));
      const folded = sessions.slice(FOLD_AFTER);
      const ticked = folded.filter(s => state.checks.get(s.id)).length;
      const label = open ? 'Show fewer' : `${ticked}/${folded.length} sessions selected`;
      more.innerHTML = `<span class="text"><span class="row-title">${label}</span></span><span class="chevron${open ? ' up' : ''}"></span>`;
      more.onclick = () => {
        if (open) state.expanded.delete(k); else state.expanded.add(k);
        render();
      };
      rows.append(more);
    }
    box.append(group);
  }
  renderOptions();
  refreshButton();
  renderTimeline();
}

// ---- Timeline page -------------------------------------------------------
// The page below is a stand-in for the file "workflow-tracker timeline" writes
// (spec 004). The window does not draw it: _ensureTimeline runs the command and
// WebKit loads the file. What the window adds is the click and the colours.

const PALETTE = ['#2f6fdf', '#d9622b', '#2a9d6f', '#9b4fd0', '#c23a63', '#a3891c'];
const DAY_W = 190;
const TRACK_H = 11;
const LANE_H = 62;

function timelineHtml() {
  const start = state.weekStart;
  const lanes = [];
  for (const s of [...state.sessions].sort((a, b) => a.start - b.start)) {
    const name = s.project || 'unassigned';
    if (!lanes.includes(name)) lanes.push(name);
  }
  const x = d => {
    const day = Math.round((new Date(d.getFullYear(), d.getMonth(), d.getDate()) - start) / 864e5);
    const h = d.getHours() + d.getMinutes() / 60;
    return 8 + day * DAY_W + ((Math.min(Math.max(h, 8), 22) - 8) / 14) * (DAY_W - 16);
  };
  const width = 7 * DAY_W + 16;
  const height = 24 + lanes.length * LANE_H;
  const laneY = i => 24 + i * LANE_H + 22;
  let svg = '';
  for (let i = 0; i < 7; i++) {
    const day = addDays(start, i);
    svg += `<line class="day" x1="${8 + i * DAY_W}" x2="${8 + i * DAY_W}" y1="0" y2="${height}"/><text class="dayl" x="${12 + i * DAY_W}" y="14">${esc(dayLabel(day))}</text>`;
  }
  lanes.forEach((name, i) => {
    svg += `<line class="lane" stroke="${PALETTE[i % PALETTE.length]}" x1="0" x2="${width}" y1="${laneY(i)}" y2="${laneY(i)}"/>`;
  });
  // Overlapping sessions of one lane stack in parallel tracks.
  const ends = lanes.map(() => []);
  for (const s of [...state.sessions].sort((a, b) => a.start - b.start)) {
    const li = lanes.indexOf(s.project || 'unassigned');
    let t = ends[li].findIndex(e => e <= s.start);
    if (t < 0) t = ends[li].length;
    ends[li][t] = s.end;
    const ly = laneY(li), ty = ly + (t + 1) * TRACK_H;
    const x1 = x(s.start), x2 = Math.max(x(s.end), x1 + 12);
    const c = PALETTE[li % PALETTE.length];
    const cls = state.checks.get(s.id) ? ' wt-picked' : s.covered_by ? ' wt-done' : !s.valid ? ' wt-short' : '';
    const t1 = `<title>s-claude-${s.id}\n${clock(s.start)} – ${clock(s.end)}\n${s.user_messages} user messages${tip(s) ? '\n' + esc(tip(s)) : ''}</title>`;
    svg += `<path class="sess${cls}" data-id="s-claude-${s.id}" stroke="${c}" d="M${x1} ${ly} C${x1 + 5} ${ly} ${x1 + 1} ${ty} ${x1 + 6} ${ty} L${x2 - 6} ${ty} C${x2 - 1} ${ty} ${x2 - 5} ${ly} ${x2} ${ly}">${t1}</path>`;
    svg += `<line class="run${cls}" data-session="s-claude-${s.id}" stroke="${c}" x1="${x1}" x2="${x2}" y1="${ty}" y2="${ty}">${t1}</line>`;
  }
  const labels = lanes.map((name, i) =>
    `<div class="ll" style="top:${24 + i * LANE_H}px;height:${LANE_H}px"><span style="background:${PALETTE[i % PALETTE.length]}"></span>${esc(name)}</div>`).join('');
  return `<h1>Workflow timeline</h1>
    <div class="meta">${dateKey(start)} → ${dateKey(addDays(start, 7))} · ${lanes.length} lanes · ${state.sessions.length} sessions</div>
    <div class="wrap"><div class="labels" style="height:${height}px">${labels}</div>
    <div class="tscroll"><svg width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">${svg}</svg></div></div>
    <h2>Blocks</h2><p class="more">The blocks table, as the page draws it.</p>`;
}

function renderTimeline() {
  const onTl = state.page === 'timeline';
  $('page-sessions').hidden = onTl;
  $('page-timeline').hidden = !onTl;
  $('tab-sessions').classList.toggle('on', !onTl);
  $('tab-timeline').classList.toggle('on', onTl);
  $('tab-sessions').setAttribute('aria-selected', String(!onTl));
  $('tab-timeline').setAttribute('aria-selected', String(onTl));
  for (const k of ['loading', 'view', 'error']) $(`tl-${k}`).hidden = state.tl !== k;
  if (onTl && state.tl === 'view') {
    const view = $('tl-view');
    const left = view.scrollLeft, top = view.scrollTop;
    view.innerHTML = timelineHtml();
    view.scrollLeft = left;
    view.scrollTop = top;
  }
  if (!onTl) $('weekbar').classList.remove('raised');
  else syncEdges();
}

// _ensureTimeline: once per week, when its page is open. The mock waits a
// moment where the real command takes a few seconds.
let tlTimer = null;
function ensureTimeline(force = false) {
  const key = dateKey(state.weekStart);
  if (state.page !== 'timeline' || (!force && state.tlWeek === key)) return;
  state.tlWeek = key;
  state.tl = 'loading';
  clearTimeout(tlTimer);
  tlTimer = setTimeout(() => {
    if (state.tlFail) {
      state.tlWeek = null;
      $('tl-error-text').textContent = 'timeline failed';
      state.tl = 'error';
    } else {
      state.tl = 'view';
    }
    renderTimeline();
  }, 700);
  renderTimeline();
}

// A click on a session branch ticks or unticks its row. It does nothing while
// an analysis runs, like the rest of the form.
$('tl-view').addEventListener('click', e => {
  const el = e.target.closest('.sess[data-id^="s-"], .run[data-session]');
  if (!el || running()) return;
  const id = /^s-[^-]+-(.+)$/.exec(el.dataset.id || el.dataset.session)[1];
  if (state.checks.has(id)) { state.checks.set(id, !state.checks.get(id)); render(); }
});
$('tl-retry').onclick = () => { state.tlWeek = null; ensureTimeline(); };
for (const tab of [$('tab-sessions'), $('tab-timeline')])
  tab.onclick = () => { state.page = tab.dataset.page; renderTimeline(); ensureTimeline(); };

function spinRow(title, subtitleText, key, min, max, field) {
  return `<div class="row" data-gtk="Adw.SpinRow" data-gjs="${field}"><span class="text"><span class="row-title">${title}</span>${subtitleText ? `<span class="row-subtitle">${subtitleText}</span>` : ''}</span>
    <span class="spin"><span class="value">${state[key]}</span><button data-spin="${key}" data-d="-1" data-min="${min}" data-max="${max}">−</button><button data-spin="${key}" data-d="1" data-min="${min}" data-max="${max}">+</button></span></div>`;
}

function comboRow(title, key, values) {
  const opts = values.map((v, i) => `<option value="${i}"${state.combos[key] === i ? ' selected' : ''}>${v}</option>`).join('');
  return `<div class="row" data-gtk="Adw.ComboRow" data-gjs="_${key}, _buildOptions, _combo, _comboValue"><span class="text"><span class="row-title">${title}</span></span>
    <span class="combo"><select data-combo="${key}">${opts}</select></span></div>`;
}

function renderOptions() {
  const el = $('options');
  el.innerHTML = `<h2 class="group-title" data-gtk="Adw.PreferencesGroup title" data-gjs="_buildOptions">Options</h2><div class="rows">
    ${spinRow('Minimum user messages', 'A session with fewer is too short for a retro', 'min', 1, 50, '_minRow, _buildOptions')}
    ${comboRow('Session model', 'sessionModel', MODELS)}
    ${comboRow('Session effort', 'sessionEffort', EFFORTS)}
    ${comboRow('Merge model', 'synthModel', MODELS)}
    ${comboRow('Merge effort', 'synthEffort', EFFORTS)}
    ${spinRow('Parallel runs', '', 'parallel', 1, 8, '_parallelRow, _buildOptions')}
    <div class="row" data-gtk="Adw.ActionRow" data-gjs="_buildOptions: Result row (no field)"><span class="text"><span class="row-title">Result</span><span class="row-subtitle">Added to the newest report</span></span></div>
  </div>`;
  el.querySelectorAll('[data-spin]').forEach(b => {
    b.onclick = () => {
      const key = b.dataset.spin;
      state[key] = Math.min(+b.dataset.max, Math.max(+b.dataset.min, state[key] + +b.dataset.d));
      if (key === 'min') load(); else render();
    };
  });
  el.querySelectorAll('[data-combo]').forEach(s => {
    s.onchange = () => { state.combos[s.dataset.combo] = +s.value; };
  });
}

const chosen = () => state.sessions.filter(s => state.checks.get(s.id));

function refreshButton() {
  const b = $('run');
  if (running()) {
    b.textContent = 'Cancel';
    b.classList.remove('suggested-action');
    b.classList.add('destructive-action');
    b.disabled = false;
    return;
  }
  b.classList.remove('destructive-action');
  b.classList.add('suggested-action');
  const picked = chosen();
  const n = picked.length;
  const again = picked.filter(s => s.covered_by).length;
  b.textContent = (n === 1 ? 'Analyze 1 session' : `Analyze ${n} sessions`) + (again ? ` (${again} again)` : '');
  b.disabled = n === 0;
}

function showBanner(title, reportId, error = false) {
  $('banner').hidden = false;
  $('banner').classList.toggle('error', error);
  $('banner-title').textContent = title;
  $('banner-button').hidden = !reportId;
}

let first = true;
function setScenario(name) {
  const prev = state.scenario;
  state.scenario = name;
  $('banner').hidden = true;
  $('log').hidden = true;
  if (name === 'running' || name === 'done' || name === 'failed' || name === 'cancelled') {
    $('log').hidden = false;
    $('log-text').textContent = (name === 'running' ? LOG.slice(0, 5) : LOG).join('\n');
  }
  if (name === 'done') showBanner(`Added 3 suggestions to report ${REPORT_ID}`, REPORT_ID);
  if (name === 'failed') showBanner(`Analysis failed, see reports/${REPORT_ID}/run.json`, null, true);
  if (name === 'cancelled') showBanner('Analysis cancelled', null);
  if (name === 'listError') showBanner('Could not list the sessions: sessions failed', null, true);
  document.querySelectorAll('#dev button').forEach(b => b.classList.toggle('on', b.dataset.s === name));
  // _run calls _load when a run ends; starting one keeps the ticks.
  if (first || prev === 'empty' || ['empty', 'done', 'failed', 'cancelled'].includes(name)) load();
  else render();
}

// Adw.ToolbarView draws an edge under the header bar and over the bottom bar
// only while the content scrolls beneath them.
const scroller = document.querySelector('.scroller');
function syncEdges() {
  // The edge sits under the last top bar (the week bar), and only on the
  // sessions page: the web view does not scroll under it.
  $('weekbar').classList.toggle('raised', state.page === 'sessions' && scroller.scrollTop > 0);
  document.querySelector('.bottombar').classList.toggle('raised', scroller.scrollTop + scroller.clientHeight < scroller.scrollHeight - 1);
}
scroller.addEventListener('scroll', syncEdges);
new ResizeObserver(syncEdges).observe(document.querySelector('.page'));

$('prev').onclick = () => { state.weekStart = addDays(state.weekStart, -7); load(); ensureTimeline(); };
$('next').onclick = () => { state.weekStart = addDays(state.weekStart, 7); load(); ensureTimeline(); };
$('this-week').onclick = () => { state.weekStart = mondayOf(NOW); load(); ensureTimeline(); };
$('run').onclick = () => setScenario(running() ? 'cancelled' : 'running');

$('dev').innerHTML = '<span class="label">State</span>' +
  Object.entries(SCENARIOS).map(([k, v]) => `<button data-s="${k}">${v}</button>`).join('') +
  '<span class="label">Timeline page</span>' +
  Object.entries(TL_STATES).map(([k, v]) => `<button data-t="${k}">${v}</button>`).join('');
$('dev').onclick = e => {
  if (e.target.dataset.s) setScenario(e.target.dataset.s);
  if (e.target.dataset.t) setTimelineState(e.target.dataset.t);
};

setScenario('idle');
first = false;
// Dev: open straight on a Timeline state, e.g. index.html#failed
const HASH_STATES = { timeline: 'loaded', loading: 'loading', failed: 'failed' };
if (HASH_STATES[location.hash.slice(1)]) setTimelineState(HASH_STATES[location.hash.slice(1)]);
