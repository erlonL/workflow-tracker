<script>
  import { t } from '../i18n/index.js';
</script>

<div class="desktop">
  <div class="wallpaper"><div class="orb"></div></div>

  <!-- GNOME-style top bar -->
  <div class="topbar">
    <svg class="activities" viewBox="0 0 40 12" width="40" height="12" role="img" aria-label={t('landing.bar.activities')}>
      <rect x="0" y="2" width="26" height="8" rx="4" fill="var(--white)" />
      <circle cx="34" cy="6" r="3" fill="var(--white)" opacity=".5" />
    </svg>
    <span class="date">{t('landing.bar.clock')}</span>
    <!-- Tray: four line icons from one 24-grid family (same stroke, size, rhythm). The gap before the power icon is where the product dot sits (Dot.svelte, x=1440). -->
    <svg class="tray" viewBox="0 0 136 20" width="136" height="20" aria-hidden="true">
      <svg x="0" y="0" width="20" height="20" viewBox="0 0 24 24">
        <path d="M12 20h.01M2 8.82a15 15 0 0 1 20 0M5 12.86a10 10 0 0 1 14 0M8.5 16.43a5 5 0 0 1 7 0" />
      </svg>
      <svg x="30" y="0" width="20" height="20" viewBox="0 0 24 24">
        <path d="M11 4.7a.7.7 0 0 0-1.2-.5L6.4 7.6A1.4 1.4 0 0 1 5.4 8H3a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2.4a1.4 1.4 0 0 1 1 .4l3.4 3.4a.7.7 0 0 0 1.2-.5zM16 9a5 5 0 0 1 0 6M19.4 18.4a9 9 0 0 0 0-12.8" />
      </svg>
      <svg x="60" y="0" width="20" height="20" viewBox="0 0 24 24">
        <rect x="2" y="6" width="16" height="12" rx="2" />
        <path d="M22 14v-4M6 10v4M10 10v4M14 10v4" />
      </svg>
      <svg x="116" y="0" width="20" height="20" viewBox="0 0 24 24">
        <path d="M12 2v10M18.4 6.6a9 9 0 1 1-12.8 0" />
      </svg>
    </svg>
  </div>
</div>

<!-- Zed window: the same four files open, and never the docs -->
<div class="window zed" data-anim="window">
  <div class="titlebar">
    <svg class="appicon" width="20" height="20"></svg>
  </div>
  <div class="body">
    <div class="tree">
      <div class="node" style="padding-left: 14px">api</div>
      <div class="node" style="padding-left: 30px">routes.py</div>
      <div class="node" style="padding-left: 30px">handlers.py</div>
      <div class="node" style="padding-left: 30px">schemas.py</div>
      <div class="node" style="padding-left: 30px">tests</div>
      <div class="node" style="padding-left: 30px">docs</div>
      <div class="node" data-warn style="padding-left: 46px">api.md</div>
    </div>
    <div class="pane">
      <div class="tabs">
        <span class="tab" data-active>routes.py</span>
        <span class="tab">handlers.py</span>
        <span class="tab">schemas.py</span>
        <span class="tab">test_refund.py</span>
      </div>
      <div class="code">
        <div class="codeline"><span class="num">1</span><span>@router.post("/orders/refund")</span></div>
        <div class="codeline"><span class="num">2</span><span>def refund(req: RefundIn):</span></div>
        <div class="codeline"><span class="num">3</span><span class="indent">order = orders.get(req.id)</span></div>
        <div class="codeline"><span class="num">4</span><span class="indent">return handlers.refund(order)</span></div>
      </div>
    </div>
  </div>
</div>

<!-- Claude Code window: the same prompt, and the same correction -->
<div class="window chat" data-anim="window">
  <div class="titlebar">
    <svg class="appicon" width="20" height="20"><use href="#i-claude" /></svg>
  </div>
  <div class="messages">
    <div class="who first">{t('landing.chat.you')}</div>
    <div class="bubble">{t('landing.chat.ask1')}</div>
    <div class="who reply-from"><svg width="16" height="16"><use href="#i-claude" /></svg><span>{t('landing.chat.claude')}</span></div>
    <div class="say">{t('landing.chat.say1')}</div>
    <div class="tool">{t('landing.chat.step1a')}</div>
    <div class="tool next">{t('landing.chat.step1b')}</div>
    <div class="who again">{t('landing.chat.you')}</div>
    <div class="bubble">{t('landing.chat.ask2')}</div>
    <div class="who reply-from second"><svg width="16" height="16"><use href="#i-claude" /></svg><span>{t('landing.chat.claude')}</span></div>
    <div class="say">{t('landing.chat.say2')}</div>
    <div class="tool">{t('landing.chat.step2a')}</div>
    <div class="tool next">{t('landing.chat.step2b')}</div>
    <div class="input"><i class="caret" data-anim="caret"></i></div>
  </div>
</div>

<style>
  .desktop { position: absolute; left: 100px; top: 100px; width: 1400px; height: 590px; }
  .wallpaper { position: absolute; inset: 0; overflow: hidden; border-radius: 16px; background: linear-gradient(to bottom right, #FBFDFE, #E3F3FB); outline: 1px solid var(--stage-line); outline-offset: -.5px; }
  .orb { position: absolute; left: 910px; top: 270px; width: 540px; height: 540px; border-radius: 50%; opacity: .22; background: radial-gradient(circle 405px at 34% 28%, #fff, #CDEEFB 30%, var(--blue) 100%); }

  .topbar { position: relative; display: flex; align-items: center; height: 32px; padding: 0 24px; border-radius: 16px 16px 0 0; background: var(--ink); color: var(--white); font-size: 13px; font-weight: 500; }
  .date { position: absolute; left: 50%; transform: translateX(-50%); }
  .tray { position: absolute; right: 24px; top: 6px; fill: none; stroke: var(--white); stroke-width: 1.75; stroke-linecap: round; stroke-linejoin: round; opacity: .85; }

  .window { position: absolute; border-radius: 12px; background: var(--white); outline: 1px solid var(--stage-line); outline-offset: -.5px; }
  .zed { left: 150px; top: 170px; width: 540px; height: 400px; }
  .chat { left: 730px; top: 160px; width: 720px; height: 480px; }
  .titlebar { display: flex; align-items: center; gap: 8px; height: 40px; padding: 0 16px; border-radius: 12px 12px 0 0; background: var(--stage-soft); font-size: 13px; font-weight: 700; }

  .body { display: flex; height: 360px; }
  .tree { flex: none; width: 170px; padding: 8px 8px 0; border-right: 1px solid var(--stage-line); }
  .node { height: 26px; line-height: 26px; border-radius: 4px; font-size: 13px; white-space: pre; }
  .node[data-warn] { background: var(--warn-bg); color: var(--warn-ink); }
  .pane { flex: 1; min-width: 0; }
  .tabs { display: flex; height: 32px; border-bottom: 1px solid var(--stage-line); background: var(--stage-soft); font-size: 12px; }
  .tab { display: flex; align-items: center; padding: 0 12px; color: var(--gray); white-space: nowrap; }
  .tab[data-active] { background: var(--white); color: var(--ink); font-weight: 500; }
  .code { padding: 12px 0 0; font: 13px/24px ui-monospace, 'SF Mono', Menlo, monospace; }
  .codeline { padding: 0 16px 0 0; white-space: pre; }
  .indent { padding-left: 4ch; }
  .num { display: inline-block; width: 36px; padding-right: 14px; text-align: right; color: var(--gray); opacity: .6; }

  .messages { display: flex; flex-direction: column; align-items: flex-start; padding: 0 30px; }
  .who { display: flex; align-items: center; gap: 6px; height: 16px; font-size: 12px; font-weight: 500; line-height: 16px; color: var(--gray); }
  .first { margin-top: 8px; }
  .reply-from { margin-top: 18px; }
  .again { margin-top: 20px; }
  .second { margin-top: 16px; }
  .bubble { height: 34px; margin-top: 4px; padding: 0 18px; border-radius: 17px; background: var(--ink); color: var(--white); font-size: 13.5px; font-weight: 500; line-height: 34px; }
  .say { margin-top: 5px; font-size: 14px; line-height: 20px; }
  .tool { margin-top: 3px; font-size: 13px; line-height: 22px; color: var(--gray); }
  .tool.next { margin-top: 0; }
  .input { position: relative; display: flex; align-items: center; width: 660px; height: 32px; margin-top: 44px; padding-left: 28px; border-radius: 16px; background: var(--white); outline: 1px solid var(--stage-line); outline-offset: -.5px; font-size: 13px; color: var(--gray); }
  .caret { position: absolute; left: 18px; top: 8px; width: 2px; height: 16px; background: var(--ink); }
</style>
