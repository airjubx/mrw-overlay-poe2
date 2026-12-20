<script lang="ts">
  import { onMount } from 'svelte'
  import { AppService } from '../../bindings/poe2filter/internal/app'
  import type { RateRow, RateSheet } from '../../bindings/poe2filter/internal/overlay/models'
  import { listedAgo } from './overlayQuery'
  import { inUnit, rateAmount, rateSentence } from './rateSheet'
  import { t } from './i18n.svelte'

  // The price list's basic currencies told in the three that listings are
  // priced in. The sheet opens while the pointer is on it and stays open when
  // its button was clicked.
  let sheet = $state<RateSheet | null>(null)
  let hovered = $state(false)
  let pinned = $state(false)
  let root = $state<HTMLElement | null>(null)
  let leaving: ReturnType<typeof setTimeout> | undefined

  const open = $derived(hovered || pinned)

  function load() {
    AppService.CurrencyRates().then((next) => (sheet = next)).catch(() => {})
  }

  onMount(() => {
    load()
    const refresh = () => { if (document.visibilityState === 'visible') load() }
    const outside = (event: PointerEvent) => {
      if (pinned && root && !root.contains(event.target as Node)) { pinned = false; hovered = false }
    }
    window.addEventListener('focus', refresh)
    document.addEventListener('visibilitychange', refresh)
    document.addEventListener('pointerdown', outside)
    return () => {
      clearTimeout(leaving)
      window.removeEventListener('focus', refresh)
      document.removeEventListener('visibilitychange', refresh)
      document.removeEventListener('pointerdown', outside)
    }
  })

  function enter() {
    clearTimeout(leaving)
    if (!open) load()
    hovered = true
  }

  // A short wait, so crossing the gap between the button and the sheet does
  // not close it.
  function leave() {
    clearTimeout(leaving)
    leaving = setTimeout(() => (hovered = false), 180)
  }

  function toggle() {
    pinned = !pinned
    if (pinned) load()
    else hovered = false
  }

  function key(event: KeyboardEvent) {
    if (event.key === 'Escape' && open) { pinned = false; hovered = false }
  }

  const units = $derived.by(() => {
    const image = (name: string) => sheet?.main?.find((row) => row.name === name)?.image ?? ''
    return [
      { name: 'Exalted Orb', short: 'ex', ex: 1, image: image('Exalted Orb') },
      { name: 'Chaos Orb', short: 'chaos', ex: sheet?.chaosEx ?? 0, image: image('Chaos Orb') },
      { name: 'Divine Orb', short: 'div', ex: sheet?.divineEx ?? 0, image: image('Divine Orb') },
    ].filter((unit) => unit.ex > 0)
  })

  const updated = $derived.by(() => {
    if (!sheet) return ''
    const when = Date.parse(sheet.generatedAt)
    if (Number.isFinite(when) && Date.now() - when < 60000) return t('ov.cc.justNow')
    return t('ov.cc.ago', listedAgo(sheet.generatedAt))
  })
</script>

{#snippet line(row: RateRow)}
  <tr>
    <th scope="row"><div class="name">{#if row.image}<img src={row.image} alt="" />{:else}<i></i>{/if}<span title={row.name}>{row.name}</span></div></th>
    {#each units as unit (unit.name)}
      {#if unit.name === row.name}
        <td class="self">1</td>
      {:else}
        {@const amount = inUnit(row.valueEx, unit.ex)}
        <td class:small={amount < 0.001} title={rateSentence(row.name, unit.name, amount)}>{rateAmount(amount)}</td>
      {/if}
    {/each}
  </tr>
{/snippet}

<svelte:window onkeydown={key} />

{#if sheet && sheet.divineEx > 0}
  <div class="rates" bind:this={root} role="group" onpointerenter={enter} onpointerleave={leave}>
    <button type="button" class="chip" class:on={open} aria-expanded={open} title={pinned ? '' : t('mk.rates.pin')} onclick={toggle}>
      1 div = <b>{rateAmount(sheet.divineEx)}</b> ex{#if sheet.chaosEx > 0}<i>·</i><b>{rateAmount(inUnit(sheet.divineEx, sheet.chaosEx))}</b> chaos{/if}
    </button>
    {#if open}
      <div class="sheet">
        <div class="head"><strong>{t('mk.rates.title')}</strong></div>
        <div class="scroll">
          <table>
            <colgroup><col />{#each units as unit (unit.name)}<col class={unit.short} />{/each}</colgroup>
            <thead>
              <tr>
                <th scope="col">1 ×</th>
                {#each units as unit (unit.name)}
                  <th scope="col" title={unit.name}>{#if unit.image}<img src={unit.image} alt={unit.name} />{/if}{unit.short}</th>
                {/each}
              </tr>
            </thead>
            <tbody class="main">
              {#each sheet.main ?? [] as row (row.name)}{@render line(row)}{/each}
            </tbody>
            <tbody>
              {#each sheet.rows ?? [] as row (row.name)}{@render line(row)}{/each}
            </tbody>
          </table>
        </div>
        <p class="source" title={t('ov.cc.sourceTitle')}>{t('ov.cc.source', sheet.league, updated)}</p>
      </div>
    {/if}
  </div>
{/if}

<style>
  .rates { --wails-draggable: no-drag; position: relative; flex: 0 0 auto; }
  .chip { padding: 2px 7px; border: 1px solid var(--ui-line,#3b3d36); border-radius: 2px; background: var(--ui-surface,#1a1c19); color: var(--muted); font: inherit; font-size: 10px; white-space: nowrap; cursor: pointer; font-variant-numeric: tabular-nums; }
  .chip b { color: var(--gold-bright); font-weight: 600; }
  .chip i { margin: 0 5px; font-style: normal; }
  .chip:hover, .chip.on { border-color: var(--gold-dim); color: var(--ui-text-2,#aaa); }
  .sheet { position: absolute; top: calc(100% + 6px); right: 0; z-index: 60; width: 400px; display: flex; flex-direction: column; max-height: min(560px, calc(100vh - 56px)); border: 1px solid var(--ui-line-strong,#4a4030); background: var(--ui-surface-3,#151715); box-shadow: 0 10px 28px var(--ui-shadow,rgba(0,0,0,.7)); cursor: default; }
  /* Fills the gap under the button, so the pointer never leaves on its way down. */
  .sheet::before { content: ''; position: absolute; left: 0; right: 0; top: -7px; height: 7px; }
  .head { padding: 7px 10px 6px; border-bottom: 1px solid var(--ui-line,#2a2820); }
  .head strong { font-family: var(--serif); color: var(--gold-bright); font-size: 12px; letter-spacing: .04em; }
  .scroll { overflow-x: hidden; overflow-y: auto; min-height: 0; }
  table { width: 100%; table-layout: fixed; border-collapse: collapse; font-size: 11px; font-variant-numeric: tabular-nums; }
  thead th { position: sticky; top: 0; z-index: 1; padding: 5px 8px; background: var(--ui-surface-3,#151715); border-bottom: 1px solid var(--ui-line,#2a2820); color: var(--muted); font-size: 10px; font-weight: 400; text-align: right; white-space: nowrap; }
  thead th:first-child { text-align: left; }
  col.ex { width: 76px; }
  col.chaos { width: 66px; }
  col.div { width: 62px; }
  thead img { width: 16px; height: 16px; margin-right: 3px; vertical-align: -4px; object-fit: contain; }
  tbody th { padding: 3px 8px; color: var(--ui-text-2,#aaa); font-weight: 400; text-align: left; }
  .name { display: flex; align-items: center; gap: 6px; min-width: 0; }
  .name span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .name img, .name i { flex: 0 0 20px; width: 20px; height: 20px; object-fit: contain; }
  td { padding: 3px 8px; color: var(--gold-bright); text-align: right; white-space: nowrap; cursor: help; }
  td.self, td.small { color: var(--muted); cursor: default; }
  tbody tr:hover { background: var(--ui-tint,rgba(194,151,70,.08)); }
  tbody.main th { color: var(--ui-gold-bright,#f0e0b0); }
  tbody.main tr:last-child th, tbody.main tr:last-child td { padding-bottom: 6px; }
  tbody.main + tbody tr:first-child th, tbody.main + tbody tr:first-child td { padding-top: 6px; border-top: 1px solid var(--ui-line-strong,#4a4030); }
  .source { margin: 0; padding: 5px 10px 6px; border-top: 1px solid var(--ui-line,#2a2820); color: var(--ui-muted,#686e74); font-size: 9px; text-align: center; }
</style>
