// English strings. pt-br.js has the same shape; keep the two in step.
// The landing text is in en.json, where feega can edit it.
import messages from './en.json';

export default {
  locale: 'en',
  landing: messages.landing,
  decisions: {
    title: 'Decisions — Workflow Tracker',
    entryTitle: (t) => `${t} — Workflow Tracker`,
    list: 'Decisions',
    count: (n) => `${n} ${n === 1 ? 'decision' : 'decisions'}`,
    statusNone: 'No data yet', statusGood: 'Followed', statusPartly: 'Partly followed', statusRarely: 'Mostly not followed', statusBad: 'Not followed yet', notMeasured: 'Not measured',
    of: (a, b) => `${a} of ${b}`,
    skillUsed: (uses, tokens) => `Skill used ${uses === '1' ? 'once' : `${uses} times`}, ${tokens} tokens. `,
    noEffect: 'No effect', fewRecords: 'Too few to tell', noDifference: 'No clear difference',
    fewer: (n) => `${n}% fewer`, more: (n) => `${n}% more`, noChange: 'No change',
    withoutRules: (c) => `Without the rules: ${c}.`, chance: 'Could still be chance.',
    // What each decision was meant to change: a heading, a detail and, where
    // the headline is not a count or a verdict, the words for it.
    gainTitle: { tokens: 'Tokens', retries: 'Retries', capture: 'Capture', shipping: 'Shipping', models: 'Models' },
    tokensDetail: (w, o) => `${w} with the rules, ${o} without, median per task. Sessions got the rules at random.`,
    retriesDetail: 'commit commands were rejected by the hook. Time saved on explaining or undoing commits is not measured: there is only one such request before the hook to compare with.',
    captureHead: (b, a) => `${b} s → ${a} s`,
    captureDetail: (nb, na, fb, fa) => `Median time to the first screenshot, from ${nb} captures before and ${na} after. A step failed in ${fb} before and ${fa} after. Projects and scripts also changed, so this is not proof of cause.`,
    shippingHead: (b, a) => `${b} → ${a} commands`,
    shippingDetail: (na, ca, fa, nb, cb, fb) => `Pull-request tasks since: ${na}, median ${ca} Git and gh commands, ${fa} with a failure. Before: ${nb} tasks, ${cb} commands, ${fb} with a failure.`,
    modelsHead: (p) => `${p}% on a cheaper model`,
    modelsRest: (costlier) => `of helper tokens. ${costlier ? `${costlier}% ran on a costlier model.` : "The rest ran on the session's model."}`,
    modelsBefore: (s, h) => `Nothing to compare with: ${s} sessions were recorded before the decision and ${h || 'none'} used a helper.`,
    copyTitle: 'Copy a prompt for your coding agent. It proposes the change and waits for your yes.',
    copyAria: 'Copy a prompt for your coding agent', copied: 'Copied', promptBox: 'Prompt to copy',
    problem: 'Problem', decision: 'Decision', where: 'Where', followed: 'Followed', tokens: 'Tokens', updates: 'Updates', related: 'Related',
    back: 'Back to decisions', before: (c) => `Before: ${c}.`,
    from: (d) => `Counted from ${d}, when it took effect.`,
    foot: (d) => `Measured ${d}. "Before" covers up to 30 days before each decision, where data exists.`,
  },
  steal: {
    intro: 'A developer published a change to how they work with coding agents. Help me adopt the idea in my own project.',
    source: 'Source', title: 'Title', problem: 'Problem the author had', decision: 'What the author decided',
    update: (d) => `Later update (${d})`,
    steps: 'Do this, in order:',
    read: '1. Read my project instruction file (CLAUDE.md or AGENTS.md) and my skills folder, if any. Note how I work today.',
    apply: '2. Decide whether the idea applies to my project. If it does not, say why and stop.',
    change: 'the smallest change that gives the same effect: an edit to the instruction file, and/or a skill (a SKILL.md with a name and a description) when the idea is a repeatable procedure. Show the exact text and the file path',
    propose: (c) => `3. Propose ${c}.`,
    wait: '4. Wait for my yes before you edit or create any file.',
  },
};
