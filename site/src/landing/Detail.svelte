<script>
  import { t } from '../i18n/index.js';
  import Chip from './Chip.svelte';
</script>

<!-- The one that fits: the evidence, the proposed skill, how you will tell -->
<div class="detail" data-anim="detail">
  <div data-anim="section">
    <div class="head">
      <Chip kind="skill" />
      <span class="fits">{t('landing.detail.fit')}</span>
      <span class="accept" data-anim="accept">
        <span class="face" data-anim="accept-label">{t('landing.detail.accept')}</span>
        <span class="face" data-anim="accept-done">
          <svg width="14" height="10" viewBox="0 0 14 10"><path d="M0 5l5 5 9-10" /></svg>
          <span>{t('landing.detail.accepted')}</span>
        </span>
      </span>
    </div>
    <div class="title">{t('landing.detail.title')}</div>
  </div>

  <div class="problem" data-anim="section">
    <div class="label">{t('landing.detail.showedLabel')}</div>
    <div class="text">{t('landing.detail.showed')}</div>
    <div class="sources">
      <span class="evidence">{t('landing.detail.sources.1')}</span>
      <span class="evidence">{t('landing.detail.sources.2')}</span>
      <span class="evidence">{t('landing.detail.sources.3')}</span>
    </div>
  </div>

  <div class="change" data-anim="section">
    <div class="label">{t('landing.detail.changeLabel')}</div>
    <div class="diff">
      <div class="code context">{t('landing.detail.fixHead')}</div>
      <div class="code added">{t('landing.detail.fixLine1')}</div>
      <div class="code added">{t('landing.detail.fixLine2')}</div>
    </div>
  </div>

  <div class="helped" data-anim="helped">
    <div class="label">{t('landing.detail.helpedLabel')}</div>
    <div class="text">{t('landing.detail.helped')}</div>
  </div>
</div>

<style>
  .detail { position: absolute; left: 419px; top: 149px; width: 762px; height: 472px; border: 2px solid var(--green-edge); border-radius: 15px; background: var(--white); }
  .head { display: flex; align-items: center; gap: 16px; padding: 20px 27px 0; }
  .fits { font-size: 14px; font-weight: 700; color: var(--green-ink); }
  .accept { position: relative; width: 120px; height: 34px; margin-left: auto; border-radius: 17px; background: var(--green); color: var(--white); font-size: 15px; font-weight: 500; }
  .face { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; gap: 8px; }
  .face path { fill: none; stroke: var(--white); stroke-width: 2.2; stroke-linecap: round; stroke-linejoin: round; }
  .face svg { overflow: visible; }
  .title { margin-top: 16px; padding: 0 27px; font-size: 30px; font-weight: 700; letter-spacing: -.6px; line-height: 36px; }
  .problem { margin-top: 19px; padding: 0 27px; }
  .label { font-size: 14px; font-weight: 500; line-height: 18px; color: var(--muted); }
  .text { margin-top: 6px; font-size: 18px; line-height: 24px; }
  .sources { display: flex; gap: 8px; margin-top: 12px; }
  .evidence { height: 28px; padding: 0 12px; border-radius: 14px; background: var(--ink); color: var(--white); font-size: 13px; font-weight: 500; line-height: 28px; }
  .change { margin-top: 28px; padding: 0 27px; }
  .diff { height: 92px; margin-top: 8px; padding-top: 4px; border-radius: 10px; background: var(--stage-soft); }
  .code { height: 26px; padding-left: 14px; font-size: 14px; line-height: 26px; white-space: pre; }
  .context { color: var(--gray); }
  .added { background: #DDF3E7; color: var(--green-ink); }
  .helped { margin: 26px 27px 0; padding-top: 19px; border-top: 1px solid var(--stage-line); }
</style>
