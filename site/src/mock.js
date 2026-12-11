// Entirely invented data. It mirrors the shapes the real digest uses
// (id | time | dur | actor | activity | object | focus) without any real paths or names.

export const SESSION = 'a41c9e07';

export const STEPS = [
  { key: 'hero',    label: 'Scattered', title: 'Your agents forget.<br>So do you.',
    body: 'Prompts in a chat, commits in a repo, hours in three windows. Nothing connects them, and Claude Code deletes its own transcripts after 30 days.' },
  { key: 'capture', label: 'Capture',   title: 'Three signals.<br>One clock.',
    body: 'Window focus (app ids only), Git commands from Trace2 with exit codes, and Claude Code sessions. All recorded locally, all on the same time axis.' },
  { key: 'merge',   label: 'Merge',     title: 'One timeline<br>per session.',
    body: 'A script folds the lanes into a digest. Repeated reads collapse, focus shows only when it changes, and a 4 MB transcript becomes about 15 KB.' },
  { key: 'flag',    label: 'Flag',      title: 'Friction,<br>flagged.',
    body: 'Retries, corrections, rephrasings, loops and long idle gaps are marked. They are heuristic candidates, not verdicts.' },
  { key: 'observe', label: 'Observe',   title: 'Pain points,<br>with receipts.',
    body: 'An agent reads the digest and writes what slowed you down. Every claim cites a row id. It records observations and gives no advice yet.' },
  { key: 'report',  label: 'Report',    title: 'Across a week,<br>patterns.',
    body: 'The same pain point in five sessions becomes one suggestion with evidence and a way to tell it helped. You decide. The tracker never applies anything.' },
];

// Lanes for the capture step. t is minutes from 09:00, d is duration in minutes.
export const LANES = [
  { name: 'Window focus', blocks: [
    { t: 0.2, d: 2.4, text: 'Editor' }, { t: 2.6, d: 2.6, text: 'Terminal' },
    { t: 5.2, d: 0.8, text: 'Browser' }, { t: 6.0, d: 1.6, text: 'Terminal' } ] },
  { name: 'Git', blocks: [
    { t: 2.1, d: 0.5, text: 'status' }, { t: 5.9, d: 0.6, text: 'commit', err: true } ] },
  { name: 'Claude session', blocks: [
    { t: 0.3, d: 0.5, text: 'prompt' }, { t: 0.8, d: 1.2, text: 'read ×3' },
    { t: 2.0, d: 0.7, text: 'pytest', err: true }, { t: 2.8, d: 0.7, text: 'pytest', err: true },
    { t: 3.6, d: 0.9, text: 'edit' }, { t: 5.0, d: 0.3, text: 'prompt' },
    { t: 5.4, d: 1.8, text: 'pytest ×5' } ] },
];
export const AXIS_MINUTES = 8;

// Digest rows. sig is the signal that flags the row (used by the Flag step).
export const ROWS = [
  { id: 'a1.0',   time: '09:02:11', dur: '2s',  actor: 'user',  act: 'prompt', obj: 'Fix the flaky checkout test, it fails every third run', focus: 'Editor' },
  { id: 'a2.0+2', time: '09:02:15', dur: '4s',  actor: 'agent', act: 'read',   obj: '×3: checkout_test.py, clock.py, conftest.py', focus: '' },
  { id: 'a3.0',   time: '09:02:40', dur: '38s', actor: 'agent', act: 'run',    obj: 'pytest checkout_test.py → failed', focus: 'Terminal', sig: 'retry' },
  { id: 'a4.0',   time: '09:03:30', dur: '41s', actor: 'agent', act: 'run',    obj: 'pytest checkout_test.py → failed', focus: '', sig: 'retry' },
  { id: 'a5.0',   time: '09:04:20', dur: '1m',  actor: 'agent', act: 'edit',   obj: 'checkout_test.py (sleep before assert)', focus: '' },
  { id: 'u6.0',   time: '09:05:02', dur: '5s',  actor: 'user',  act: 'prompt', obj: "no, don't mock the clock", focus: 'Browser', sig: 'correction' },
  { id: 'a7.0+4', time: '09:05:30', dur: '1m48s', actor: 'agent', act: 'run',  obj: '×5: pytest checkout_test.py -x', focus: 'Terminal', sig: 'loop' },
  { id: 'g8.0',   time: '09:06:00', dur: '1s',  actor: 'agent', act: 'git',    obj: 'git commit -m "stabilize checkout test" → exit 1', focus: '' },
];

export const SIGNALS = {
  retry:      { text: 'retry:pytest ×2',     ids: ['a3.0', 'a4.0'] },
  correction: { text: 'correction ×1',       ids: ['u6.0'] },
  loop:       { text: 'loop:pytest ×5',      ids: ['a7.0'] },
};

export const OBSERVATION = {
  pain:     'The same failing test ran seven times while the shared clock fixture stayed untouched.',
  evidence: ['a3.0', 'a4.0', 'u6.0', 'a7.0'],
  cause:    'The edit targeted the test body (a sleep), not the fixture the failure came from.',
  intent:   'Make the checkout test deterministic.',
};

// Five sessions on different days, with the correction landing at a similar spot.
export const WEEK = [
  { day: 'Mon', at: 0.34 }, { day: 'Tue', at: 0.52 }, { day: 'Wed', at: 0.28 },
  { day: 'Thu', at: 0.61 }, { day: 'Fri', at: 0.45 },
];

export const SUGGESTION = {
  headline: 'The rule “don’t mock the clock” was re-explained in 5 sessions.',
  change:   'Add one line to AGENTS.md: use the shared clock fixture, never mock time.',
  measure:  'Corrections that start with “no, don’t mock” should drop to zero next week.',
};
