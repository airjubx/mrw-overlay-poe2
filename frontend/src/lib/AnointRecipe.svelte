<script lang="ts">
  import type { EmotionPrice } from '../../bindings/poe2filter/internal/anoint/models'
  import { money } from './format'
  import { t } from './i18n.svelte'

  // The three emotions of an anoint, in the order the bench takes them, each
  // with its price.
  let { emotions, divineEx }: { emotions: EmotionPrice[]; divineEx: number } = $props()
</script>

<ol class="recipe">
  {#each emotions as e, i (i)}
    <li title={e.item}>
      {#if e.image}<img src={e.image} alt="" />{:else}<i></i>{/if}
      <span>{e.key}</span>
      <b class:none={!e.found}>{e.found ? money(e.valueEx, divineEx) : t('an.unpriced')}</b>
    </li>
  {/each}
</ol>

<style>
  .recipe { display: flex; flex-wrap: wrap; gap: 4px 6px; margin: 0; padding: 0; list-style: none; }
  li { display: flex; align-items: center; gap: 4px; padding: 1px 6px 1px 2px; border: 1px solid var(--ui-line,#30322b); border-radius: 2px; background: var(--ui-surface,#191b17); font-size: 9.5px; line-height: 18px; white-space: nowrap; }
  img, i { flex: 0 0 18px; width: 18px; height: 18px; object-fit: contain; }
  span { color: var(--ui-text-2,#b9b5a6); }
  b { color: var(--gold-bright); font-weight: 600; font-variant-numeric: tabular-nums; }
  b.none { color: var(--ui-muted,#777d76); font-weight: 400; }
</style>
