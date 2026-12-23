import en from './en.js';
import ptBr from './pt-br.js';

// The page sets its language in <html lang>; anything but pt-BR is English.
export const lang = document.documentElement.lang === 'pt-BR' ? 'pt-BR' : 'en';
export const dict = lang === 'pt-BR' ? ptBr : en;

// Write it as {t('landing.scenes.1.h')}, alone in its element: feega reads that
// form and edits the string in en.json or pt-BR.json.
export const t = (key) => key.split('.').reduce((node, part) => node[part], dict);
