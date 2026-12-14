<script module lang="ts">
  import type { BuildComparison } from '../../bindings/poe2filter/internal/app/models'

  // Results by build revision and item text: the same item opened again
  // in any card of this window is not worked out again.
  const cache = new Map<string, BuildComparison>()
</script>

<script lang="ts">
  // "Effect on the build": a button at the bottom corner of an item card and,
  // when pressed, what the item would change in the player's build, slot by
  // slot (Path of Building's own numbers). Hidden while no build is loaded.
  import { AppService } from '../../bindings/poe2filter/internal/app'
  import type { SlotComparison, View } from '../../bindings/poe2filter/internal/pob/models'
  import type { EvaluatedItem } from '../../bindings/poe2filter/internal/trade/models'
  import { t } from './i18n.svelte'
  import { build, followBuildStatus } from './buildStatus.svelte'
  import { chipsFor, fmtNum, pctText, unmetOf } from './buildFormat'

  let {
    text = '',
    listing = undefined,
    id = '',
    onequip = undefined,
  }: {
    // The item as the game copies it (Ctrl+C), in any game language…
    text?: string
    // …or a trade listing (written out as the game's text on the Go side),
    // with its id for the cache.
    listing?: EvaluatedItem
    id?: string
    // Given where the item may be put into the build (the Alt+B window).
    onequip?: (view: View) => void
  } = $props()
  followBuildStatus()

  let open = $state(false)
  let busy = $state(false)
  let result = $state<BuildComparison | null>(null)
  let error = $state('')
  let detail = $state<Record<number, boolean>>({})
  let equipping = $state(false)

  // Only a change of revision counts: status events also come while the
  // engine wakes, and must not close an open panel.
  const rev = $derived(build.status?.rev ?? 0)
  const key = () => `${rev}\n${id || text}`
  const message = (e: unknown) => (e instanceof Error ? e.message : String(e)).replace(/^RuntimeError:\s*/i, '')

  // Another item, or a changed build: earlier results no longer hold.
  $effect(() => {
    void text
    void id
    void rev
    open = false
    result = null
    error = ''
    detail = {}
  })

  async function toggle() {
    if (open) {
      open = false
      return
    }
    open = true
    if (result || busy) return
    const k = key()
    const cached = cache.get(k)
    if (cached) {
      result = cached
      return
    }
    busy = true
    error = ''
    try {
      const r = listing ? await AppService.CompareListingWithBuild(listing) : await AppService.CompareWithBuild(text)
      if (r && k === key()) {
        cache.set(k, r)
        result = r
      }
    } catch (e) {
      if (k === key()) error = message(e)
    }
    busy = false
  }

  async function equip(slot: string) {
    if (!onequip) return
    equipping = true
    try {
      const v = await AppService.EquipInBuild(text, slot)
      if (v) onequip(v)
    } catch (e) {
      error = message(e)
    }
    equipping = false
  }

  const replacingText = (s: SlotComparison) => (s.replacing ? t('build.replacing', s.replacing.name ?? '') : t('build.emptySlot'))

  let comparison = $derived(result?.comparison ?? null)
  let unmet = $derived(unmetOf(comparison?.item))
  let unsupported = $derived((comparison?.item.lines ?? []).filter((l) => l.unsupported).map((l) => l.text))
</script>

{#if build.status?.hasBuild}
  <div class="bi">
    <div class="bi-foot">
      <button type="button" class="bi-btn" class:on={open} disabled={busy} onclick={toggle}>{busy ? t('build.computing') : t('build.impact')}</button>
    </div>
    {#if open && !busy}
      <div class="bi-panel">
        {#if error}
          <p class="bi-warn">{error}</p>
        {:else if comparison}
          {#if !comparison.slots?.length}<p class="bi-note">{t('build.noSlot')}</p>{/if}
          {#each comparison.slots ?? [] as s, i (i)}
            {@const rows = s.diff.player ?? []}
            {@const chips = chipsFor(rows, t('build.damage'))}
            <!-- The slot and its short line; what it replaces on a line of its own, cut short when long. -->
            <div class="bi-slot">
              <div class="bi-slot-head">
                <span class="bi-label" lang="en">{s.otherSet ? t('build.otherSet', s.label) : s.label}</span>
                <span class="bi-chips">
                  {#each chips as ch, j (j)}<span class="bi-chip" class:good={ch.good} class:bad={!ch.good} lang="en">{ch.text}</span>{/each}
                  {#if !chips.length}<span class="bi-chip flat">{rows.length ? t('build.small') : t('build.none')}</span>{/if}
                </span>
                {#if rows.length || s.diff.minion?.length || onequip}
                  <button type="button" class="bi-link" onclick={() => (detail[i] = !detail[i])}>{t('build.details')}</button>
                {/if}
              </div>
              <small class="bi-replacing" title={replacingText(s)}>{replacingText(s)}</small>
            </div>
            {#if detail[i]}
              <div class="bi-detail">
                {#each [{ list: rows, title: '' }, { list: s.diff.minion ?? [], title: t('build.minion') }] as part, p (p)}
                  {#if part.list.length}
                    {#if part.title}<p class="bi-note">{part.title}</p>{/if}
                    <!-- One row per value: name, before → after, change. A narrow card puts
                         before → after under the name (see the container query below). -->
                    <div class="bi-rows">
                      {#each part.list as r, k (k)}
                        <div class="bi-row">
                          <span class="bi-name" lang="en">{r.label}</span>
                          <span class="bi-ba">{fmtNum(r.before, r.fmt, r.pc)} → {fmtNum(r.after, r.fmt, r.pc)}</span>
                          <span class="bi-diff" class:good={r.good} class:bad={!r.good}>{fmtNum(r.diff, r.fmt, r.pc, true)}{r.pct != null ? ` · ${pctText(r.pct)}` : ''}</span>
                        </div>
                      {/each}
                    </div>
                  {/if}
                {/each}
                {#if onequip && s.slot !== 'Flask' && s.slot !== 'Charm'}
                  <button type="button" class="bi-btn ghost" disabled={equipping} onclick={() => equip(s.slot)}>{t('build.equip')}</button>
                {/if}
              </div>
            {/if}
          {/each}
          {#if unmet.length}<p class="bi-warn">{t('build.unmet', unmet.join(', '))}</p>{/if}
          {#if unsupported.length}<p class="bi-warn">{t('build.unsupported', unsupported.join(' · '))}</p>{/if}
          {#if result?.translated}<p class="bi-note">{t('build.translated')}</p>{/if}
          <!-- the numbers are Path of Building's own (its credit and licence are in the build window) -->
          <p class="bi-note"><span lang="en">Path of Building</span> · {t('build.ms', comparison.ms)}</p>
        {/if}
      </div>
    {/if}
  </div>
{/if}

<style>
  .bi {
    font-size: 12px;
    text-align: left; /* a listing's preview centres its text */
  }
  .bi-foot {
    display: flex;
    justify-content: flex-end;
    padding: 4px 8px 6px;
  }
  .bi-btn {
    height: 24px;
    padding: 0 10px;
    border: 1px solid var(--gold-dim);
    border-radius: var(--radius-sm);
    background: var(--surface-3);
    color: var(--gold-bright);
    font-size: 12px;
    white-space: nowrap;
  }
  .bi-btn.on {
    border-color: var(--gold);
  }
  .bi-btn.ghost {
    margin-top: 6px;
    background: transparent;
    color: var(--text);
    border-color: var(--line-strong);
  }
  .bi-btn:disabled {
    opacity: 0.6;
    cursor: default;
  }
  .bi-panel {
    border-top: 1px solid var(--line-strong);
    padding: 6px 10px 8px;
    background: var(--surface);
    user-select: text;
    container-type: inline-size; /* the rows follow the card's width, not the window's */
  }
  .bi-slot {
    padding: 3px 0;
  }
  .bi-slot-head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 3px 8px;
  }
  .bi-label {
    font-weight: 700;
    color: var(--text);
  }
  .bi-replacing {
    display: block;
    margin-top: 1px;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .bi-replacing,
  .bi-note {
    color: var(--muted);
  }
  .bi-note,
  .bi-warn {
    margin: 4px 0 0;
  }
  .bi-warn {
    color: var(--warn);
  }
  .bi-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }
  .bi-chip {
    padding: 0 7px;
    border: 1px solid var(--line-strong);
    border-radius: 9px;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }
  .bi-chip.good,
  .bi-diff.good {
    color: var(--ok);
  }
  .bi-chip.good {
    border-color: color-mix(in srgb, var(--ok) 50%, transparent);
  }
  .bi-chip.bad,
  .bi-diff.bad {
    color: var(--bad);
  }
  .bi-chip.bad {
    border-color: color-mix(in srgb, var(--bad) 50%, transparent);
  }
  .bi-chip.flat {
    color: var(--muted);
  }
  .bi-link {
    border: 0;
    padding: 0;
    background: none;
    color: var(--gold);
  }
  .bi-link:hover {
    color: var(--gold-bright);
  }
  .bi-detail {
    padding: 0 0 4px;
  }
  /* narrow card: name and change on one line, before → after under them */
  .bi-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas: 'name diff' 'ba ba';
    column-gap: 8px;
    padding: 3px 2px;
    border-bottom: 1px solid var(--line);
  }
  .bi-name {
    grid-area: name;
    overflow-wrap: anywhere;
  }
  .bi-ba {
    grid-area: ba;
    color: var(--muted);
    font-size: 11px;
    font-variant-numeric: tabular-nums;
  }
  .bi-diff {
    grid-area: diff;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  /* wide card: one line per value, three columns */
  @container (min-width: 460px) {
    .bi-row {
      grid-template-columns: minmax(0, 1fr) auto auto;
      grid-template-areas: 'name ba diff';
      column-gap: 14px;
      align-items: baseline;
    }
    .bi-ba {
      font-size: 12px;
      white-space: nowrap;
    }
    .bi-diff {
      white-space: nowrap;
    }
  }
</style>
