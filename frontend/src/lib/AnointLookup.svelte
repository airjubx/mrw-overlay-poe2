<script lang="ts">
  import { onMount } from 'svelte'
  import { AppService } from '../../bindings/poe2filter/internal/app'
  import type { AnointSheet } from '../../bindings/poe2filter/internal/app/models'
  import type { Cost, EmotionPrice } from '../../bindings/poe2filter/internal/anoint/models'
  import AnointRecipe from './AnointRecipe.svelte'
  import { indexAnoints, searchAnoints, type AnointSort } from './anointSearch'
  import { fold } from './wordMatch'
  import { listedAgo } from './overlayQuery'
  import { money } from './format'
  import { t } from './i18n.svelte'

  // The market's Anoints tab: every passive an amulet can be anointed with,
  // found by name or effect, with what its three emotions cost at the
  // filter's prices. The list comes once from the app and is searched here,
  // so typing narrows it at once and nothing goes online.
  let sheet = $state<AnointSheet | null>(null)
  let query = $state('')
  let sort = $state<AnointSort>('match')
  let chosen = $state<string[]>([])
  let input = $state<HTMLInputElement | null>(null)

  // Enough rows to scroll through; a search narrows faster than that.
  const shownMax = 120

  function load() {
    AppService.Anoints().then((next) => (sheet = next)).catch(() => {})
  }

  onMount(() => {
    load()
    input?.focus()
    // Prices may have moved while the window was hidden.
    const refresh = () => { if (document.visibilityState === 'visible') load() }
    window.addEventListener('focus', refresh)
    document.addEventListener('visibilitychange', refresh)
    return () => {
      window.removeEventListener('focus', refresh)
      document.removeEventListener('visibilitychange', refresh)
    }
  })

  const index = $derived(indexAnoints(sheet?.notables ?? [], fold))
  const found = $derived(searchAnoints(index, query, sort, chosen, fold))
  const shown = $derived(found.slice(0, shownMax))
  const divineEx = $derived(sheet?.divineEx ?? 0)
  const emotions = $derived(new Map((sheet?.emotions ?? []).map((e) => [e.key, e])))
  const hasPrices = $derived((sheet?.emotions ?? []).some((e) => e.found))
  const updated = $derived(sheet?.generatedAt ? t('ov.cc.ago', listedAgo(sheet.generatedAt)) : '')

  function recipe(n: Cost): EmotionPrice[] {
    return (n.recipe ?? []).map((key) => emotions.get(key) ?? { key, item: key, valueEx: 0, found: false })
  }

  function total(n: Cost): string {
    if (!n.totalEx) return t('an.unpriced')
    return (n.complete ? '' : '≥ ') + money(n.totalEx, divineEx)
  }

  function toggle(key: string) {
    chosen = chosen.includes(key) ? chosen.filter((k) => k !== key) : [...chosen, key]
  }
</script>

<div class="anoint">
  <div class="bar">
    <input bind:this={input} bind:value={query} placeholder={t('an.search')} spellcheck="false" onkeydown={(event) => { if (event.key === 'Escape' && query) { event.stopPropagation(); query = '' } }} />
    <div class="sort" role="group">
      <button class:on={sort === 'match'} onclick={() => (sort = 'match')}>{t('an.sort.match')}</button>
      <button class:on={sort === 'cheap'} onclick={() => (sort = 'cheap')}>{t('an.sort.cheap')}</button>
      <button class:on={sort === 'dear'} onclick={() => (sort = 'dear')}>{t('an.sort.dear')}</button>
    </div>
  </div>
  <div class="emotions" role="group" aria-label={t('an.emotions')}>
    {#each sheet?.emotions ?? [] as e (e.key)}
      <button class:on={chosen.includes(e.key)} aria-pressed={chosen.includes(e.key)} title={t('an.emotionFilter', e.item)} onclick={() => toggle(e.key)}>
        {#if e.image}<img src={e.image} alt="" />{/if}<span lang="en">{e.key}</span><b class:none={!e.found}>{e.found ? money(e.valueEx, divineEx) : '—'}</b>
      </button>
    {/each}
  </div>
  <p class="meta">
    {#if sheet}{t('an.count', found.length)}{#if found.length > shown.length}{' · '}{t('an.showing', shown.length)}{/if}{#if hasPrices}{' · '}{t('ov.cc.source', sheet.league, updated)}{/if}{/if}
  </p>
  {#if sheet && !hasPrices}<p class="notice">{t('an.noPrices')}</p>{/if}
  <ol class="list" lang="en">
    {#each shown as n (n.id)}
      <li>
        <div class="head">
          <strong>{n.name}</strong>
          <span class="total" class:partial={!!n.totalEx && !n.complete} title={n.totalEx && !n.complete ? t('an.partial') : t('an.cost')}>{total(n)}</span>
        </div>
        <ul class="stats">
          {#each n.stats ?? [] as line, i (i)}<li>{line}</li>{/each}
        </ul>
        <AnointRecipe emotions={recipe(n)} {divineEx} />
      </li>
    {:else}
      {#if sheet}<li class="empty">{t('an.none')}</li>{/if}
    {/each}
  </ol>
  {#if sheet?.game}<p class="foot">{t('an.game', sheet.game)}</p>{/if}
</div>

<style>
  .anoint { min-height: 0; flex: 1; display: flex; flex-direction: column; padding: 8px 8px 0; }
  .bar { display: flex; gap: 6px; }
  .bar input { flex: 1; min-width: 0; padding: 7px; border: 1px solid var(--ui-line-strong,#46463d); background: var(--ui-sunk,#111311); color: var(--ui-gold-bright,#ccc6b2); font-size: 10px; }
  .sort { display: flex; flex: 0 0 auto; }
  .sort button { padding: 0 9px; border: 1px solid var(--ui-line-strong,#46463d); border-left-width: 0; background: var(--ui-surface,#171917); color: var(--ui-muted,#898d85); font-size: 9px; white-space: nowrap; }
  .sort button:first-child { border-left-width: 1px; }
  .sort button.on { color: var(--gold-bright); background: var(--ui-hover,#20221e); border-bottom-color: var(--gold); }
  .emotions { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 7px; }
  .emotions button { display: flex; align-items: center; gap: 4px; padding: 1px 6px 1px 2px; border: 1px solid var(--ui-line,#30322b); border-radius: 2px; background: var(--ui-surface,#191b17); font-size: 9.5px; line-height: 18px; white-space: nowrap; cursor: pointer; }
  .emotions button:hover { border-color: var(--ui-line-strong,#756847); }
  .emotions button.on { border-color: var(--gold); background: var(--ui-hover,#23251e); }
  .emotions img { width: 18px; height: 18px; object-fit: contain; }
  .emotions span { color: var(--ui-text-2,#b9b5a6); }
  .emotions b { color: var(--gold-bright); font-weight: 600; font-variant-numeric: tabular-nums; }
  .emotions b.none { color: var(--ui-muted,#777d76); }
  .meta { margin: 6px 0 4px; min-height: 12px; color: var(--ui-muted,#777d76); font-size: 9px; }
  .notice { margin: 0 0 6px; padding: 5px 7px; border: 1px solid var(--ui-line,#30322b); color: var(--ui-warn,#d9924a); font-size: 9.5px; }
  .list { min-height: 0; flex: 1; margin: 0; padding: 0 4px 0 0; overflow-y: auto; list-style: none; }
  .list > li { margin-bottom: 5px; padding: 6px 8px 7px; border: 1px solid var(--ui-line,#30322b); background: var(--ui-sunk,#11130f); }
  .list > li:hover { border-color: var(--ui-line-strong,#756847); }
  .list > li.empty { border: 0; background: none; color: var(--ui-muted,#777d76); font-size: 10px; }
  .head { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; }
  .head strong { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--ui-gold-bright,#ddd4b5); font-family: var(--serif); font-size: 11.5px; }
  .total { flex: 0 0 auto; color: var(--gold-bright); font-size: 11px; font-weight: 600; white-space: nowrap; font-variant-numeric: tabular-nums; }
  .total.partial { color: var(--ui-warn,#d9924a); cursor: help; }
  .stats { margin: 3px 0 6px; padding: 0; list-style: none; color: var(--ui-text,#aeb9d5); font-size: 9.5px; line-height: 1.35; }
  .foot { margin: 0; padding: 4px 0 5px; color: var(--ui-muted,#777d76); font-size: 8.5px; }
</style>
