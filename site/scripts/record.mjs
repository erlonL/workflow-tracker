// Records a scripted scroll through the site and encodes assets/readme/timeline.{mp4,gif}.
// Usage: CHROME_PATH=/path/to/chrome node scripts/record.mjs [--vertical]   (CHROME_PATH optional)
// Records the English page, which the README shows.
// --vertical writes only assets/readme/timeline-9x16.mp4: a 1080x1920 video, about 12 s, with the
// whole board fitted into a white-framed box (top 14%, bottom 20%, sides 6%). The README files are left alone.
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

const vertical = process.argv.includes('--vertical');
// The vertical frame is 1080x1920; the page is recorded at the size of its box inside the margins.
const FRAME = { w: 1080, h: 1920 };
const MARGIN = { top: 0.14, bottom: 0.2, side: 0.06 };
const left = Math.round(FRAME.w * MARGIN.side);
const top = Math.round(FRAME.h * MARGIN.top);
// Playwright rounds the video size to even numbers and pads the page with gray when that changes it,
// so the box is recorded at an even size (one white row short at most).
const even = (n) => n - (n % 2);
const box = { width: even(FRAME.w - 2 * left), height: even(FRAME.h - top - Math.round(FRAME.h * MARGIN.bottom)) };
const size = vertical ? box : { width: 1280, height: 720 };

const server = await createServer({ root, server: { port: 5198 }, logLevel: 'error' });
await server.listen();
const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH });
const ctx = await browser.newContext({
  viewport: size,
  recordVideo: { dir: tmp, size },
});
const opened = Date.now();
const page = await ctx.newPage();
await page.goto('http://localhost:5198/en/');
// The video starts with the page still unstyled; that stretch is cut off below.
await page.waitForFunction(() => window.__total);
// Vertical: the 1600x900 board is fitted to the width of the box, so nothing is cropped, and sits in
// the part above the captions (its dot at about 35% of the box). The captions are enlarged for a phone.
const BOARD_DOT_Y = 320;
const vscale = size.width / 1600;
const dotAt = Math.round(size.height * 0.35);
const vertCss = vertical ? `
  .art { top: ${dotAt - BOARD_DOT_Y * vscale + 450 * vscale}px !important; transform: translate(-50%, -50%) scale(${vscale}) !important; }
  .captions { left: 24px !important; right: 24px !important; bottom: 56px !important; max-width: none !important; }
  .cap .fig { font-size: 168px !important; }
  .cap h2 { margin-top: 18px !important; font-size: 48px !important; line-height: 1.15 !important; }` : '';
// The README shows the animation alone, without the site header and the scroll bar under it.
await page.addStyleTag({ content: `.nav, .progress { display: none !important; } ${vertCss}` });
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
const fast = vertical ? 'setpts=PTS/2' : 'setpts=PTS/4';
const ff = (...a) => execFileSync('ffmpeg', ['-y', '-loglevel', 'error', ...a]);
if (vertical) {
  const pad = `pad=${FRAME.w}:${FRAME.h}:${left}:${top}:white`;
  ff('-ss', skip, '-i', `${tmp}/in.webm`, '-vf', `${fast},fps=30,${pad},format=yuv420p`, '-c:v', 'libx264', '-crf', '20', '-movflags', '+faststart', `${outDir}timeline-9x16.mp4`);
  console.log('wrote', `${outDir}timeline-9x16.mp4`);
  process.exit(0);
}
ff('-ss', skip, '-i', `${tmp}/in.webm`, '-vf', `${fast},fps=30,format=yuv420p`, '-c:v', 'libx264', '-crf', '24', '-movflags', '+faststart', `${outDir}timeline.mp4`);
ff('-ss', skip, '-i', `${tmp}/in.webm`, '-vf', `${fast},fps=20,scale=880:-1:flags=lanczos,palettegen=max_colors=96`, `${tmp}/p.png`);
ff('-ss', skip, '-i', `${tmp}/in.webm`, '-i', `${tmp}/p.png`, '-lavfi', `${fast},fps=20,scale=880:-1:flags=lanczos[x];[x][1:v]paletteuse=dither=bayer:bayer_scale=4`, `${outDir}timeline.gif`);
console.log('wrote', outDir);
