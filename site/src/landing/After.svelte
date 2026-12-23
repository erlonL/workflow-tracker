<script>
  import { t } from '../i18n/index.js';
</script>

<!-- The week after: the same two counts, taken again -->
<div class="after" data-anim="after">
  <div data-anim="after-item">
    <div class="label">{t('landing.after.label')}</div>
    <div class="line">{t('landing.after.line')}</div>
  </div>
  <div class="tiles">
    <div class="tile" data-anim="after-item">
      <div class="name">{t('landing.after.tiles.followed.name')}</div>
      <div class="figure">{t('landing.after.tiles.followed.figure')}</div>
      <div class="about">{t('landing.after.tiles.followed.detail')}</div>
    </div>
    <div class="tile" data-anim="after-item">
      <div class="name" data-problem>{t('landing.after.tiles.problem.name')}</div>
      <div class="figure">{t('landing.after.tiles.problem.figure')}</div>
      <div class="about">{t('landing.after.tiles.problem.detail')}</div>
    </div>
  </div>
  <div class="note" data-anim="after-item">{t('landing.after.note')}</div>
</div>

<style>
  .after { position: absolute; left: 420px; top: 150px; width: 760px; height: 370px; padding: 26px 28px 0; border-radius: 14px; background: var(--white); outline: 1px solid var(--stage-line); outline-offset: -.5px; }
  .label { font-size: 14px; font-weight: 500; line-height: 18px; color: var(--muted); }
  .line { margin-top: 18px; font-size: 22px; font-weight: 700; letter-spacing: -.4px; line-height: 28px; }
  .tiles { display: flex; gap: 24px; margin-top: 30px; }
  .tile { width: 334px; height: 170px; padding: 22px 22px 0; border-radius: 12px; background: var(--surface); outline: 1px solid var(--stage-line); outline-offset: -.5px; }
  .name { font-size: 13px; font-weight: 700; letter-spacing: .8px; line-height: 18px; color: var(--green-ink); }
  .name[data-problem] { color: #96482c; }
  .figure { margin-top: 10px; font-size: 52px; font-weight: 700; letter-spacing: -1px; line-height: 62px; }
  .about { margin-top: 11px; font-size: 14.5px; line-height: 20px; color: var(--muted); }
  .note { margin-top: 27px; font-size: 14px; line-height: 20px; color: var(--muted); }
</style>
