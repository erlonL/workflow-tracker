import en from './en.js';
import ptBr from './pt-br.js';

// The page sets its language in <html lang>; anything but pt-BR is English.
export const lang = document.documentElement.lang === 'pt-BR' ? 'pt-BR' : 'en';
export const dict = lang === 'pt-BR' ? ptBr : en;
