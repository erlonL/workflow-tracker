<script>
  import { t } from '../i18n/index.js';

  let { kind } = $props();
</script>

{#if kind === 'skill'}
  <span class="chip" data-kind="skill">{t('landing.kinds.skill')}</span>
{:else if kind === 'optimization'}
  <span class="chip" data-kind="optimization">{t('landing.kinds.optimization')}</span>
{:else if kind === 'workflow'}
  <span class="chip" data-kind="workflow">{t('landing.kinds.workflow')}</span>
{:else if kind === 'angle'}
  <span class="chip" data-kind="angle">{t('landing.kinds.angle')}</span>
{/if}

<style>
  .chip { flex: none; width: 128px; height: 26px; border-radius: 13px; font-size: 12px; font-weight: 700; letter-spacing: .8px; line-height: 26px; text-align: center; }
  [data-kind='skill'] { background: #E6F6FD; color: #036a96; }
  [data-kind='optimization'] { background: var(--green-bg); color: var(--green-ink); }
  [data-kind='workflow'] { background: #EDEDEE; color: var(--ink); }
  [data-kind='angle'] { background: #FBE9E2; color: #96482c; }
</style>
