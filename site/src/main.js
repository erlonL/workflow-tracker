import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import Lenis from 'lenis';
import './styles.css';

gsap.registerPlugin(ScrollTrigger);

const $ = (sel, root = document) => root.querySelector(sel);
const el = (tag, cls, html) => {
  const n = document.createElement(tag);
  if (cls) n.className = cls;
  if (html != null) n.innerHTML = html;
  return n;
};
const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/* ---------- build DOM ---------- */

// Copy lives in index.html so it can be edited visually (Feega); one .copy-block per step.
const copyBlocks = [...document.querySelectorAll('#copy .copy-block')];

// Panel markup lives in index.html too; this only grabs the pieces to animate.
const chipsLayer = $('.layer.chips');
const lanesLayer = $('.layer.lanes');
const digestLayer = $('.layer.digest');
const obsLayer = $('.layer.obs');
const weekLayer = $('.layer.week');
const playhead = $('.playhead');
const report = $('.report');
const rowEls = [...document.querySelectorAll('.digest tbody tr')];
const AXIS_MINUTES = 8;

/* ---------- reduced motion: static, no scroll choreography ---------- */

if (reduced) {
  document.documentElement.classList.add('static');
  $('#clock').hidden = true;
} else {
  initMotion();
}

function initMotion() {
  const lenis = new Lenis({ lerp: 0.12 });
  lenis.on('scroll', ScrollTrigger.update);
  gsap.ticker.add((t) => lenis.raf(t * 1000));
  gsap.ticker.lagSmoothing(0);

  const scroller = $('#scroller');
  const clock = $('#clock');
  const layers = { chips: chipsLayer, lanes: lanesLayer, digest: digestLayer, obs: obsLayer, week: weekLayer };

  // Initial states
  gsap.set(copyBlocks, { autoAlpha: 0, y: 24 });
  gsap.set(copyBlocks[0], { autoAlpha: 1, y: 0 });
  gsap.set([layers.lanes, layers.digest, layers.obs, layers.week], { autoAlpha: 0 });
  gsap.set($$('.block'), { scaleX: 0, transformOrigin: 'left center' });
  gsap.set(rowEls, { autoAlpha: 0, x: -24 });
  gsap.set($$('.badge'), { scale: 0 });
  gsap.set(obsLayer.firstElementChild, { y: 48 });
  gsap.set(playhead, { left: '0%' });
  gsap.set($$('.mini-bar'), { autoAlpha: 0, y: 16 });
  gsap.set($$('.mini-flag'), { scale: 0 });
  gsap.set(report, { autoAlpha: 0, y: 32 });

  const tl = gsap.timeline({
    defaults: { ease: 'power2.inOut' },
    scrollTrigger: { trigger: scroller, start: 'top top', end: 'bottom bottom', scrub: 0.6 },
    onUpdate: () => syncChrome(tl.time()),
  });

  // Copy: swap at every step boundary
  const swap = (from, to, at) => {
    tl.to(copyBlocks[from], { autoAlpha: 0, y: -24, duration: 0.25 }, at - 0.05)
      .fromTo(copyBlocks[to], { autoAlpha: 0, y: 24 }, { autoAlpha: 1, y: 0, duration: 0.3 }, at + 0.15);
  };
  for (let i = 0; i < copyBlocks.length - 1; i++) swap(i, i + 1, i + 1);

  // Step 0 -> 1: chips dissolve, lanes build on the axis
  tl.to($$('.chip'), { autoAlpha: 0, scale: 0.6, stagger: 0.02, duration: 0.35 }, 0.9)
    .to(layers.lanes, { autoAlpha: 1, duration: 0.3 }, 1.0)
    .to($$('.block'), { scaleX: 1, stagger: 0.04, duration: 0.5, ease: 'power3.out' }, 1.15)
    .to(playhead, { left: '100%', duration: 0.9, ease: 'none' }, 1.15);

  // Step 1 -> 2: lanes fold into the digest table
  tl.to(layers.lanes, { autoAlpha: 0, y: -24, duration: 0.35 }, 2.0)
    .to(layers.digest, { autoAlpha: 1, duration: 0.2 }, 2.1)
    .to(rowEls, { autoAlpha: 1, x: 0, stagger: 0.06, duration: 0.3, ease: 'power2.out' }, 2.15);

  // Step 2 -> 3: friction rows glow, badges pop
  const sigRows = rowEls.filter((r) => r.classList.contains('sig'));
  tl.to(sigRows, { backgroundColor: 'rgba(255, 176, 64, 0.16)', stagger: 0.1, duration: 0.3 }, 3.0)
    .to($$('.badge'), { scale: 1, stagger: 0.1, duration: 0.35, ease: 'back.out(2.2)' }, 3.05);

  // Step 3 -> 4: only the cited rows stay lit, the card rises
  const evIds = new Set($('.cite').map((c) => c.dataset.id));
  const notEv = rowEls.filter((r) => !evIds.has(r.dataset.id));
  const ev = rowEls.filter((r) => evIds.has(r.dataset.id));
  tl.to(notEv, { opacity: 0.22, duration: 0.3 }, 4.0)
    .to(ev, { backgroundColor: 'rgba(76, 141, 255, 0.2)', duration: 0.3 }, 4.0)
    .to(digestLayer, { scale: 0.92, transformOrigin: 'top center', duration: 0.4 }, 4.0)
    .to(layers.obs, { autoAlpha: 1, duration: 0.2 }, 4.1)
    .to(obsLayer.firstElementChild, { y: 0, duration: 0.4, ease: 'power3.out' }, 4.1)
    .from($$('.cite'), { scale: 0.6, autoAlpha: 0, stagger: 0.08, duration: 0.25 }, 4.4);

  // Step 4 -> 5: the week stacks up and resolves into one suggestion
  tl.to([layers.digest, layers.obs], { autoAlpha: 0, y: -30, duration: 0.35 }, 5.0)
    .to(layers.week, { autoAlpha: 1, duration: 0.2 }, 5.1)
    .to($$('.mini-bar'), { autoAlpha: 1, y: 0, stagger: 0.07, duration: 0.3, ease: 'power2.out' }, 5.15)
    .to($$('.mini-flag'), { scale: 1, stagger: 0.07, duration: 0.3, ease: 'back.out(2.5)' }, 5.45)
    .to(report, { autoAlpha: 1, y: 0, duration: 0.4, ease: 'power3.out' }, 5.8);

  // Hold the last frame a beat before the CTA scrolls in
  tl.to({}, { duration: 0.4 }, 6.1);

  function syncChrome(t) {
    // Clock rides the playhead: 09:00:00 -> 09:08:00 while the lanes draw
    const p = Math.min(1, Math.max(0, (t - 1.15) / 0.9));
    const secs = Math.round(p * AXIS_MINUTES * 60);
    clock.textContent = `09:0${Math.floor(secs / 60)}:${String(secs % 60).padStart(2, '0')}`;
    clock.style.opacity = t < 1.0 || t > 2.2 ? 0 : 1;
  }

  // Test and recording hook: jump to a step by index
  window.__goto = (stepFloat) => {
    const max = scroller.offsetHeight - window.innerHeight;
    window.scrollTo(0, (stepFloat / 6.5) * max);
  };
}

function $$(sel) { return [...document.querySelectorAll(sel)]; }
