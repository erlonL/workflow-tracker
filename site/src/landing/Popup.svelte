<script>
  import { t } from '../i18n/index.js';
</script>

<!-- The popup: a green card dropping from the dot -->
<div class="popup" data-anim="popup">
  <svg class="arrow" viewBox="1420 128 40 24" width="40" height="24">
    <path class="edge" d="M1422 151L1440 132L1458 151" />
    <path class="cover" d="M1423 151L1440 134L1457 151z" />
  </svg>
  <div class="head">
    <span class="badge"><i></i></span>
    <div>
      <div class="title">{t('landing.popup.title')}</div>
      <div class="sub">{t('landing.popup.sub')}</div>
    </div>
  </div>
  <div class="review">{t('landing.popup.review')}</div>
</div>

<style>
  .popup { position: absolute; left: 1139px; top: 149px; width: 322px; height: 110px; padding: 18px 19px 0; border: 2px solid var(--green-edge); border-radius: 17px; background: var(--white); }
  .arrow { position: absolute; left: 279px; top: -23px; overflow: visible; }
  .edge { fill: var(--white); stroke: var(--green-edge); stroke-width: 2; stroke-linejoin: round; }
  .cover { fill: var(--white); }
  .head { display: flex; align-items: flex-start; gap: 14px; }
  .badge { display: grid; place-items: center; width: 32px; height: 32px; margin-top: 5px; border-radius: 50%; background: var(--green-bg); }
  .badge i { width: 12px; height: 12px; border-radius: 50%; background: var(--green); }
  .title { font-size: 18px; font-weight: 700; line-height: 24px; }
  .sub { margin-top: 2px; font-size: 14px; line-height: 20px; color: var(--muted); }
  .review { width: 96px; height: 28px; margin-top: 7px; border-radius: 14px; background: var(--green); color: var(--white); font-size: 14px; font-weight: 500; line-height: 28px; text-align: center; }
</style>
