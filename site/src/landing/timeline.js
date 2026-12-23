// Every time of the landing animation lives here. `at` and `dur` are in scroll
// seconds; the page is DURATION seconds long. To find a moment, open the dev
// server at /en/?t=6.6.
import gsap from 'gsap';
import { STROKES, ORBS, CENTER, SKILL, PILL, FUSED, FIT } from './field.js';

export const DURATION = 12;

// 1 the week · 2 Sunday · 3 six suggestions · 4 the skill · 5 the week after
export const CAPTION_AT = [0, 1.6, 3.6, 6.4, 9.0];

export const STEPS = {
  // The week falls into the dot
  collapse: { at: 1.2, dur: 1.0, stagger: 0.02, ease: 'power3.in' },
  dotIn: { at: 1.2, dur: 0.4 },
  dotBloom: { at: 2.2, dur: 0.5, ease: 'back.out(2)' },
  ripple: { at: 2.6, dur: 0.9, ease: 'power1.out' },
  coolOut: { at: 1.6, dur: 1.0 },
  // Six suggestions come out of it; one fits
  dotOut: { at: 3.4, dur: 0.4 },
  orbsOut: { at: 3.4, dur: 0.8, stagger: 0.06, ease: 'back.out(1.4)' },
  othersFade: { at: 4.8, dur: 0.6 },
  fitSwell: { at: 4.8, dur: 0.6, ease: 'back.out(1.6)' },
  // The repeats come back pulsing out of step, are pulled into the orb, and
  // close into one thick stroke
  othersOut: { at: 6.2, dur: 0.4 },
  repeatsBack: { at: 6.2, dur: 0.7, stagger: 0.03, ease: 'power2.out' },
  pull: { at: 7.0, dur: 0.8, stagger: 0.03, ease: 'power3.inOut' },
  fitIn: { at: 6.7, dur: 0.3, ease: 'power2.in' },
  close: { at: 8.0, dur: 0.35, ease: 'power4.in' },
  skillIn: { at: 8.35, dur: 0.6, ease: 'elastic.out(1, 0.45)' },
  ring: { at: 8.35, dur: 0.8, ease: 'power2.out' },
  // The week after: the pill sits in a calmer, warmer field; 9 of the 11
  // requests flow into it one by one, 2 still drift loose
  sessionsBack: { at: 9.0, dur: 0.9, stagger: 0.015, ease: 'power2.out' },
  warmIn: { at: 9.0, dur: 1.0 },
  usesIn: { at: 9.1, dur: 0.5, stagger: 0.03, ease: 'power2.out' },
  absorb: { at: 9.7, dur: 0.4, stagger: 0.13, ease: 'power2.in' },
  looseOut: { at: 9.3, dur: 0.8, ease: 'power2.out' },
  still: { at: 11.3 },
};

const ROW = SKILL.row + SKILL.gap;

// buildTimeline finds the elements by their data-anim name inside root, sets
// how they start, and returns the paused timeline.
export function buildTimeline(root) {
  const all = (name) => [...root.querySelectorAll(`[data-anim="${name}"]`)];
  const one = (name) => root.querySelector(`[data-anim="${name}"]`);

  const captions = all('caption');
  const sessions = all('session');
  const repeats = all('repeat').sort((a, b) => a.dataset.k - b.dataset.k);
  const strokes = [...root.querySelectorAll('.stroke')];
  const orbs = all('orb');
  const others = orbs.filter((_, i) => i !== FIT);
  const fit = orbs[FIT];
  const skill = one('skill');
  const core = one('core');
  const ripple = one('ripple');
  const ring = one('ring');
  // The week-after figure counts up as the uses arrive ("9 de 11").
  const fig = captions[4].querySelector('.fig');
  const figText = fig.textContent;
  // The number in the sentence under it counts with the figure, so the two always agree.
  const line = captions[4].querySelector('h2');
  const lineText = line.textContent;

  // Each stroke's home, read back from the data it was drawn from.
  const home = new Map(strokes.map((el, i) => [el, STROKES[i]]));
  const toCenter = (el) => ({ x: CENTER.x - (home.get(el).x + home.get(el).w / 2), y: CENTER.y - home.get(el).y });
  const toRow = (el, k) => ({ x: SKILL.x - home.get(el).x, y: SKILL.y + k * ROW - home.get(el).y });

  gsap.set(captions, { autoAlpha: 0, y: 20 });
  gsap.set(captions[0], { autoAlpha: 1, y: 0 });
  gsap.set(orbs, { autoAlpha: 0, scale: 0.2, x: (i) => CENTER.x - (parseFloat(orbs[i].style.left) + 32) });
  gsap.set([skill, ring, one('warm'), ripple, core], { autoAlpha: 0 });
  gsap.set(core, { scale: 0.6 });

  const tl = gsap.timeline({ defaults: { ease: 'power2.inOut' }, paused: true });
  const step = (name, targets, vars) => {
    const { at, dur, ...rest } = STEPS[name];
    tl.to(targets, { ...vars, ...rest, duration: dur }, at);
  };

  CAPTION_AT.forEach((at, i) => {
    if (!i) return;
    tl.to(captions[i - 1], { autoAlpha: 0, y: -20, duration: 0.3 }, at - 0.25)
      .fromTo(captions[i], { autoAlpha: 0, y: 20 }, { autoAlpha: 1, y: 0, duration: 0.35 }, at + 0.05);
  });

  // 1 → 2: everything falls into the dot, which blooms green
  step('collapse', gsap.utils.shuffle([...strokes]), { x: (_, el) => toCenter(el).x, y: (_, el) => toCenter(el).y, scaleX: 0.05, autoAlpha: 0 });
  step('coolOut', one('cool'), { autoAlpha: 0 });
  step('dotIn', core, { autoAlpha: 1 });
  step('dotBloom', core, { scale: 3.2, backgroundColor: '#1FB16F' });
  tl.fromTo(ripple, { autoAlpha: 0.9, scale: 1 }, { autoAlpha: 0, scale: 4, duration: STEPS.ripple.dur, ease: STEPS.ripple.ease, immediateRender: false }, STEPS.ripple.at);

  // 2 → 3: six suggestions; the one that fits takes the repeats' blue
  step('dotOut', core, { autoAlpha: 0, scale: 1 });
  step('orbsOut', orbs, { autoAlpha: 1, scale: 1, x: 0 });
  step('othersFade', others, { autoAlpha: 0.55, scale: 0.45 });
  step('fitSwell', fit, { scale: 1.7, x: CENTER.x - ORBS[FIT].x, background: 'radial-gradient(circle at 34% 30%, #fff 0 8%, #9FDDF5 40%, #01A1E1 100%)' });

  // 3 → 4: the repeats come back pulsing out of step, are pulled into the
  // orb as 11 rows, then the gaps close into one green stroke
  const bars = repeats.map((el) => el.firstChild);
  step('othersOut', others, { autoAlpha: 0 });
  step('repeatsBack', repeats, { x: 0, y: 0, scaleX: 1, autoAlpha: 1 });
  tl.set(bars, { animationName: 'none' }, STEPS.pull.at);
  step('pull', repeats, { x: (k, el) => toRow(el, k).x, y: (k, el) => toRow(el, k).y, width: SKILL.width });
  step('fitIn', fit, { scale: 0.3, autoAlpha: 0 });
  step('close', repeats, { y: (k, el) => PILL.y + k * ((PILL.h - SKILL.row) / 10) - home.get(el).y });
  tl.to(bars, { backgroundColor: '#1FB16F', duration: STEPS.close.dur, ease: 'none' }, STEPS.close.at);
  tl.set(repeats, { autoAlpha: 0 }, STEPS.skillIn.at);
  tl.set(skill, { autoAlpha: 1 }, STEPS.skillIn.at);
  tl.fromTo(skill, { scaleX: 1.06, scaleY: 1.5 }, { scaleX: 1, scaleY: 1, duration: STEPS.skillIn.dur, ease: STEPS.skillIn.ease, immediateRender: false }, STEPS.skillIn.at);
  tl.fromTo(ring, { autoAlpha: 0.9, scale: 1 }, { autoAlpha: 0, scale: 1.35, duration: STEPS.ring.dur, ease: STEPS.ring.ease, immediateRender: false }, STEPS.ring.at);

  // 4 → 5: the week after. The pill stays as one more stroke of the field;
  // 9 of the 11 come in green and flow into it, and the figure counts them
  step('sessionsBack', sessions.filter((el) => !el.dataset.under), { x: 0, y: 0, scaleX: 1, autoAlpha: 0.5 });
  step('warmIn', one('warm'), { autoAlpha: 1 });
  const uses = repeats.slice(0, FUSED);
  const loose = repeats.slice(FUSED);
  tl.set(uses, { x: 0, y: 0, width: (_, el) => home.get(el).w, scaleX: 0.4 }, STEPS.usesIn.at);
  step('usesIn', uses, { autoAlpha: 1, scaleX: 1 });
  step('absorb', uses, { x: (_, el) => CENTER.x - home.get(el).x - home.get(el).w / 2, y: (_, el) => CENTER.y - SKILL.row / 2 - home.get(el).y, scaleX: 0.08, autoAlpha: 0 });
  const arrive = STEPS.absorb.at + STEPS.absorb.dur;
  const count = { n: 0 };
  const show = () => {
    const n = Math.floor(count.n);
    fig.textContent = figText.replace(/^\d+/, n);
    line.textContent = lineText.replace(/\d+/, n);
  };
  show();
  tl.fromTo(count, { n: 0 }, { n: FUSED, duration: FUSED * STEPS.absorb.stagger, ease: 'none', onUpdate: show, immediateRender: false }, arrive - STEPS.absorb.stagger);
  tl.set(loose, { autoAlpha: 1 }, STEPS.looseOut.at);
  tl.set(loose.map((el) => el.firstChild), { backgroundColor: '#01A1E1', animationName: 'drift, pulse' }, STEPS.looseOut.at);
  step('looseOut', loose, { x: 0, y: 0, width: (_, el) => home.get(el).w });
  // Then the field stops moving; only the two loose ones still pulse
  tl.set(sessions.map((el) => el.firstChild), { animationPlayState: 'paused' }, STEPS.still.at);

  // Holds the last frame until DURATION.
  tl.to({}, { duration: 0.01 }, DURATION - 0.01);

  return { tl, idle: [] };
}
