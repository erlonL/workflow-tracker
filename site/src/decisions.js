import './styles.css';
import decisions from '../decisions/decisions.json';
import metrics from '../decisions/metrics.json';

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

// Line icons on a 24px grid.
const ICONS = {
  // one per metric kind
  commits: '<circle cx="12" cy="12" r="4"/><path d="M2 12h6M16 12h6"/>',
  'orca-hooks': '<path d="M9 2v5M15 2v5M6 7h12v4a6 6 0 0 1-12 0zM12 17v5"/>',
  'git-noise': '<path d="M3 5h18l-7 8.5V20l-4-2v-4.5z"/>',
  subagents: '<circle cx="12" cy="5" r="2.5"/><circle cx="5" cy="19" r="2.5"/><circle cx="19" cy="19" r="2.5"/><path d="M12 7.5V12M5 16.5V12h14v4.5"/>',
  commands: '<rect x="3" y="4.5" width="18" height="15" rx="3"/><path d="M7.5 10l3 2.5-3 2.5M13 15h3.5"/>',
  skill: '<path d="M13 2L4 14h7l-1 8 9-12h-7z"/>',
  // one per row
  problem: '<path d="M12 3.5L22 20.5H2z"/><path d="M12 10v4.5M12 17.4v.1"/>',
  decision: '<circle cx="12" cy="12" r="9"/><path d="M8 12.2l2.8 2.8L16 9.5"/>',
  where: '<path d="M12 21.5s7-6.4 7-11.5a7 7 0 0 0-14 0c0 5.100 7 11.5 7 11.5z"/><circle cx="12" cy="10" r="2.5"/>',
  followed: '<path d="M4 4v16h16"/><path d="M8 15l3.500-4 3 2.500L19 8"/>',
  tokens: '<ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v6c0 1.700 3.600 3 8 3s8-1.300 8-3V6M4 12v6c0 1.700 3.600 3 8 3s8-1.300 8-3v-6"/>',
  updates: '<path d="M4 12a8 8 0 1 0 2.500-5.800L4 8.500M4 4v4.500h4.500"/><path d="M12 8v4.500l3 1.800"/>',
};
const icon = (parent, name) => {
  const n = add(parent, 'span', '', 'icon');
  n.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true">${ICONS[name] || ICONS.decision}</svg>`;
};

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

const list = document.querySelector('#list');
[...decisions].sort((a, b) => new Date(b.accepted) - new Date(a.accepted)).forEach((d) => {
  const m = metrics.decisions[d.id];
  const card = add(list, 'article', '', 'card');

  const head = add(card, 'header');
  icon(head, d.metric.kind);
  const title = add(head, 'div');
  add(title, 'h2', d.title);
  add(title, 'p', `Accepted ${date(d.accepted, true)}`, 'when');
  if (m) {
    const [label, tone] = d.metric.kind === 'none' ? ['Not measured', 'none'] : status(m.after);
    add(head, 'span', label, `pill ${tone}`);
  }

  const section = (parent, name, label) => {
    const n = add(parent, 'section');
    icon(n, name);
    const body = add(n, 'div');
    add(body, 'h3', label);
    return body;
  };
  add(section(card, 'problem', 'Problem'), 'p', d.problem);
  add(section(card, 'decision', 'Decision'), 'p', d.decision);
  add(section(card, 'where', 'Where'), 'p', d.where);

  if (m) {
    const stats = add(card, 'div', '', 'stats');
    const f = section(stats, 'followed', 'Followed');
    add(f, 'p', m.after.total ? of(m.after) : d.metric.kind === 'none' ? 'Not measured' : 'No data yet', 'big');
    const unit = m.after.total ? `${d.metric.unit}.` : '';
    const before = m.before.total ? `Before: ${of(m.before)}.` : '';
    add(f, 'p', [unit, before, d.metric.note].filter(Boolean).join(' '));
    if (m.days.length) {
      const days = add(f, 'div', '', 'days');
      m.days.slice(-7).forEach((x) => add(days, 'span', `${date(x.date)}: ${num(x.followed)}/${num(x.total)}`));
    }
    const [big, detail] = tokens(d, m);
    const t = section(stats, 'tokens', 'Tokens');
    add(t, 'p', big, 'big');
    if (detail) add(t, 'p', detail);
  }

  if (d.updates.length) {
    const u = section(card, 'updates', 'Updates');
    d.updates.forEach((x) => add(u, 'p', `${date(x.date)}: ${x.text}`));
  }
});
document.querySelector('#foot').textContent =
  `Measured ${date(metrics.measured, true)}. "Before" covers up to 30 days before each decision, where data exists.`;
