// Invented sessions in the shape of `workflow-tracker sessions`. The same
// week is returned for every Monday; only the current week has covered ones.

export const NOW = new Date();

export function mondayOf(d) {
  const m = new Date(d.getFullYear(), d.getMonth(), d.getDate());
  m.setDate(m.getDate() - ((m.getDay() + 6) % 7));
  return m;
}

// day offset from Monday, project, start, end, user messages, covered_by
const WEEK = [
  [0, 'api-gateway', '09:12', '10:03', 12, '20261221-0900'],
  [0, 'web-app', '11:30', '11:41', 2, ''],
  [0, 'web-app', '14:05', '15:20', 18, '20261221-0900'],
  [1, 'api-gateway', '09:40', '10:52', 9, '20261221-0900'],
  [1, 'data-pipeline', '13:15', '14:02', 7, ''],
  [1, 'web-app', '16:30', '16:44', 3, ''],
  [2, 'docs-site', '10:05', '10:12', 1, ''],
  [3, 'data-pipeline', '09:00', '11:10', 22, ''],
  [3, 'api-gateway', '15:20', '16:00', 6, ''],
  [5, 'side-project', '20:10', '21:30', 14, ''],
  [6, 'web-app', '10:00', '10:40', 8, ''],
  [6, '', '17:20', '17:35', 5, ''],
  // A busy day, to exercise the fold (Thursday).
  [3, 'web-app', '11:30', '12:05', 11, ''],
  [3, 'docs-site', '12:20', '12:28', 2, ''],
  [3, 'data-pipeline', '13:00', '13:50', 16, ''],
  [3, 'web-app', '14:10', '14:55', 10, ''],
  [3, 'side-project', '16:10', '16:40', 6, ''],
  [3, 'api-gateway', '17:05', '17:50', 8, ''],
  [3, 'web-app', '18:30', '19:20', 13, ''],
];

const pad = n => String(n).padStart(2, '0');

export function sessionsFor(monday, minMessages, empty = false) {
  if (empty)
    return [];
  const week = Math.round((monday - mondayOf(NOW)) / (7 * 864e5));
  return WEEK.map(([day, project, from, to, n, covered], i) => {
    const d = new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + day);
    const at = hhmm => {
      const [h, m] = hhmm.split(':').map(Number);
      return new Date(d.getFullYear(), d.getMonth(), d.getDate(), h, m);
    };
    return {
      id: `s${week}-${pad(i)}`,
      project,
      start: at(from),
      end: at(to),
      user_messages: n,
      valid: n >= minMessages,
      covered_by: week === 0 ? covered : '',
    };
  });
}

export const LOG = [
  'workflow-tracker: 5 sessions, 3 parallel',
  'workflow-tracker: retro s0-04 (data-pipeline) started',
  'workflow-tracker: retro s0-07 (data-pipeline) started',
  'workflow-tracker: retro s0-08 (api-gateway) started',
  'workflow-tracker: retro s0-04 done, 2 findings',
  'workflow-tracker: retro s0-08 done, 1 finding',
  'workflow-tracker: retro s0-07 done, 3 findings',
  'workflow-tracker: merging into report 20261227-1830',
];

export const REPORT_ID = '20261227-1830';
