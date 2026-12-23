<script>
  import { t } from '../i18n/index.js';
  // Small, secondary text. When each one shows is CAPTION_AT in timeline.js.
</script>

<div class="captions">
  <div class="cap" data-hero data-anim="caption">
    <h2>{t('landing.caps.1.h')}</h2>
    <p>{t('landing.caps.1.p')}</p>
  </div>
  <div class="cap" data-anim="caption">
    <h2>{t('landing.caps.2.h')}</h2>
    <p>{t('landing.caps.2.p')}</p>
  </div>
  <div class="cap" data-anim="caption">
    <h2>{t('landing.caps.3.h')}</h2>
    <p>{t('landing.caps.3.p')}</p>
  </div>
  <div class="cap" data-anim="caption">
    <h2>{t('landing.caps.4.h')}</h2>
    <p>{t('landing.caps.4.p')}</p>
  </div>
  <div class="cap" data-anim="caption">
    <h2>{t('landing.caps.5.h')}</h2>
    <p>{t('landing.caps.5.p')}</p>
  </div>
  <div class="cap" data-anim="caption">
    <h2>{t('landing.caps.6.h')}</h2>
    <p>{t('landing.caps.6.p')}</p>
  </div>
</div>

<style>
  .captions { position: absolute; left: 56px; bottom: 44px; display: grid; max-width: min(720px, 80vw); pointer-events: none; }
  .cap { grid-area: 1 / 1; align-self: end; will-change: transform, opacity; }
  .cap h2 { font-size: 28px; line-height: 1.1; letter-spacing: -.025em; font-weight: 700; }
  .cap p { margin-top: 8px; font-size: 15px; line-height: 1.5; color: #4a4a4d; }
  .cap[data-hero] h2 { font-size: clamp(34px, 3.6vw, 52px); line-height: 1; letter-spacing: -.035em; }
  .cap[data-hero] p { font-size: 17px; margin-top: 14px; }
  @media (max-width: 960px) {
    .captions { left: 20px; right: 20px; bottom: 28px; }
    .cap h2 { font-size: 22px; }
  }
</style>
