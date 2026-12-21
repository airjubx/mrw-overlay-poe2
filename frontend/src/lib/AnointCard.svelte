<script lang="ts">
  import type { AnointQuote } from '../../bindings/poe2filter/internal/app/models'
  import AnointRecipe from './AnointRecipe.svelte'
  import { money } from './format'
  import { t } from './i18n.svelte'

  // Under a price-checked amulet with an anoint: what the passive does and
  // what its three emotions cost now.
  let { anoint }: { anoint: AnointQuote } = $props()

  const priced = $derived((anoint.emotions ?? []).some((e) => e.found))
  const total = $derived(priced ? (anoint.complete ? '' : '≥ ') + money(anoint.totalEx, anoint.divineEx) : t('an.unpriced'))
</script>

<section class="anoint-card">
  <div class="head">
    <span><small>{t('an.card')}</small> <strong lang="en">{anoint.name}</strong></span>
    <span class="total" class:partial={priced && !anoint.complete} title={priced && !anoint.complete ? t('an.partial') : t('an.cost')}>{total}</span>
  </div>
  <ul class="stats">
    {#each anoint.stats ?? [] as line, i (i)}<li>{line}</li>{/each}
  </ul>
  <AnointRecipe emotions={anoint.emotions ?? []} divineEx={anoint.divineEx} />
</section>

<style>
  .anoint-card { margin: 6px 0; padding: 6px 8px; border: 1px solid var(--ui-line,#30322b); border-left: 3px solid var(--gold-dim,#8c7b50); background: var(--ui-sunk,#11130f); }
  .head { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; }
  .head small { color: var(--ui-muted,#777d76); font-size: 9px; }
  .head strong { color: var(--ui-gold-bright,#ddd4b5); font-family: var(--serif); font-size: 11px; }
  .total { flex: 0 0 auto; color: var(--gold-bright); font-size: 10.5px; font-weight: 600; white-space: nowrap; font-variant-numeric: tabular-nums; }
  .total.partial { color: var(--ui-warn,#d9924a); cursor: help; }
  .stats { margin: 3px 0 6px; padding: 0; list-style: none; color: var(--ui-text,#aeb9d5); font-size: 9.5px; line-height: 1.35; }
</style>
