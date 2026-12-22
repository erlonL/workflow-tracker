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
const page = await ctx.newPage();
await page.goto('http://localhost:5198/en/');
await page.waitForTimeout(1200);

// Ease through each stop and hold so the viewer can read it.
const stops = [0, 2.0, 4.0, 6.2, 8.0, 9.6, 10.8, 11.4];
for (const [i, s] of stops.entries()) {
  await page.evaluate(([from, to]) => new Promise((done) => {
    const max = document.getElementById('scroller').offsetHeight - innerHeight;
    const y = (v) => (v / window.__total) * max;
    const t0 = performance.now(), dur = 1800;
    const tick = (now) => {
      const k = Math.min(1, (now - t0) / dur);
      const e = k < 0.5 ? 2 * k * k : 1 - Math.pow(-2 * k + 2, 2) / 2;
      scrollTo(0, y(from + (to - from) * e));
      k < 1 ? requestAnimationFrame(tick) : done();
    };
    requestAnimationFrame(tick);
  }), [i === 0 ? 0 : stops[i - 1], s]);
  await page.waitForTimeout(s === 0 ? 1200 : 2200);
}
await ctx.close();
await browser.close();
await server.close();

const webm = readdirSync(tmp).find((f) => f.endsWith('.webm'));
renameSync(`${tmp}/${webm}`, `${tmp}/in.webm`);
const ff = (...a) => execFileSync('ffmpeg', ['-y', '-loglevel', 'error', ...a]);
ff('-i', `${tmp}/in.webm`, '-vf', 'fps=30,format=yuv420p', '-c:v', 'libx264', '-crf', '24', '-movflags', '+faststart', `${outDir}timeline.mp4`);
ff('-i', `${tmp}/in.webm`, '-vf', 'fps=10,scale=880:-1:flags=lanczos,palettegen=max_colors=96', `${tmp}/p.png`);
ff('-i', `${tmp}/in.webm`, '-i', `${tmp}/p.png`, '-lavfi', 'fps=10,scale=880:-1:flags=lanczos[x];[x][1:v]paletteuse=dither=bayer:bayer_scale=4', `${outDir}timeline.gif`);
console.log('wrote', outDir);
