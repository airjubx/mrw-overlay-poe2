import type { Catalog, Item, ItemEntry } from '../../bindings/poe2filter/internal/overlay/models'

/** An unidentified unique shows only its base: which unique it is has to be told. */
export function needsUniqueSelection(value: Item): boolean {
  return value.unidentified && value.rarity === 'unique' && !value.name
}

/** The uniques the trade catalogue has on a base, each name once. */
export function uniquesOnBase(catalog: Catalog | null, baseType: string): ItemEntry[] {
  const seen = new Set<string>()
  return (catalog?.items ?? []).flatMap((group) => group.entries ?? []).filter((entry) => {
    if (!entry.name || entry.type !== baseType || seen.has(entry.name)) return false
    seen.add(entry.name)
    return true
  })
}

/** The unique an unidentified item must be: its base has one unique only. */
export function onlyUnique(catalog: Catalog | null, value: Item): ItemEntry | null {
  if (!needsUniqueSelection(value)) return null
  const found = uniquesOnBase(catalog, value.baseType)
  return found.length === 1 ? found[0] : null
}
