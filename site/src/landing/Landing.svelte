<script>
  import { onMount } from 'svelte';
  import gsap from 'gsap';
  import { ScrollTrigger } from 'gsap/ScrollTrigger';
  import Lenis from 'lenis';
  import { buildTimeline, DURATION } from './timeline.js';
  import Field from './Field.svelte';
  import Captions from './Captions.svelte';

  gsap.registerPlugin(ScrollTrigger);

  // The scenes are laid out on a 1600x900 board, scaled to fit the window.
  let width = $state(0);
  let height = $state(0);
  const scale = $derived(Math.min(width / 1600, height / 900));

  let root;
  let bar;

  onMount(() => {
    const stage = root.parentElement;
    const scroller = document.getElementById('scroller');
    const { tl, idle } = buildTimeline(stage);
    window.__total = DURATION;

    const still = (at) => {
      document.documentElement.classList.add('static');
      idle.forEach((t) => t.kill());
      tl.time(at);
    };

    // Dev server only: ?t=6.6 holds the page at that moment.
    const at = import.meta.env.DEV ? new URLSearchParams(location.search).get('t') : null;
    if (at !== null) return still(Number(at) || 0);
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return still(DURATION - 0.5);

    scroller.style.height = `${100 + DURATION * 52}svh`;
    const lenis = new Lenis({ duration: 1.15, wheelMultiplier: 0.9 });
    lenis.on('scroll', ScrollTrigger.update);
    gsap.ticker.add((t) => lenis.raf(t * 1000));
    gsap.ticker.lagSmoothing(0);

    ScrollTrigger.create({
      trigger: scroller, start: 'top top', end: 'bottom bottom', scrub: true, animation: tl,
      onUpdate: (self) => {
        bar.style.transform = `scaleX(${self.progress})`;
      },
    });

    window.__goto = (step) => {
      const max = scroller.offsetHeight - window.innerHeight;
      window.scrollTo(0, (step / DURATION) * max);
    };
  });
</script>

<div class="fit" bind:this={root} bind:clientWidth={width} bind:clientHeight={height} aria-hidden="true">
  <div class="art" style:transform="translate(-50%, -50%) scale({scale})">
    <Field />
  </div>
</div>
<Captions />
<div class="progress"><i bind:this={bar}></i></div>

<style>
  .fit { position: absolute; inset: 0; }
  .art {
    --green-edge: #1FB16F;
    position: absolute; left: 50%; top: 50%; width: 1600px; height: 900px;
    text-rendering: geometricPrecision; white-space: nowrap;
  }
  .progress { position: absolute; left: 0; right: 0; top: 68px; height: 2px; }
  .progress i { display: block; height: 100%; background: var(--blue); transform: scaleX(0); transform-origin: left; }
</style>
