<!-- The dot, always on screen: white, green while a new analysis is waiting. ripple, pulse and core are moved by timeline.js. -->
<div class="dot">
  <i class="ripple" data-anim="ripple"></i>
  <i class="pulse" data-anim="pulse"></i>
  <i class="core" data-anim="core"></i>
</div>

<style>
  .dot { position: absolute; left: 1440px; top: 116px; }
  .dot i { position: absolute; border-radius: 50%; }
  /* centred on the dot without a transform, which GSAP owns */
  .ripple { translate: -50% -50%; width: 14px; height: 14px; border: 2px solid var(--green-edge); }
  .pulse, .core { left: -6px; top: -6px; width: 12px; height: 12px; background: var(--white); }
  .pulse { opacity: .35; }
</style>
