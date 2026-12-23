<script>
  import { t } from '../i18n/index.js';
  import Chip from './Chip.svelte';
</script>

<!-- The digest: six suggestions, each with the figure behind it. The first one
     is the one that fits this person's week. -->
<div class="digest" data-anim="digest">
  <div class="head">
    <i class="mark"></i>
    <span class="heading">{t('landing.digest.title')}</span>
    <span class="count">{t('landing.digest.count')}</span>
  </div>
  <div class="suggestion" data-anim="suggestion">
    <div class="highlight" data-anim="highlight"></div>
    <Chip kind="skill" />
    <span class="name">{t('landing.digest.rows.1.title')}</span>
    <span class="figure">{t('landing.digest.rows.1.figure')}</span>
    <span class="fits" data-anim="fit-pill">{t('landing.digest.fit')}</span>
  </div>
  <div class="suggestion" data-anim="suggestion">
    <Chip kind="workflow" />
    <span class="name">{t('landing.digest.rows.2.title')}</span>
    <span class="figure">{t('landing.digest.rows.2.figure')}</span>
  </div>
  <div class="suggestion" data-anim="suggestion">
    <Chip kind="optimization" />
    <span class="name">{t('landing.digest.rows.3.title')}</span>
    <span class="figure">{t('landing.digest.rows.3.figure')}</span>
  </div>
  <div class="suggestion" data-anim="suggestion">
    <Chip kind="angle" />
    <span class="name">{t('landing.digest.rows.4.title')}</span>
    <span class="figure">{t('landing.digest.rows.4.figure')}</span>
  </div>
  <div class="suggestion" data-anim="suggestion">
    <Chip kind="skill" />
    <span class="name">{t('landing.digest.rows.5.title')}</span>
    <span class="figure">{t('landing.digest.rows.5.figure')}</span>
  </div>
  <div class="suggestion" data-anim="suggestion">
    <Chip kind="optimization" />
    <span class="name">{t('landing.digest.rows.6.title')}</span>
    <span class="figure">{t('landing.digest.rows.6.figure')}</span>
  </div>
  <div class="origin">{t('landing.digest.source')}</div>
</div>

<style>
  .digest { position: absolute; left: 350px; top: 150px; width: 900px; height: 500px; border-radius: 14px; background: var(--white); outline: 1px solid var(--stage-line); outline-offset: -.5px; }
  .head { display: flex; align-items: center; gap: 12px; height: 68px; padding: 0 28px 0 26px; }
  .mark { width: 12px; height: 12px; border-radius: 50%; background: var(--green); }
  .heading { font-size: 18px; font-weight: 700; }
  .count { width: 124px; height: 28px; margin-left: auto; border-radius: 14px; background: var(--green-bg); color: var(--green-ink); font-size: 14px; font-weight: 700; line-height: 28px; text-align: center; }
  .suggestion { position: relative; display: flex; align-items: center; gap: 22px; height: 62px; padding: 0 28px; border-top: 1px solid var(--stage-line); }
  /* the chip and the texts sit above the highlight */
  .suggestion > :global(*) { position: relative; }
  .suggestion > .highlight { position: absolute; inset: 3px 10px 4px; border-radius: 10px; background: var(--green-bg); }
  .name { padding-bottom: 2px; font-size: 18px; font-weight: 500; }
  .figure { margin-left: auto; padding-bottom: 2px; font-size: 15px; color: var(--muted); }
  .suggestion > .fits { position: absolute; left: 660px; top: 16px; width: 136px; height: 28px; border-radius: 14px; background: var(--green); color: var(--white); font-size: 14px; font-weight: 700; line-height: 28px; text-align: center; }
  .suggestion:first-of-type .figure { z-index: 1; }
  .origin { margin-top: 29px; padding: 0 28px; font-size: 14px; line-height: 20px; color: var(--muted); }
</style>
