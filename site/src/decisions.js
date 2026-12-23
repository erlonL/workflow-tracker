import './styles.css';
import published from '../decisions/decisions.json';
import translations from '../decisions/decisions.pt.json';
import metrics from '../decisions/metrics.json';
import { dict, lang } from './i18n/index.js';
import { promptFor } from './steal.js';

const D = dict.decisions;

// The Portuguese page shows decisions.pt.json over the English entry, by id. A
// decision with no translation yet, or a field it leaves out, stays English.
// `decisions verify` fails the deploy when a translation is out of date.
function localized(d) {
  const t = lang === 'pt-BR' && translations.find((x) => x.id === d.id);
  if (!t) return d;
  return {
    ...d,
    title: t.title ?? d.title,
    problem: t.problem ?? d.problem,
    where: t.where ?? d.where,
    decision: t.decision ?? d.decision,
    updates: d.updates.map((u, i) => ({ ...u, text: t.updates?.[i]?.text ?? u.text })),
    metric: { ...d.metric, ...t.metric },
  };
}
const decisions = published.map(localized);

const add = (parent, tag, text, cls) => {
  const n = document.createElement(tag);
  if (text) n.textContent = text;
  if (cls) n.className = cls;
  parent.appendChild(n);
  return n;
};
const num = (n) => n.toLocaleString(dict.locale);
// Dates are calendar days, already in the author's time zone.
const date = (iso, year) => new Date(`${iso.slice(0, 10)}T00:00:00Z`)
  .toLocaleDateString(dict.locale, { month: 'short', day: 'numeric', year: year ? 'numeric' : undefined, timeZone: 'UTC' });
const of = (c) => D.of(num(c.followed), num(c.total));

function status({ followed, total }) {
  if (!total) return [D.statusNone, 'none'];
  const p = followed / total;
  if (p >= 0.9) return [D.statusGood, 'good'];
  if (p >= 0.5) return [D.statusPartly, 'none'];
  return [followed ? D.statusRarely : D.statusBad, 'bad'];
}

// Each kind of gain gives a headline and a line of detail. A verdict from the
// measure replaces a headline that would claim a difference.
const verdict = (g, head) => (g.verdict === 'few' ? D.fewRecords : g.verdict === 'chance' ? D.noDifference : head);
const gains = {
  tokens: ({ n, ...g }) => {
    const change = n.without ? Math.round((n.with / n.without - 1) * 100) : 0;
    const head = change > 0 ? D.more(change) : change < 0 ? D.fewer(-change) : D.noChange;
    return [verdict(g, head), D.tokensDetail(num(n.with), num(n.without))];
  },
  retries: ({ n }) => (n.commits ? [D.of(num(n.rejected), num(n.commits)), D.retriesDetail] : [D.statusNone, '']),
  capture: ({ n, ...g }) => [verdict(g, D.captureHead(num(n.secBefore), num(n.secAfter))),
    D.captureDetail(num(n.nBefore), num(n.nAfter), num(n.failBefore), num(n.failAfter))],
  shipping: ({ n, ...g }) => [verdict(g, D.shippingHead(num(n.callsBefore), num(n.callsAfter))),
    D.shippingDetail(num(n.nAfter), num(n.callsAfter), num(n.failAfter), num(n.nBefore), num(n.callsBefore), num(n.failBefore))],
  models: ({ n }) => {
    if (!n.total) return [D.statusNone, ''];
    const pct = (x) => Math.round((x / n.total) * 100);
    return [D.modelsHead(pct(n.cheaper)), `${D.modelsRest(pct(n.costlier))} ${D.modelsBefore(num(n.sessionsBefore), n.helpersBefore)}`];
  },
};

// second is the box beside "Followed": what else the decision was meant to
// change. It returns a heading, a headline and a line of detail.
function second(d, m) {
  const use = m.skill ? D.skillUsed(num(m.skill.uses), num(m.skill.tokens)) : '';
  if (d.metric.noTokens) return [D.tokens, d.metric.tokensHead || D.noEffect, use + d.metric.noTokens];
  if (!m.gain) return [D.tokens, D.notMeasured, use];
  const [head, detail] = gains[m.gain.kind](m.gain);
  return [D.gainTitle[m.gain.kind], head, [detail, use].filter(Boolean).join(' ')];
}

const $ = (sel) => document.querySelector(sel);
const sorted = [...decisions].sort((a, b) => new Date(b.accepted) - new Date(a.accepted));
const day = (d) => d.accepted.slice(0, 10);
const label = (d) => {
  const m = metrics.decisions[d.id];
  if (!m) return null;
  return d.metric.kind === 'none' ? [D.notMeasured, 'none'] : status(m.after);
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
      status.textContent = D.copied;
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
        box.setAttribute('aria-label', D.promptBox);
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
  $('#count').textContent = D.count(hits.length);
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
  const back = add(crumb, 'a', D.list, 'text');
  back.href = `./${location.search}`;
  crumb.append(` / ${day(d)}`);
  const head = add(e, 'div', '', 'entry-head');
  add(head, 'h1', d.title);
  const btn = add(head, 'button', '', 'copy');
  btn.type = 'button';
  btn.title = D.copyTitle;
  btn.setAttribute('aria-label', D.copyAria);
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
  add(section(body, D.problem), 'p', d.problem);
  add(section(body, D.decision), 'p', d.decision);
  add(section(body, D.where), 'p', d.where);

  if (m) {
    const stats = add(body, 'div', '', 'stats');
    const f = section(stats, D.followed);
    add(f, 'p', m.after.total ? of(m.after) : d.metric.kind === 'none' ? D.notMeasured : D.statusNone, 'big');
    const unit = m.after.total ? `${d.metric.unit}.` : '';
    // With a random assignment, the other group is not an earlier time.
    const other = d.metric.kind === 'random-split' ? D.withoutRules : D.before;
    const before = m.before.total ? other(of(m.before)) : '';
    const chance = m.gain?.followedChance ? D.chance : '';
    const from = d.effective ? D.from(date(d.effective, true)) : '';
    add(f, 'p', [unit, before, chance, from, d.metric.note].filter(Boolean).join(' '));
    if (m.days.length) {
      const days = add(f, 'div', '', 'days');
      m.days.slice(-7).forEach((x) => add(days, 'span', `${date(x.date)}: ${num(x.followed)}/${num(x.total)}`));
    }
    const [heading, big, detail] = second(d, m);
    const t = section(stats, heading);
    add(t, 'p', big, 'big');
    if (detail) add(t, 'p', detail);
  }

  if (d.updates.length) {
    const u = section(body, D.updates);
    d.updates.forEach((x) => add(u, 'p', `${date(x.date)}: ${x.text}`));
  }

  const related = sorted.filter((x) => x.id !== d.id && (day(x) === day(d) || x.metric.kind === d.metric.kind)).slice(0, 5);
  if (related.length) {
    const r = add(e, 'section', '', 'related');
    add(r, 'h2', D.related);
    const ul = add(r, 'ul');
    related.forEach((x) => {
      const a = add(add(ul, 'li'), 'a', x.title, 'text');
      a.href = `${location.search}#${x.id}`;
    });
  }
  const bk = add(e, 'a', D.back, 'text back');
  bk.href = `./${location.search}`;
}

// ---------- routing: #id shows one decision, no hash shows the list ----------
function route() {
  const d = decisions.find((x) => x.id === location.hash.slice(1));
  $('#lang').href = `${$('#lang').getAttribute('href').split(/[?#]/)[0]}${location.search}${location.hash}`;
  $('#index').hidden = !!d;
  $('#entry').hidden = !d;
  $('.lead').hidden = !!d;
  $('h1').hidden = !!d;
  document.title = d ? D.entryTitle(d.title) : D.title;
  if (d) renderEntry(d);
  else renderList();
  window.scrollTo(0, 0);
}
q.value = new URLSearchParams(location.search).get('q') || '';
q.addEventListener('input', renderList);
$('#reset').addEventListener('click', (ev) => { ev.preventDefault(); q.value = ''; renderList(); q.focus(); });
window.addEventListener('hashchange', route);
route();
$('#foot').textContent = D.foot(date(metrics.measured, true));
