// Modifier pools that come with the craft data (craft-rules.json, "pools"),
// so that a pool the game adds needs no new code: its modifiers, the pages
// they belong to, its name and its note are all data.
//
//   "pools": { "<id>": {
//     "label": { "en": "…", "tr": "…" },   shown in the pool list
//     "hint":  { "en": "…" },               shown under it
//     "tierLabel": "…",                     optional: shown where the tier stands
//     "rows": [ { "id", "pages", "affix", "name", "level", "tier",
//                 "families", "text", "ranges", "tags"? } ] } }
//
// No currency rolls such a pool. Its modifiers are read from a copied item
// and can be added by hand, like any listed modifier. The first one is
// Breach's genesis tree: a ring or belt born there carries caster or minion
// modifiers its class cannot roll by itself.

const builtIn = new Set(['normal', 'desecrated', 'essence', 'perfect_essence', 'liquid', 'corrupted', 'bloodmark', 'forgemark']);
const sides = ['Prefix', 'Suffix'];
const usable = row => row && Array.isArray(row.pages) && sides.includes(row.affix) && typeof row.text === 'string' &&
  Array.isArray(row.ranges) && Array.isArray(row.families) && row.families.length > 0;

/** The ids of the pools the data defines, leaving out a name the craft keeps for itself. */
export const dataPoolIds = pools => Object.keys(pools || {}).filter(id => !builtIn.has(id) && Array.isArray(pools[id]?.rows));

/** A pool's modifiers on one data page, as rows like the page's own. */
export function poolRows(page, id, pool) {
  return pool.rows.filter(row => usable(row) && row.pages.includes(page)).map(row => ({
    source_id: `${id}:${row.id}`, pool: id, affix: row.affix, name: row.name || '', families: row.families,
    tier: Number.isFinite(row.tier) ? row.tier : 1, required_ilvl: Number.isFinite(row.level) ? row.level : 1, weight: 0,
    text: row.text, ranges: row.ranges, tags: row.tags || [], spawn_tags: [], extra: true,
    ...(row.tierLabel || pool.tierLabel ? { tierLabel: row.tierLabel || pool.tierLabel } : {}),
  }));
}

/** The page with every data pool's rows added; a pool the page has rows of already is left alone. */
export function withPools(dataset, pools) {
  if (dataset.mods.some(m => m.extra)) return dataset;
  const own = new Set(dataset.mods.map(m => m.pool));
  for (const id of dataPoolIds(pools)) if (!own.has(id)) dataset.mods.push(...poolRows(dataset.page, id, pools[id]));
  return dataset;
}

/** A pool's label or hint in a language, in English when it has none. */
export function poolText(pool, field, lang) {
  const value = pool?.[field];
  return typeof value === 'string' ? value : value?.[lang] || value?.en || '';
}
