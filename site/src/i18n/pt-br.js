// Strings em português do Brasil. Mesmo formato de en.js; mantenha os dois em dia.
// O texto da página inicial fica em pt-BR.json, onde o feega consegue editar.
import messages from './pt-BR.json';

export default {
  locale: 'pt-BR',
  landing: messages.landing,
  decisions: {
    title: 'Decisões — Workflow Tracker',
    entryTitle: (t) => `${t} — Workflow Tracker`,
    list: 'Decisões',
    count: (n) => `${n} ${n === 1 ? 'decisão' : 'decisões'}`,
    statusNone: 'Sem dados ainda', statusGood: 'Seguida', statusPartly: 'Seguida em parte', statusBad: 'Ainda não seguida', notMeasured: 'Não medida',
    of: (a, b) => `${a} de ${b}`,
    skillUsed: (uses, tokens) => `Skill usada ${uses} vezes, ${tokens} tokens. `,
    noEffect: 'Sem efeito', notEnough: 'Dados insuficientes',
    fewer: (n) => `${n}% a menos`, more: (n) => `${n}% a mais`, noChange: 'Sem mudança',
    tokensDetail: (b, a, nb, na) => `${b} → ${a} por tarefa, a partir de ${nb} e ${na} tarefas. Não prova a causa.`,
    copyTitle: 'Copiar um prompt para o seu agente de código. Ele propõe a mudança e espera o seu sim.',
    copyAria: 'Copiar um prompt para o seu agente de código', copied: 'Copiado', promptBox: 'Prompt para copiar',
    problem: 'Problema', decision: 'Decisão', where: 'Onde', followed: 'Seguida', tokens: 'Tokens', updates: 'Atualizações', related: 'Relacionadas',
    back: 'Voltar para as decisões', before: (c) => `Antes: ${c}.`,
    from: (d) => `Contada a partir de ${d}, quando passou a valer.`,
    foot: (d) => `Medido em ${d}. “Antes” cobre até 30 dias antes de cada decisão, quando há dados.`,
  },
  steal: {
    intro: 'Uma pessoa desenvolvedora publicou uma mudança em como trabalha com agentes de código. Ajude-me a adotar a ideia no meu próprio projeto.',
    source: 'Fonte', title: 'Título', problem: 'Problema que o autor tinha', decision: 'O que o autor decidiu',
    update: (d) => `Atualização posterior (${d})`,
    steps: 'Faça isto, em ordem:',
    read: '1. Leia o arquivo de instruções do meu projeto (CLAUDE.md ou AGENTS.md) e a minha pasta de skills, se houver. Anote como eu trabalho hoje.',
    apply: '2. Decida se a ideia se aplica ao meu projeto. Se não se aplicar, diga por quê e pare.',
    change: 'a menor mudança que dê o mesmo efeito: uma edição no arquivo de instruções e/ou uma skill (um SKILL.md com nome e descrição) quando a ideia for um procedimento repetível. Mostre o texto exato e o caminho do arquivo',
    propose: (c) => `3. Proponha ${c}.`,
    wait: '4. Espere o meu sim antes de editar ou criar qualquer arquivo.',
  },
};
