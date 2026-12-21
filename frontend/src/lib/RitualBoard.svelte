<script lang="ts">
  import type { RitualView } from '../../bindings/poe2filter/internal/app/models'
  import type { Entry } from '../../bindings/poe2filter/internal/ritual/models'
  import { money } from './format'
  import { t, locale } from './i18n.svelte'

  // The list of a Ritual's favours, laid over the game beside the Favours
  // window: every favour looked at with the shortcut, the best worth per
  // 1,000 Tribute first, and which of them the Tribute buys the most with.
  //
  // It stands by the right edge of the game, within its right 29%: the
  // shortcut reads the left 70% of the game's client area, so the list is
  // never read back as part of the window.
  let { ritual, divineEx }: { ritual: RitualView; divineEx: number } = $props()

  // The label window covers the game's client area, so its own size is the
  // game's: in physical pixels, the page's size times the pixels to a CSS
  // pixel.
  let innerWidth = $state(window.innerWidth)
  let innerHeight = $state(window.innerHeight)
  const dpr = $derived(innerWidth && innerHeight ? window.devicePixelRatio || 1 : 1)
  const gameW = $derived(innerWidth * dpr)
  const gameH = $derived(innerHeight * dpr)

  // Sizes follow the game's height, as the price labels' do (labelBoard.ts).
  const font = $derived(Math.max(12, (0.0125 * gameH) / dpr))
  const width = $derived(Math.min(0.52 * gameH, 0.285 * gameW) / dpr)
  const left = $derived((gameW - 0.012 * gameH) / dpr - width)
  const top = $derived((0.095 * gameH) / dpr)
  // As many rows as fit above the inventory's grid; the rest are counted.
  const fit = $derived(Math.max(4, Math.floor((0.46 * gameH) / dpr / (font * 1.75))))

  const entries = $derived(ritual.entries ?? [])
  const shown = $derived(entries.slice(0, fit))
  const tribute = (n: number) => n.toLocaleString(locale())

  function named(e: Entry) { return e.count > 1 ? `${e.count}× ${e.name}` : e.name }
  function mark(e: Entry) { return e.state === 'bought' ? '✓' : e.state === 'deferred' ? '⧗' : e.basket ? '★' : '' }
  function deferral(e: Entry) {
    if (e.state || e.affordable || !e.deferTotal) return ''
    return (e.deferGuess ? '≈' : '') + tribute(e.deferTotal)
  }
</script>

<svelte:window bind:innerWidth bind:innerHeight />

<section class="ritual" style:left="{left}px" style:top="{top}px" style:width="{width}px" style:font-size="{font}px">
  <header>
    <strong>{t('ritual.title')}</strong>
    <span>{ritual.available ? t('ritual.tribute', tribute(ritual.available)) : t('ritual.tributeUnknown')}</span>
  </header>
  {#if entries.length}
    <div class="grid">
      <span class="head"></span><span class="head"></span>
      <span class="head num">{t('ritual.col.worth')}</span>
      <span class="head num">{t('ritual.col.cost')}</span>
      <span class="head num">{t('ritual.col.perK')}</span>
      <span class="head num">{t('ritual.col.defer')}</span>
      {#each shown as e (e.name + '|' + e.count)}
        <div class="row" class:basket={e.basket} class:done={!!e.state} class:last={e.name === ritual.last}>
          <span class="mark">{mark(e)}</span>
          <span class="name" lang="en">{named(e)}</span>
          <span class="num worth">{e.priced ? money(e.valueEx, divineEx) : '?'}</span>
          <span class="num" class:short={!e.state && ritual.available > 0 && e.cost > 0 && !e.affordable}>{e.cost ? tribute(e.cost) : '—'}</span>
          <span class="num ratio">{e.perK ? money(e.perK, divineEx) : ''}</span>
          <span class="num defer">{e.state ? t(e.state === 'bought' ? 'ritual.bought' : 'ritual.deferred') : deferral(e)}</span>
        </div>
      {/each}
    </div>
    {#if entries.length > shown.length}<p class="more">{t('ritual.more', entries.length - shown.length)}</p>{/if}
  {/if}
  {#if ritual.basketCost > 0}
    <p class="basket-line"><b>★</b> {t('ritual.basket', money(ritual.basketEx, divineEx), tribute(ritual.basketCost))}</p>
  {/if}
  {#if ritual.note}<p class="hint">{t(ritual.note === 'unread' ? 'ritual.unread' : 'ritual.hover')}</p>{/if}
  {#if ritual.clearKey && entries.length}<p class="foot">{t('ritual.clear', ritual.clearKey)}</p>{/if}
</section>

<style>
  /* One plate, dark enough to read over anything the game draws behind it,
     as the price labels are. */
  .ritual {
    position: fixed;
    box-sizing: border-box;
    padding: 0.55em 0.7em 0.5em;
    border: 1px solid color-mix(in srgb, var(--ui-gold-dim, #6a6047) 90%, transparent);
    border-radius: 4px;
    background: color-mix(in srgb, var(--ui-sunk, #0a0c0e) 93%, transparent);
    box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.75), 0 3px 12px rgba(0, 0, 0, 0.55);
    color: var(--ui-text, #dcdcd8);
    font-weight: 600;
    line-height: 1.35;
    white-space: nowrap;
  }
  header { display: flex; justify-content: space-between; align-items: baseline; gap: 1em; margin-bottom: 0.35em; }
  header strong { font-family: var(--serif); color: var(--ui-gold-bright, #e2d4ae); letter-spacing: 0.03em; }
  header span { color: var(--ui-gold-bright, #e2d4ae); font-variant-numeric: tabular-nums; }
  .grid { display: grid; grid-template-columns: 1.1em minmax(0, 1fr) auto auto auto auto; column-gap: 0.75em; align-items: baseline; }
  .head { padding-bottom: 0.15em; border-bottom: 1px solid color-mix(in srgb, var(--ui-line-strong, #4a525b) 55%, transparent); color: var(--ui-muted, #8d9189); font-size: 0.78em; font-weight: 500; }
  .row { display: grid; grid-column: 1 / -1; grid-template-columns: subgrid; align-items: baseline; padding: 0.14em 0; border-bottom: 1px solid color-mix(in srgb, var(--ui-line-strong, #4a525b) 22%, transparent); }
  .row.last { background: color-mix(in srgb, var(--ui-gold-bright, #e2d4ae) 9%, transparent); }
  .row.done { color: var(--ui-muted, #8d9189); }
  .mark { color: var(--ui-gold-bright, #e2d4ae); text-align: center; }
  .name { overflow: hidden; text-overflow: ellipsis; }
  .row.basket .name { color: var(--ui-gold-bright, #e2d4ae); }
  .num { text-align: right; font-variant-numeric: tabular-nums; }
  .worth { color: var(--ui-gold-bright, #e2d4ae); font-weight: 700; }
  .row.done .worth { color: inherit; font-weight: 600; }
  .short { color: var(--ui-bad, #df8179); }
  .ratio { font-weight: 700; }
  .defer { color: var(--ui-muted, #8d9189); font-size: 0.86em; }
  p { margin: 0.4em 0 0; white-space: normal; }
  .basket-line b { color: var(--ui-gold-bright, #e2d4ae); }
  .more, .foot { color: var(--ui-muted, #8d9189); font-size: 0.8em; font-weight: 500; }
  .hint { color: var(--ui-warn, #d9a24a); font-size: 0.9em; }
</style>
