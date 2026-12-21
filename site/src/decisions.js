import './styles.css';
import decisions from '../decisions/decisions.json';
import metrics from '../decisions/metrics.json';
import { promptFor } from './steal.js';

const add = (parent, tag, text, cls) => {
  const n = document.createElement(tag);
  if (text) n.textContent = text;
  if (cls) n.className = cls;
  parent.appendChild(n);
  return n;
};
const num = (n) => n.toLocaleString('en');
// Dates are calendar days, already in the author's time zone.
const date = (iso, year) => new Date(`${iso.slice(0, 10)}T00:00:00Z`)
  .toLocaleDateString('en', { month: 'short', day: 'numeric', year: year ? 'numeric' : undefined, timeZone: 'UTC' });
const of = (c) => `${num(c.followed)} of ${num(c.total)}`;

function status({ followed, total }) {
  if (!total) return ['No data yet', 'none'];
  const p = followed / total;
  if (p >= 0.9) return ['Followed', 'good'];
  return p >= 0.5 ? ['Partly followed', 'none'] : ['Not followed yet', 'bad'];
}

// tokens returns a headline and a line of detail.
function tokens(d, m) {
  const use = m.skill ? `Skill used ${num(m.skill.uses)} times, ${num(m.skill.tokens)} tokens. ` : '';
  if (d.metric.noTokens) return [d.metric.tokensHead || 'No effect', use + d.metric.noTokens];
  const t = m.tokens;
  if (!t || t.before === null || t.after === null) return ['Not enough data', use];
  const change = Math.round((1 - t.after / t.before) * 100);
  const head = change > 0 ? `${change}% fewer` : change < 0 ? `${-change}% more` : 'No change';
  return [head, `${use}${num(t.before)} → ${num(t.after)} per task, from ${t.nBefore} and ${t.nAfter} tasks. Not proof of cause.`];
}

const $ = (sel) => document.querySelector(sel);
const sorted = [...decisions].sort((a, b) => new Date(b.accepted) - new Date(a.accepted));
const day = (d) => d.accepted.slice(0, 10);
const label = (d) => {
  const m = metrics.decisions[d.id];
  if (!m) return null;
  return d.metric.kind === 'none' ? ['Not measured', 'none'] : status(m.after);
};
const haystack = (d) => [d.title, d.problem, d.where, d.decision, ...d.updates.map((u) => u.text)].join(' ').toLowerCase();

// A decision with kind "none" is not measured, and its status already says so.
const kindTag = (parent, d) => d.metric.kind !== 'none' && add(parent, 'code', d.metric.kind, 'tag');

// Steal this: an icon button that copies a prompt for the visitor's own agent.
// If the clipboard is blocked, the prompt is shown in a read-only box to copy by hand.
const base = () => `${location.origin}${location.pathname}`;
const SVG = 'http://www.w3.org/2000/svg';
const COPY = ['M5 15V6a2 2 0 0 1 2-2h9', 'M11 9h7a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2h-7a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z'];
const CHECK = ['M5 12.5l4.5 4.5L19 7.5'];
function icon(paths) {
  const svg = document.createElementNS(SVG, 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('class', 'ico sm');
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('fill', 'none');
  svg.setAttribute('stroke', 'currentColor');
  svg.setAttribute('stroke-width', '2');
  svg.setAttribute('stroke-linecap', 'round');
  svg.setAttribute('stroke-linejoin', 'round');
  paths.forEach((d) => {
    const p = document.createElementNS(SVG, 'path');
    p.setAttribute('d', d);
    svg.appendChild(p);
  });
  return svg;
}
function stealButton(btn, status, text) {
  btn.replaceChildren(icon(COPY));
  btn.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(text());
      btn.replaceChildren(icon(CHECK));
      btn.classList.add('done');
      status.textContent = 'Copied';
      setTimeout(() => {
        btn.replaceChildren(icon(COPY));
        btn.classList.remove('done');
        status.textContent = '';
      }, 2000);
    } catch {
      let box = btn.parentElement.querySelector('textarea');
      if (!box) {
        box = document.createElement('textarea');
        box.readOnly = true;
        box.className = 'steal-box';
        box.setAttribute('aria-label', 'Prompt to copy');
        btn.parentElement.appendChild(box);
      }
      box.value = text();
      box.rows = 12;
      box.select();
    }
  });
}

// Meta: the metric kind as a tag, then the status. Only a decision not followed gets the pill.
function meta(parent, d) {
  const n = add(parent, 'span', '', 'meta');
  kindTag(n, d);
  const s = label(d);
  if (s) add(n, 'span', s[0], s[1] === 'bad' ? 'pill' : '');
  return n;
}

// ---------- index ----------
const q = $('#q');
function renderList() {
  const term = q.value.trim().toLowerCase();
  const list = $('#list');
  list.replaceChildren();
  const hits = sorted.filter((d) => !term || haystack(d).includes(term));
  const days = [...new Set(hits.map(day))];
  days.forEach((iso) => {
    const g = add(list, 'section', '', 'group');
    add(g, 'h2', date(iso, true));
    const ul = add(g, 'ul');
    hits.filter((d) => day(d) === iso).forEach((d) => {
      const a = add(add(ul, 'li'), 'a', '', 'row');
      a.href = `#${d.id}`;
      add(a, 'span', d.title, 't');
      meta(a, d);
    });
  });
  $('#count').textContent = `${hits.length} ${hits.length === 1 ? 'decision' : 'decisions'}`;
  $('#empty').hidden = hits.length > 0;
  const url = new URL(location.href);
  term ? url.searchParams.set('q', q.value.trim()) : url.searchParams.delete('q');
  history.replaceState(null, '', url);
  return hits;
}

// ---------- entry ----------
function renderEntry(d) {
  const m = metrics.decisions[d.id];
  const e = $('#entry');
  e.replaceChildren();
  const crumb = add(e, 'p', '', 'crumb');
  const back = add(crumb, 'a', 'Decisions', 'text');
  back.href = `./${location.search}`;
  crumb.append(` / ${day(d)}`);
  const head = add(e, 'div', '', 'entry-head');
  add(head, 'h1', d.title);
  const btn = add(head, 'button', '', 'copy');
  btn.type = 'button';
  btn.title = 'Copy a prompt for your coding agent. It proposes the change and waits for your yes.';
  btn.setAttribute('aria-label', 'Copy a prompt for your coding agent');
  const status = add(head, 'span', '', 'sr-only');
  status.setAttribute('aria-live', 'polite');
  stealButton(btn, status, () => promptFor(d, base()));
  const mt = add(e, 'p', '', 'meta');
  add(mt, 'span', day(d));
  kindTag(mt, d);
  const s = label(d);
  if (s) add(mt, 'span', s[0], s[1] === 'bad' ? 'pill' : '');

  const body = add(e, 'div', '', 'body');
  const section = (parent, heading) => {
    const n = add(parent, 'section');
    add(n, 'h2', heading);
    return n;
  };
  add(section(body, 'Problem'), 'p', d.problem);
  add(section(body, 'Decision'), 'p', d.decision);
  add(section(body, 'Where'), 'p', d.where);

  if (m) {
    const stats = add(body, 'div', '', 'stats');
    const f = section(stats, 'Followed');
    add(f, 'p', m.after.total ? of(m.after) : d.metric.kind === 'none' ? 'Not measured' : 'No data yet', 'big');
    const unit = m.after.total ? `${d.metric.unit}.` : '';
    const before = m.before.total ? `Before: ${of(m.before)}.` : '';
    const from = d.effective ? `Counted from ${date(d.effective, true)}, when it took effect.` : '';
    add(f, 'p', [unit, before, from, d.metric.note].filter(Boolean).join(' '));
    if (m.days.length) {
      const days = add(f, 'div', '', 'days');
      m.days.slice(-7).forEach((x) => add(days, 'span', `${date(x.date)}: ${num(x.followed)}/${num(x.total)}`));
    }
    const [big, detail] = tokens(d, m);
    const t = section(stats, 'Tokens');
    add(t, 'p', big, 'big');
    if (detail) add(t, 'p', detail);
  }

  if (d.updates.length) {
    const u = section(body, 'Updates');
    d.updates.forEach((x) => add(u, 'p', `${date(x.date)}: ${x.text}`));
  }

  const related = sorted.filter((x) => x.id !== d.id && (day(x) === day(d) || x.metric.kind === d.metric.kind)).slice(0, 5);
  if (related.length) {
    const r = add(e, 'section', '', 'related');
    add(r, 'h2', 'Related');
    const ul = add(r, 'ul');
    related.forEach((x) => {
      const a = add(add(ul, 'li'), 'a', x.title, 'text');
      a.href = `${location.search}#${x.id}`;
    });
  }
  const bk = add(e, 'a', 'Back to decisions', 'text back');
  bk.href = `./${location.search}`;
}

// ---------- routing: #id shows one decision, no hash shows the list ----------
function route() {
  const d = decisions.find((x) => x.id === location.hash.slice(1));
  $('#index').hidden = !!d;
  $('#entry').hidden = !d;
  $('.lead').hidden = !!d;
  $('h1').hidden = !!d;
  document.title = d ? `${d.title} — Workflow Tracker` : 'Decisions — Workflow Tracker';
  if (d) renderEntry(d);
  else renderList();
  window.scrollTo(0, 0);
}
q.value = new URLSearchParams(location.search).get('q') || '';
q.addEventListener('input', renderList);
$('#reset').addEventListener('click', (ev) => { ev.preventDefault(); q.value = ''; renderList(); q.focus(); });
window.addEventListener('hashchange', route);
route();
$('#foot').textContent =
  `Measured ${date(metrics.measured, true)}. "Before" covers up to 30 days before each decision, where data exists.`;
