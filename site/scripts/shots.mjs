// Usage: node scripts/shots.mjs <outDir> [width height] [en|br]
import { chromium } from 'playwright';
import { createServer } from 'vite';
import { mkdirSync } from 'node:fs';

const [out = '/tmp/wt-shots', w = '1440', h = '900', lang = 'en'] = process.argv.slice(2);
mkdirSync(out, { recursive: true });
const server = await createServer({ root: new URL('..', import.meta.url).pathname, server: { port: 5199 }, logLevel: 'error' });
await server.listen();
const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH });
const page = await browser.newPage({ viewport: { width: +w, height: +h } });
page.on('pageerror', (e) => console.log('PAGEERROR', e.message));
await page.goto(`http://localhost:5199/${lang}/`);
await page.waitForTimeout(500);
for (const s of [0, 2.0, 4.6, 6.2, 8.4, 10.8]) {
  await page.evaluate((v) => window.__goto(v), s);
  await page.waitForTimeout(1800);
  await page.screenshot({ path: `${out}/step-${s}.png` });
}
await browser.close();
await server.close();
