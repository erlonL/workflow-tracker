// The shapes of the abstract landing, on the 1600x900 board.
// A stroke is one coding session of the week; the `repeat` ones are the 11
// times the same request came back. timeline.js moves them; Field.svelte draws them.

// Where the week collapses into the dot and the orbs come out.
export const CENTER = { x: 800, y: 320 };

// The skill the repeats snap into: one row per repeat, stacked.
export const SKILL = { width: 360, row: 10, gap: 4 };
SKILL.x = CENTER.x - SKILL.width / 2;
SKILL.y = CENTER.y - (11 * (SKILL.row + SKILL.gap) - SKILL.gap) / 2;
// The rows close into one thick stroke, the pill, centred on the dot.
export const PILL = { h: 40 };
PILL.y = CENTER.y - PILL.h / 2;
// How many of the 11 still use the skill the week after (9 of 11).
export const FUSED = 9;

// Six suggestions; the one at FIT is the one that fits.
export const ORB = { size: 64, step: 170 };
export const FIT = 2;
export const ORBS = Array.from({ length: 6 }, (_, i) => ({
  x: CENTER.x + (i - 2.5) * ORB.step,
  y: CENTER.y,
}));

// Seeded, so the field looks the same on every load.
function rng(seed) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const LANES = [3, 2, 3, 2, 3, 2, 3, 2, 3]; // 23 sessions
export const STROKES = (() => {
  const r = rng(23);
  const out = [];
  LANES.forEach((count, lane) => {
    let x = 160 + r() * 140;
    for (let i = 0; i < count; i++) {
      const w = 80 + r() * 160;
      out.push({ x, y: 100 + lane * 55, w, drift: 5 + r() * 5, delay: -r() * 6 });
      x += w + 70 + r() * 110;
    }
  });
  // Every other session is the same request: 11 of 23.
  let k = 0;
  out.forEach((s, i) => { s.repeat = i % 2 === 0 && k < 11 ? k++ : -1; });
  // Sessions the pill would cover stay out of the week after.
  out.forEach((s) => {
    s.under = s.y + 10 > PILL.y && s.y < PILL.y + PILL.h && s.x < SKILL.x + SKILL.width && s.x + s.w > SKILL.x;
  });
  return out;
})();
