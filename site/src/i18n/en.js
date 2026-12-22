// English strings. pt-br.js has the same shape; keep the two in step.
export default {
  locale: 'en',
  landing: {
    bar: { activities: 'Activities', clock: 'Sun 9:00' },
    // The week's evidence, drawn on the desktop: the git log and the chat. Second item marks the lines to flag.
    log: {
      title: 'git log · api',
      lines: [
        ['feat: add /users/merge', 0], ['  routes · handlers · schemas · tests', 1],
        ['feat: add /invoices/export', 0], ['  routes · handlers · schemas · tests · docs', 0],
        ['feat: add /orders/refund', 0], ['  routes · handlers · schemas · tests', 1],
        ['… 11 endpoints, 6 without docs/api.md', 0],
      ],
    },
    chat: {
      title: 'Claude Code', you: 'You', claude: 'Claude',
      ask1: 'Add /orders/refund. Context first, Problem errors, a test, docs.', ask1W: 520,
      say1: 'Done! I added the route, the handler, the schema and the test.',
      step1a: '● Edited routes.py, handlers.py, schemas.py · 4 files', step1b: '● Ran pytest · 12 passed',
      ask2: 'You skipped docs/api.md again. Same rules as the last 10.', ask2W: 470,
      say2: 'Sorry! Updating docs/api.md now.',
      step2a: '● Edited docs/api.md', step2b: '● Ran git commit · feat: add /orders/refund',
      reply: 'Reply to Claude…',
    },
    popup: { title: 'Your week is ready', sub: '6 suggestions · Sun 9:00', review: 'Review' },
    kinds: { skill: 'SKILL', optimization: 'OPTIMIZATION', workflow: 'WORKFLOW', angle: 'NEW ANGLE' },
    digest: {
      title: 'Your week · Sun 9:00', count: '6 suggestions', fit: 'Fits your week',
      source: 'From 23 sessions across 4 repositories',
      // [kind, title, figure]; the first one is the one that fits
      rows: [
        ['skill', 'Turn “add an endpoint” into a /endpoint skill', '11 prompts'],
        ['workflow', 'Say a change works only after the check', '4 sessions'],
        ['optimization', 'Keep settled decisions in CLAUDE.md', '3 re-proposals'],
        ['angle', 'Finished work sat 2 days without a commit', '2 days'],
        ['skill', 'Write release notes from your merged commits', '6 prompts'],
        ['optimization', 'Stop polling a long run with sleep', '7 min polling'],
      ],
    },
    detail: {
      fit: 'Fits your week', accept: 'Accept', accepted: 'Drafted',
      title: 'A /endpoint skill for new endpoints',
      showedLabel: 'What the week showed', showed: 'You asked for a new endpoint 11 times. 6 commits left out docs/api.md.',
      sources: ['Git · 11 commits, same 4 paths', 'Claude · same prompt, 11 times', 'Focus · docs open before 8'],
      changeLabel: 'Suggested change · .claude/skills/endpoint/SKILL.md',
      fixHead: '  ---', fixLine1: '+ name: endpoint', fixLine2: '+ description: route, handler, schema, test, docs/api.md entry',
      helpedLabel: 'How you will tell it helped', helped: 'Fewer endpoint prompts, and docs/api.md in every endpoint commit.',
    },
    after: {
      label: 'Next week', line: '/endpoint used in 9 of 11 requests.',
      // [label, figure, detail]
      tiles: [
        ['FOLLOWED', '9 of 11', 'requests used /endpoint'],
        ['THE PROBLEM', '0 of 11', 'commits missing docs/api.md (was 6)'],
      ],
      note: 'Counted from Git and your transcripts, not estimated.',
    },
    // at: scroll time in seconds (not language dependent)
    caps: [
      { hero: 1, h: 'Every Sunday, your week comes back as suggestions.', p: 'A small dot in your top bar reads your week of Git, window focus and coding-agent sessions, and points at what repeats.' },
      { h: 'A green popup, once a week.', p: 'Sunday 9:00. Six suggestions, ready when you are.' },
      { h: 'Skills, fixes, workflow changes, new angles.', p: 'Each suggestion cites the sessions behind it.' },
      { h: 'One pattern, three sources.', p: 'Git: 11 endpoints, the same four paths. Claude Code: the same prompt, 11 times. Focus: the docs open before 8.' },
      { h: 'You decide. It only drafts.', p: 'Accepting stages a draft. You approve it at the terminal; nothing is applied for you.' },
      { h: 'Then it counts whether it held.', p: 'Next week: /endpoint used in 9 of 11 requests; docs/api.md missing in 0 (was 6 of 11).' },
    ],
  },
  decisions: {
    title: 'Decisions — Workflow Tracker',
    entryTitle: (t) => `${t} — Workflow Tracker`,
    list: 'Decisions',
    count: (n) => `${n} ${n === 1 ? 'decision' : 'decisions'}`,
    statusNone: 'No data yet', statusGood: 'Followed', statusPartly: 'Partly followed', statusBad: 'Not followed yet', notMeasured: 'Not measured',
    of: (a, b) => `${a} of ${b}`,
    skillUsed: (uses, tokens) => `Skill used ${uses} times, ${tokens} tokens. `,
    noEffect: 'No effect', notEnough: 'Not enough data',
    fewer: (n) => `${n}% fewer`, more: (n) => `${n}% more`, noChange: 'No change',
    tokensDetail: (b, a, nb, na) => `${b} → ${a} per task, from ${nb} and ${na} tasks. Not proof of cause.`,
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
