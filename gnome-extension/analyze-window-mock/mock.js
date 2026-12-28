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

const state = {
  weekStart: mondayOf(NOW),
  min: 4,
  parallel: 3,
  combos: { sessionModel: 0, sessionEffort: 0, synthModel: 0, synthEffort: 0 },
  scenario: 'idle',
  sessions: [],
  checks: new Map(), // session ID -> boolean
  expanded: new Set(), // day keys whose fold is open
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

function levelClass(done, max) {
  // GtkLevelBar offsets are absolute values: low 0.25, high 0.75, full 1.0.
  if (done >= 1) return 'full';
  if (done < 0.25 || max === 0) return 'low';
  return '';
}

function render() {
  const start = state.weekStart;
  const end = addDays(start, 7);
  $('next').disabled = !(start < mondayOf(NOW));
  $('week-label').textContent = `Week of ${dayLabel(start)} – ${dayLabel(addDays(end, -1))}`;
  $('form').classList.toggle('insensitive', running());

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
      <span class="levelbar" data-day="${dateKey(day)}" role="progressbar" data-gtk="Gtk.LevelBar" data-gjs="_render: strip level bar"><i class="${levelClass(done.length, valid.length)}" style="width:${(done.length / max) * 100}%"></i></span>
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
      more.innerHTML = `<span class="text"><span class="row-title">${label}</span></span><span class="chevron">${open ? '▴' : '▾'}</span>`;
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
}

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

$('prev').onclick = () => { state.weekStart = addDays(state.weekStart, -7); load(); };
$('next').onclick = () => { state.weekStart = addDays(state.weekStart, 7); load(); };
$('this-week').onclick = () => { state.weekStart = mondayOf(NOW); load(); };
$('run').onclick = () => setScenario(running() ? 'cancelled' : 'running');

$('dev').innerHTML = '<span class="label">State</span>' +
  Object.entries(SCENARIOS).map(([k, v]) => `<button data-s="${k}">${v}</button>`).join('');
$('dev').onclick = e => { if (e.target.dataset.s) setScenario(e.target.dataset.s); };

setScenario('idle');
first = false;
