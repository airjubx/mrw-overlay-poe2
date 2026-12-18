import type { EvaluateRequest } from '../../bindings/poe2filter/internal/trade/models'

type SearchIdentity = { name: string; baseType: string; rarity: string }

// The untouched backend draft has no status. A transferred request does,
// and its empty name/base/rarity fields are deliberate search choices.
export function marketItemFromDraft<T extends SearchIdentity>(item: T, draft?: EvaluateRequest): T {
  if (!draft?.status) return item
  return { ...item, name: draft.name, baseType: draft.baseType, rarity: draft.rarity }
}

// rollNote marks a stat the searched base does not roll (rank -1): 'never'
// when no unique can be among the results, 'unique' when the search is of any
// rarity and the base has a unique, which may carry what the base cannot roll.
export function rollNote(rank: number, rarity: string, baseHasUnique: boolean): '' | 'never' | 'unique' {
  if (rank >= 0) return ''
  return rarity === '' && baseHasUnique ? 'unique' : 'never'
}

// Clearing the item box removes only its identity, preserving stats/category.
export function editMarketIdentity<T extends SearchIdentity>(item: T, query: string): T {
  return query.trim() ? item : { ...item, name: '', baseType: '' }
}
