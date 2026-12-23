// Records a scripted scroll through the site and encodes assets/readme/timeline.{mp4,gif}.
// Usage: CHROME_PATH=/path/to/chrome node scripts/record.mjs   (CHROME_PATH optional)
// Records the English page, which the README shows.
import { chromium } from 'playwright';
import { createServer } from 'vite';
import { execFileSync } from 'node:child_process';
import { mkdirSync, readdirSync, renameSync, rmSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));
const outDir = fileURLToPath(new URL('../../assets/readme/', import.meta.url));
const tmp = '/tmp/wt-record';
rmSync(tmp, { recursive: true, force: true });
mkdirSync(outDir, { recursive: true });

const server = await createServer({ root, server: { port: 5198 }, logLevel: 'error' });
await server.listen();
const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH });
const ctx = await browser.newContext({
  viewport: { width: 1280, height: 720 },
  recordVideo: { dir: tmp, size: { width: 1280, height: 720 } },
});
const opened = Date.now();
const page = await ctx.newPage();
await page.goto('http://localhost:5198/en/');
// The video starts with the page still unstyled; that stretch is cut off below.
await page.waitForFunction(() => window.__total);
// The README shows the animation alone, without the site header and the scroll bar under it.
await page.addStyleTag({ content: '.nav, .progress { display: none !important; }' });
await page.evaluate(() => document.fonts.ready);
await page.waitForTimeout(500);
const skip = String((Date.now() - opened) / 1000);

// Ease through each stop and hold so the viewer can read it.
const stops = [0, 3.2, 5.6, 7.0, 8.7, 11.5];
for (const [i, s] of stops.entries()) {
  // The last move is slower, so the count of requests can be followed.
  const dur = i === stops.length - 1 ? 3500 : 1800;
  await page.evaluate(([from, to, dur]) => new Promise((done) => {
    const max = document.getElementById('scroller').offsetHeight - innerHeight;
    const y = (v) => (v / window.__total) * max;
    const t0 = performance.now();
    const tick = (now) => {
      const k = Math.min(1, (now - t0) / dur);
      const e = k < 0.5 ? 2 * k * k : 1 - Math.pow(-2 * k + 2, 2) / 2;
      scrollTo(0, y(from + (to - from) * e));
      k < 1 ? requestAnimationFrame(tick) : done();
    };
    requestAnimationFrame(tick);
  }), [i === 0 ? 0 : stops[i - 1], s, dur]);
  await page.waitForTimeout(s === 0 ? 1200 : 2200);
}
await ctx.close();
await browser.close();
await server.close();

const webm = readdirSync(tmp).find((f) => f.endsWith('.webm'));
renameSync(`${tmp}/${webm}`, `${tmp}/in.webm`);
// The scroll is recorded at reading pace and played back this much faster.
const fast = 'setpts=PTS/4';
const ff = (...a) => execFileSync('ffmpeg', ['-y', '-loglevel', 'error', ...a]);
ff('-ss', skip, '-i', `${tmp}/in.webm`, '-vf', `${fast},fps=30,format=yuv420p`, '-c:v', 'libx264', '-crf', '24', '-movflags', '+faststart', `${outDir}timeline.mp4`);
ff('-ss', skip, '-i', `${tmp}/in.webm`, '-vf', `${fast},fps=20,scale=880:-1:flags=lanczos,palettegen=max_colors=96`, `${tmp}/p.png`);
ff('-ss', skip, '-i', `${tmp}/in.webm`, '-i', `${tmp}/p.png`, '-lavfi', `${fast},fps=20,scale=880:-1:flags=lanczos[x];[x][1:v]paletteuse=dither=bayer:bayer_scale=4`, `${outDir}timeline.gif`);
console.log('wrote', outDir);
