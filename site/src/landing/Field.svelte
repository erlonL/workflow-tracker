<script>
  import { STROKES, ORBS, ORB, CENTER, SKILL, PILL } from './field.js';
  // Everything here is placed at its home; timeline.js moves the outer
  // elements, and CSS gives the inner ones their idle drift and pulse.
</script>

<div class="cool" data-anim="cool"></div>
<div class="warm" data-anim="warm"></div>

{#each STROKES as s}
  <div class="stroke" data-anim={s.repeat >= 0 ? 'repeat' : 'session'} data-k={s.repeat} data-under={s.under || null}
    style:left="{s.x}px" style:top="{s.y}px" style:width="{s.w}px">
    <i style:animation-duration="{s.drift}s" style:animation-delay="{s.delay}s"></i>
  </div>
{/each}

<div class="capsule" data-anim="ring"
  style:left="{SKILL.x}px" style:top="{PILL.y}px" style:width="{SKILL.width}px" style:height="{PILL.h}px"></div>
<div class="capsule" data-anim="skill"
  style:left="{SKILL.x}px" style:top="{PILL.y}px" style:width="{SKILL.width}px" style:height="{PILL.h}px"></div>

{#each ORBS as o, i}
  <div class="orb" data-anim="orb" style:left="{o.x - ORB.size / 2}px" style:top="{o.y - ORB.size / 2}px"
    style:width="{ORB.size}px" style:height="{ORB.size}px"></div>
{/each}

<div class="dot" style:left="{CENTER.x}px" style:top="{CENTER.y}px">
  <i class="ripple" data-anim="ripple"></i>
  <i class="core" data-anim="core"></i>
</div>

<style>
  .cool, .warm { position: absolute; inset: -200px; pointer-events: none; }
  .cool { background: radial-gradient(ellipse 50% 45% at 50% 36%, rgba(1, 161, 225, .10), transparent 70%); }
  .warm { background: radial-gradient(ellipse 50% 45% at 50% 36%, rgba(31, 177, 111, .14), transparent 70%); }

  .stroke { position: absolute; height: 10px; }
  .stroke i { display: block; height: 100%; border-radius: 5px; background: #C9CED4; animation: drift ease-in-out infinite alternate; }
  .stroke[data-anim='repeat'] i { background: var(--blue); animation-name: drift, pulse; }

  .capsule { position: absolute; border-radius: 999px; }
  .capsule[data-anim='skill'] { background: var(--green-edge); }
  .capsule[data-anim='ring'] { border: 2px solid var(--green-edge); }

  .orb { position: absolute; border-radius: 50%; background: radial-gradient(circle at 34% 30%, #fff 0 8%, #E6E9EC 40%, #B9BFC5 100%); }

  .dot { position: absolute; }
  .dot i { position: absolute; border-radius: 50%; translate: -50% -50%; }
  .core { width: 14px; height: 14px; background: var(--ink); }
  .ripple { width: 44px; height: 44px; border: 2px solid var(--green-edge); }

  @keyframes drift { from { transform: translateX(-14px); } to { transform: translateX(14px); } }
  @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: .45; } }
  :global(.static) .stroke i { animation: none; }
  @media (prefers-reduced-motion: reduce) { .stroke i { animation: none; } }
</style>
