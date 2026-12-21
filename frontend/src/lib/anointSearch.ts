import type { Cost } from '../../bindings/poe2filter/internal/anoint/models'

// The anoint lookup's search: which passives a typed text finds, and in what
// order. Every typed word must appear in the passive's name, in one of its
// stat lines or among its three emotions, in any order.

export type AnointSort = 'match' | 'cheap' | 'dear'

// Shorthands as players type them, each standing for the words the stat
// lines use. A shorthand finds only what it stands for: taken as letters,
// "es" is in "increased" and "str" in "Strike".
const shorthand: Record<string, string> = {
  es: 'energy shield',
  ms: 'movement speed',
  as: 'attack speed',
  cs: 'cast speed',
  crit: 'critical',
  aoe: 'area of effect',
  dot: 'damage over time',
  res: 'resistance',
  ele: 'elemental',
  phys: 'physical',
  proj: 'projectile',
  regen: 'regenerat',
  cdr: 'cooldown recovery',
  hp: 'life',
  str: 'strength',
  dex: 'dexterity',
  int: 'intelligence',
}

// A passive ready to be searched: its name and its whole text, case folded.
export interface AnointEntry {
  cost: Cost
  name: string
  text: string
}

// fold is the app's case folding (wordMatch.ts), handed in so this file
// stands on its own.
export function indexAnoints(list: Cost[], fold: (text: string) => string): AnointEntry[] {
  return list.map((cost) => {
    const name = fold(cost.name)
    return { cost, name, text: [name, ...(cost.stats ?? []).map(fold), ...(cost.recipe ?? []).map(fold)].join('\n') }
  })
}

// How well a passive answers the typed text; 0 when it does not.
function rank(entry: AnointEntry, query: string, needles: string[]): number {
  if (!needles.every((needle) => entry.text.includes(needle))) return 0
  if (entry.name === query) return 4
  if (entry.name.startsWith(query)) return 3
  if (needles.every((needle) => entry.name.includes(needle))) return 2
  return 1
}

// searchAnoints returns the passives the text finds that take every emotion
// of `emotions` (recipe keys; none means any recipe).
//
// 'match' puts a name that is the text first, then names starting with it,
// names holding every word, and last the passives found by their stats or
// emotions; equals by name. 'cheap' and 'dear' order by cost; a passive whose
// cost is not whole (an emotion without a price) comes after those with one
// either way, its figure being only the least it costs.
export function searchAnoints(index: AnointEntry[], query: string, sort: AnointSort, emotions: string[], fold: (text: string) => string): Cost[] {
  const folded = fold(query).trim().replace(/\s+/g, ' ')
  const needles = folded.split(' ').filter(Boolean).map((word) => shorthand[word] ?? word)
  const hits: { entry: AnointEntry; rank: number }[] = []
  for (const entry of index) {
    const recipe = entry.cost.recipe ?? []
    if (!emotions.every((key) => recipe.includes(key))) continue
    const r = needles.length ? rank(entry, folded, needles) : 1
    if (r > 0) hits.push({ entry, rank: r })
  }
  const byName = (a: AnointEntry, b: AnointEntry) => (a.name < b.name ? -1 : a.name > b.name ? 1 : a.cost.id - b.cost.id)
  if (sort === 'match') {
    hits.sort((a, b) => b.rank - a.rank || byName(a.entry, b.entry))
  } else {
    const dir = sort === 'cheap' ? 1 : -1
    hits.sort((a, b) => {
      const ca = a.entry.cost
      const cb = b.entry.cost
      if (ca.complete !== cb.complete) return ca.complete ? -1 : 1
      return dir * (ca.totalEx - cb.totalEx) || byName(a.entry, b.entry)
    })
  }
  return hits.map((hit) => hit.entry.cost)
}
