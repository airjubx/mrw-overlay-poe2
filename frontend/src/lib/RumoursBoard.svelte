<script lang="ts">
  import type { RumoursView } from '../../bindings/poe2filter/internal/app/models'
  import { t } from './i18n.svelte'

  // Uncharted Waters / Island Rumours card for the tooltip currently on screen,
  // styled with the app's native overlay theme (matching RitualBoard).
  let { rumours }: { rumours: RumoursView } = $props()

  let innerWidth = $state(window.innerWidth)
  let innerHeight = $state(window.innerHeight)
  const dpr = $derived(innerWidth && innerHeight ? window.devicePixelRatio || 1 : 1)
  const gameW = $derived(innerWidth * dpr)
  const gameH = $derived(innerHeight * dpr)

  const font = $derived(Math.max(12, (0.0125 * gameH) / dpr))
  const width = $derived(Math.min(0.46 * gameH, 0.29 * gameW) / dpr)
  const margin = $derived((0.014 * gameH) / dpr)

  const left = $derived.by(() => {
    const viewW = gameW / dpr
    const pLeft = rumours.panelLeft > 0 ? rumours.panelLeft / dpr : 0
    const pRight = rumours.panelRight > 0 ? rumours.panelRight / dpr : 0
    if (pLeft > 0 && pLeft - margin - width >= margin) {
      return pLeft - margin - width
    }
    if (pRight > 0 && pRight + margin + width <= viewW - margin) {
      return pRight + margin
    }
    return Math.max(margin, viewW - margin - width)
  })

  const top = $derived.by(() => {
    const viewH = gameH / dpr
    const pTop = rumours.panelTop > 0 ? rumours.panelTop / dpr : 0.14 * viewH
    return Math.max(margin, Math.min(pTop, viewH * 0.55))
  })

  const entries = $derived(rumours.entries ?? [])
</script>

<svelte:window bind:innerWidth bind:innerHeight />

<section class="rumours" style:left="{left}px" style:top="{top}px" style:width="{width}px" style:font-size="{font}px">
  <header>
    <div class="title-group">
      <strong>{t('rumours.title')}</strong>
      <span class="grade t-{rumours.grade.toLowerCase()}">{rumours.grade}</span>
    </div>
    <span class="summary">{t('rumours.count', entries.length)}</span>
  </header>

  <div class="list">
    {#each entries as e (e.title)}
      <div class="entry">
        <div class="meta">
          <div class="name" lang="en">{e.title}</div>
          <div class="desc" lang="en">{e.island} · {e.note}</div>
        </div>
        <span class="tier t-{e.tier.toLowerCase()}">{e.tier}</span>
      </div>
    {/each}
  </div>
</section>

<style>
  /* Same native plate tokens as RitualBoard and ExpeditionApp. */
  .rumours {
    position: fixed;
    box-sizing: border-box;
    padding: 0.6em 0.78em 0.6em;
    border: 1px solid color-mix(in srgb, var(--ui-gold-dim, #6a6047) 90%, transparent);
    border-radius: 4px;
    background: color-mix(in srgb, var(--ui-sunk, #0a0c0e) 93%, transparent);
    box-shadow:
      0 0 0 1px rgba(0, 0, 0, 0.75),
      inset 0 0 0 1px color-mix(in srgb, var(--ui-gold-bright, #e2d4ae) 7%, transparent),
      0 3px 12px rgba(0, 0, 0, 0.55);
    color: var(--ui-text, #dcdcd8);
    font-weight: 600;
    line-height: 1.35;
  }

  header {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 0.8em;
    margin-bottom: 0.45em;
    padding-bottom: 0.3em;
    border-bottom: 1px solid color-mix(in srgb, var(--ui-line-strong, #4a525b) 55%, transparent);
  }

  .title-group {
    display: inline-flex;
    align-items: baseline;
    gap: 0.45em;
  }

  header strong {
    font-family: var(--serif);
    font-size: 1.15em;
    color: var(--ui-gold-bright, #e2d4ae);
    letter-spacing: 0.03em;
  }

  .grade {
    font-weight: 800;
    font-size: 1.05em;
    letter-spacing: 0.02em;
  }

  .summary {
    color: var(--ui-muted, #8d9189);
    font-size: 0.82em;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 0.45em;
  }

  .entry {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 0.75em;
  }

  .meta {
    min-width: 0;
    flex: 1;
  }

  .name {
    color: var(--ui-text, #dcdcd8);
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .desc {
    color: var(--ui-muted, #8d9189);
    font-size: 0.8em;
    font-weight: 500;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .tier {
    flex-shrink: 0;
    min-width: 2.1em;
    padding: 0.12em 0.45em;
    border-radius: 3px;
    border: 1px solid color-mix(in srgb, var(--ui-line-strong, #4a525b) 70%, transparent);
    text-align: center;
    font-size: 0.84em;
    font-weight: 800;
    line-height: 1.2;
  }

  .tier.t-s {
    background: color-mix(in srgb, var(--ui-gold-bright, #e2d4ae) 22%, transparent);
    border-color: color-mix(in srgb, var(--ui-gold-bright, #e2d4ae) 75%, transparent);
    color: var(--ui-gold-bright, #e2d4ae);
  }
  .grade.t-s { color: var(--ui-gold-bright, #e2d4ae); }

  .tier.t-a {
    background: color-mix(in srgb, var(--ui-good, #52c97a) 22%, transparent);
    border-color: color-mix(in srgb, var(--ui-good, #52c97a) 68%, transparent);
    color: var(--ui-good, #7ee29f);
  }
  .grade.t-a { color: var(--ui-good, #7ee29f); }

  .tier.t-b {
    background: color-mix(in srgb, #6ba8e5 20%, transparent);
    border-color: color-mix(in srgb, #6ba8e5 65%, transparent);
    color: #8cc2f5;
  }
  .grade.t-b { color: #8cc2f5; }

  .tier.t-c {
    background: color-mix(in srgb, var(--ui-muted, #8d9189) 18%, transparent);
    border-color: color-mix(in srgb, var(--ui-muted, #8d9189) 55%, transparent);
    color: var(--ui-text, #dcdcd8);
  }
  .grade.t-c { color: var(--ui-text, #dcdcd8); }

  .tier.t-d {
    background: color-mix(in srgb, var(--ui-bad, #df8179) 16%, transparent);
    border-color: color-mix(in srgb, var(--ui-bad, #df8179) 50%, transparent);
    color: var(--ui-bad, #df8179);
  }
  .grade.t-d { color: var(--ui-bad, #df8179); }
</style>
