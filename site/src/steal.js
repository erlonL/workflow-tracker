// Prompts a visitor pastes into their own coding agent. They are built from the
// published decisions, so a new decision needs no change here. The decision text
// is first person, so the prompt labels it as the author's. The wording of the
// prompt follows the page language.
import { dict } from './i18n/index.js';

const S = dict.steal;
const date = (iso) => iso.slice(0, 10);

function body(d) {
  const lines = [
    `${S.title}: ${d.title}`,
    `${S.problem}: ${d.problem}`,
    `${S.decision}: ${d.decision}`,
  ];
  d.updates.forEach((u) => lines.push(`${S.update(date(u.date))}: ${u.text}`));
  return lines.join('\n');
}

// promptFor builds the prompt for one decision. base is the page URL without the hash.
export function promptFor(d, base) {
  return [
    S.intro,
    '',
    `${S.source}: ${base}#${d.id}`,
    body(d),
    '',
    S.steps,
    S.read,
    S.apply,
    S.propose(S.change),
    S.wait,
  ].join('\n');
}
