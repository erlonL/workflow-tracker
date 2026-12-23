<script>
  import { t } from '../i18n/index.js';
  // One figure and one line per scene. When each one shows is CAPTION_AT in timeline.js.
</script>

<div class="captions">
  <div class="cap" data-hero data-anim="caption">
    <p class="fig">{t('landing.scenes.1.fig')}</p>
    <h2>{t('landing.scenes.1.h')}</h2>
  </div>
  <div class="cap" data-anim="caption">
    <p class="fig">{t('landing.scenes.2.fig')}</p>
    <h2>{t('landing.scenes.2.h')}</h2>
  </div>
  <div class="cap" data-anim="caption">
    <p class="fig">{t('landing.scenes.3.fig')}</p>
    <h2>{t('landing.scenes.3.h')}</h2>
  </div>
  <div class="cap" data-anim="caption">
    <p class="fig">{t('landing.scenes.4.fig')}</p>
    <h2>{t('landing.scenes.4.h')}</h2>
  </div>
  <div class="cap" data-anim="caption">
    <p class="fig">{t('landing.scenes.5.fig')}</p>
    <h2>{t('landing.scenes.5.h')}</h2>
  </div>
</div>

<style>
  .captions { position: absolute; left: 56px; bottom: 44px; display: grid; max-width: min(720px, 80vw); pointer-events: none; }
  .cap { grid-area: 1 / 1; align-self: end; will-change: transform, opacity; }
  .fig { font-size: clamp(64px, 9vw, 128px); line-height: .9; letter-spacing: -.05em; font-weight: 700; }
  .cap h2 { margin-top: 12px; font-size: clamp(22px, 2.2vw, 30px); line-height: 1.15; letter-spacing: -.025em; font-weight: 500; color: var(--text-body); text-wrap: balance; }
  @media (max-width: 960px) {
    .captions { left: 20px; right: 20px; bottom: 28px; }
  }
</style>
