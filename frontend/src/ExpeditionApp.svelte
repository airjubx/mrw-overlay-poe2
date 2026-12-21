<script lang="ts">
  // Price labels laid over the game beside Expedition's Runeshape
  // Combinations panel. The window covers the game's client area and lets
  // clicks through; positions come in the game's physical pixels.
  import { onMount } from 'svelte'
  import { Events } from '@wailsio/runtime'
  import { AppService } from '../bindings/poe2filter/internal/app'
  import type { ExpeditionPrice, ExpeditionView, StashLabel, WellLabel } from '../bindings/poe2filter/internal/app/models'
  import { t } from './lib/i18n.svelte'
  import { followAppLanguage } from './lib/windowLang'
  import { money } from './lib/format'
  import RitualBoard from './lib/RitualBoard.svelte'

  let view = $state<ExpeditionView | null>(null)
  let dpr = $state(window.devicePixelRatio || 1)
  // Reads up to this one were hidden. Their labels are dropped before the
  // window goes, and must not come back: a hidden window keeps its last frame
  // and would flash them under the next read.
  let cleared = -1

  function accept(next: ExpeditionView) {
    if (next.seq <= cleared || (view && next.seq < view.seq)) return
    view = next
    dpr = window.devicePixelRatio || 1
  }

  function clear(seq: number) {
    cleared = Math.max(cleared, seq)
    if (view && view.seq <= cleared) view = null
  }

  onMount(() => {
    // Only this window is see-through and lets clicks through; the styles
    // are set here, not in global CSS, which every window's page shares.
    for (const el of [document.documentElement, document.body]) {
      el.style.setProperty('background', 'transparent', 'important')
      el.style.overflow = 'hidden'
      el.style.userSelect = 'none'
      el.style.pointerEvents = 'none'
    }
    AppService.GetExpeditionView().then(accept).catch(() => {})
    const off = Events.On('expedition-view', (event) => accept(event.data as ExpeditionView))
    const offClear = Events.On('expedition-clear', (event) => clear(Number(event.data)))
    const offLang = followAppLanguage()
    return () => {
      off()
      offClear()
      offLang()
    }
  })

  // Each label also names what was read (the matched item, or the raw text
  // when none matched), so a misread shows and players can report it.
  const SHOW_READ_NAME = true

  // A reward's worth; with its count unread, the price of one.
  function price(row: ExpeditionPrice) {
    let text = row.pending ? '…' : '?'
    if (row.valueEx && view) {
      const amount = money(row.valueEx, view.divineEx)
      text = row.countKnown ? amount : t('expedition.each', amount)
    }
    if (SHOW_READ_NAME) text += ` · ${row.name && row.countKnown && row.count > 1 ? `${row.count}× ` : ''}${row.display || row.name || row.text}`
    return text
  }

  // A stash slot's label: what one of the item is worth, and beside it the
  // stack's worth when the stack was read for sure.
  function worth(ex: number) {
    return ex < 0.05 ? '<0.1 ex' : money(ex, view?.divineEx ?? 0)
  }
  function each(slot: StashLabel) { return slot.known && slot.eachEx > 0 ? worth(slot.eachEx) : '?' }
  function stack(slot: StashLabel) {
    return slot.known && slot.eachEx > 0 && slot.countSure && slot.count > 1 ? worth(slot.totalEx) : ''
  }

  const messages: Record<string, string> = {
    notFound: 'expedition.notFound',
    stashLoading: 'expedition.stashLoading',
    wellReveal: 'expedition.wellReveal',
    wellEmpty: 'expedition.wellEmpty',
  }

  // A Well of Souls option's tier as the craft window numbers it, with the
  // tier's range: "T3 · 41–53", "T8" for a fixed value, a span when the
  // item's kind is not known ("T2–T6"), or the Abyss lord of a lord modifier.
  function tier(o: WellLabel) {
    if (!o.found) return '?'
    if (!o.tierHi) return `? · ${t('expedition.wellNoTier')}`
    const range = o.max && o.max !== o.min ? ` · ${o.min}–${o.max}` : ''
    if (o.lord) return `${o.lord}${range}`
    return `${o.tierLo === o.tierHi ? `T${o.tierLo}` : `T${o.tierLo}–T${o.tierHi}`}${range}`
  }
  // Colour by how good the tier is: the best, the top third of the group's
  // tiers, the rest (ofLo is the number of the group's lowest tier).
  function grade(o: WellLabel) {
    if (o.lord) return 'lord'
    if (!o.tierHi) return 'unknown'
    if (o.tierHi === 1) return 'best'
    return o.tierHi <= Math.ceil(o.ofLo / 3) ? 'good' : 'low'
  }
</script>

{#if view}
  {#each view.rows ?? [] as row}
    <div
      class="label"
      class:below={row.below}
      class:unknown={!row.valueEx}
      style:left="{(view.panelRight + row.h * 0.6) / dpr}px"
      style:top="{(row.y + row.h / 2) / dpr}px"
      style:font-size="{Math.max(12, (row.h / dpr) * 0.62)}px"
      style:background={row.bg || undefined}
      style:color={row.color || undefined}
      style:border-color={row.border || undefined}
    >{price(row)}</div>
  {/each}
  <!-- One column just right of the options' panel, each label level with
       its option. Sized by one line, so a wrapped option's is not larger:
       the line read is as tall as the game's capitals, and the label's
       capitals are about 0.73 of its font size, so 1.3 lines match them. -->
  {#each view.well ?? [] as option}
    <div
      class="label well {grade(option)}"
      style:left="{(view.panelRight + option.lineH * 0.4) / dpr}px"
      style:top="{(option.y + option.h / 2) / dpr}px"
      style:font-size="{Math.max(12, (option.lineH / dpr) * 1.3)}px"
    >{tier(option)}</div>
  {/each}
  {#if view.wellSpan && view.well?.length}
    {@const last = view.well[view.well.length - 1]}
    <div
      class="label hint"
      style:left="{(view.panelRight + last.lineH * 0.4) / dpr}px"
      style:top="{(last.y + last.h / 2 + last.lineH * 1.6) / dpr}px"
      style:font-size="{Math.max(12, (last.lineH / dpr) * 0.8)}px"
    >{t('expedition.wellSpan')}</div>
  {/if}
  <!-- A stash slot: the price of one along its bottom, where the game writes
       nothing but a tier in the right corner; the stack's worth top right,
       across from the stack's count. -->
  {#each view.stash ?? [] as slot}
    <div
      class="slot"
      class:below={slot.below}
      style:left="{slot.x / dpr}px"
      style:top="{slot.y / dpr}px"
      style:width="{slot.w / dpr}px"
      style:height="{slot.h / dpr}px"
      style:font-size="{Math.max(9, (slot.h / dpr) * 0.2)}px"
    >
      {#if stack(slot)}<span class="sum">{stack(slot)}</span>{/if}
      <span
        class="each"
        class:unknown={each(slot) === '?'}
        style:background={slot.bg || undefined}
        style:color={slot.color || undefined}
        style:border-color={slot.border || undefined}
      >{each(slot)}</span>
    </div>
  {/each}
  {#if view.ritual}
    <RitualBoard ritual={view.ritual} divineEx={view.divineEx} />
  {/if}
  {#if view.message}
    <div class="label message">{t(messages[view.message] ?? 'expedition.error')}</div>
  {/if}
{/if}

<style>
  .label {
    position: fixed;
    transform: translateY(-50%);
    padding: 0.15em 0.6em;
    border: 1px solid color-mix(in srgb, var(--ui-line-strong, #555042) 80%, transparent);
    border-radius: 3px;
    background: color-mix(in srgb, var(--ui-sunk, #111310) 88%, transparent);
    color: var(--ui-gold-bright, #e2d6b8);
    font-weight: 600;
    line-height: 1.35;
    white-space: nowrap;
  }
  .below { opacity: 0.5; }
  .slot {
    position: fixed;
    font-weight: 700;
    line-height: 1.15;
    white-space: nowrap;
  }
  .slot span {
    position: absolute;
    padding: 0 0.3em;
    border: 1px solid color-mix(in srgb, var(--ui-line-strong, #555042) 80%, transparent);
    border-radius: 2px;
    background: color-mix(in srgb, var(--ui-sunk, #111310) 90%, transparent);
    color: var(--ui-gold-bright, #e2d6b8);
  }
  .slot .each { left: 0; bottom: 0; }
  .slot .sum {
    right: 0;
    top: 0;
    font-size: 0.85em;
    font-weight: 600;
    color: var(--ui-muted, #b5ad98);
  }
  .well.best { color: #f2d46b; border-color: #b8963a; }
  .well.good { color: #cfe7a8; }
  .well.low { color: var(--ui-muted, #9a9484); }
  .well.lord { color: #9fe07a; border-color: #4f8a35; }
  .well.unknown { color: var(--ui-muted, #9a9484); }
  .hint {
    font-weight: 500;
    color: var(--ui-muted, #9a9484);
    white-space: normal;
    max-width: 22em;
  }
  .unknown { color: var(--ui-muted, #9a9484); }
  .message {
    left: 2vw;
    top: 12vh;
    transform: none;
    font-size: 15px;
  }
</style>
