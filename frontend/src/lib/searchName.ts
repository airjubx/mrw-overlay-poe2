import type { EvaluateRequest } from '../../bindings/poe2filter/internal/trade/models'

type Query = Pick<EvaluateRequest, 'filters' | 'groups' | 'stats'>

// QueryNames looks up the trade site's wording; '' when the lists lack it.
export type QueryNames = {
  filter: (group: string, id: string) => string
  option: (group: string, id: string, option: string) => string
  stat: (id: string) => string
}

// "+#% to Cold Resistance" reads better as "Cold Resistance" in a list; a
// line with a second number ("Adds # to # Fire Damage") keeps its wording.
function shortStat(text: string): string {
  return text.replace(/^[+-]?#%?\s+(?:to\s+)?/, '').trim()
}

// searchParts describes a search that names no item: its category, then its
// stats, then its other filters. Rarity says too little to count.
export function searchParts(query: Query, names: QueryNames): string[] {
  const category: string[] = []
  const others: string[] = []
  for (const filter of query.filters ?? []) {
    if (filter.group === 'type_filters' && filter.id === 'rarity') continue
    if (filter.group === 'type_filters' && filter.id === 'category') category.push(names.option(filter.group, filter.id, filter.option ?? ''))
    else others.push(names.filter(filter.group, filter.id))
  }
  const stats = query.groups?.length ? query.groups.flatMap((group) => group.stats ?? []) : query.stats ?? []
  const texts = stats.filter((stat) => !stat.disabled).map((stat) => shortStat(names.stat(stat.id)))
  return [...new Set([...category, ...texts, ...others].filter(Boolean))]
}

// savedDetail is the small line under a save's name: its item, or what it
// searches for, without repeating what the name already starts with.
export function savedDetail(name: string, query: Query & { name: string; baseType: string }, names: QueryNames): string {
  if (query.name || query.baseType) return query.name || query.baseType
  const parts = searchParts(query, names)
  return (parts.length > 1 && name.startsWith(parts[0]) ? parts.slice(1) : parts).join(' \u00b7 ')
}
