// Prompts a visitor pastes into their own coding agent. They are built from the
// published decisions, so a new decision needs no change here. The decision text
// is first person, so the prompt labels it as the author's.

const date = (iso) => iso.slice(0, 10);

const READ = '1. Read my project instruction file (CLAUDE.md or AGENTS.md) and my skills folder, if any. Note how I work today.';
const CHANGE = 'the smallest change that gives the same effect: an edit to the instruction file, and/or a skill (a SKILL.md with a name and a description) when the idea is a repeatable procedure. Show the exact text and the file path';
const WAIT = '4. Wait for my yes before you edit or create any file.';

function body(d) {
  const lines = [
    `Title: ${d.title}`,
    `Problem the author had: ${d.problem}`,
    `What the author decided: ${d.decision}`,
  ];
  d.updates.forEach((u) => lines.push(`Later update (${date(u.date)}): ${u.text}`));
  return lines.join('\n');
}

// promptFor builds the prompt for one decision. base is the page URL without the hash.
export function promptFor(d, base) {
  return [
    'A developer published a change to how they work with coding agents. Help me adopt the idea in my own project.',
    '',
    `Source: ${base}#${d.id}`,
    body(d),
    '',
    'Do this, in order:',
    READ,
    '2. Decide whether the idea applies to my project. If it does not, say why and stop.',
    `3. Propose ${CHANGE}.`,
    WAIT,
  ].join('\n');
}

// promptForAll builds one prompt that covers every decision in ds.
export function promptForAll(ds, base) {
  const items = ds.map((d, i) => `Decision ${i + 1} (${base}#${d.id})\n${body(d)}`);
  return [
    `A developer published ${ds.length} changes to how they work with coding agents. Help me adopt the ones that fit my own project.`,
    '',
    items.join('\n\n'),
    '',
    'Do this, in order:',
    READ,
    '2. For each decision, decide whether the idea applies to my project. Say why for each one that does not.',
    `3. For the ones that apply, propose ${CHANGE}. Then ask which ones I want.`,
    WAIT,
  ].join('\n');
}
