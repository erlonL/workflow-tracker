#!/usr/bin/env node
// Stands in for the workflow-tracker binary so the real GTK window shows the
// same fixtures as the mock:
//   WORKFLOW_TRACKER_BIN=$PWD/stub.mjs gjs -m ../workflow-tracker@erlonl/analyze-window.js
import { sessionsFor, LOG } from './fixtures.js';

const [cmd, ...args] = process.argv.slice(2);
const flag = n => args[args.indexOf(n) + 1];

if (cmd === 'sessions') {
  const [y, m, d] = flag('--since').split('-').map(Number);
  const list = sessionsFor(new Date(y, m - 1, d), Number(flag('--min-messages')));
  console.log(JSON.stringify(list.map(s => ({ ...s, start: s.start.toISOString(), end: s.end.toISOString() }))));
} else if (cmd === 'analyze') {
  for (const line of LOG) {
    console.error(line);
    await new Promise(r => setTimeout(r, 1500));
  }
}
