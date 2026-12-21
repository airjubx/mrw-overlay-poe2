import test from 'node:test'
import assert from 'node:assert/strict'
import { indexAnoints, searchAnoints } from '../src/lib/anointSearch.ts'

const fold = (text) => text.toLowerCase().replace(/['’]/g, '').replace(/-/g, ' ')

const list = [
  { id: 1, name: 'Critical Overload', stats: ['20% increased Critical Hit Chance'], recipe: ['Ire', 'Guilt', 'Greed'], totalEx: 6, complete: true },
  { id: 2, name: 'Overload', stats: ['30% increased Lightning Damage'], recipe: ['Envy', 'Ire', 'Ire'], totalEx: 10, complete: true },
  { id: 3, name: 'Pure Power', stats: ['2% increased maximum Energy Shield per 10 Strength', 'Critical Hits ignore Resistances'], recipe: ['Isolation', 'Fear', 'Envy'], totalEx: 3000, complete: true },
  { id: 4, name: 'Strike True', stats: ['30% increased Accuracy Rating', '8% increased Attack Speed'], recipe: ['Fear', 'Fear', 'Ire'], totalEx: 2, complete: false },
  { id: 5, name: "Kaom's Presence", stats: ['+25 to Strength'], recipe: ['Greed', 'Greed', 'Greed'], totalEx: 9, complete: true },
]
const index = indexAnoints(list, fold)
const names = (query, sort = 'match', emotions = []) => searchAnoints(index, query, sort, emotions, fold).map((c) => c.name)

test('an empty search lists every passive by name', () => {
  assert.deepEqual(names(''), ['Critical Overload', "Kaom's Presence", 'Overload', 'Pure Power', 'Strike True'])
})

test('a name that is the text comes before names that start with it or hold it', () => {
  assert.deepEqual(names('overload'), ['Overload', 'Critical Overload'])
  assert.deepEqual(names('crit'), ['Critical Overload', 'Pure Power'])
})

test('every word must be found, in the name, the stats or the emotions', () => {
  assert.deepEqual(names('lightning damage'), ['Overload'])
  assert.deepEqual(names('damage lightning'), ['Overload'])
  assert.deepEqual(names('lightning chaos'), [])
  assert.deepEqual(names('isolation'), ['Pure Power'])
  assert.deepEqual(names('kaoms'), ["Kaom's Presence"])
})

test('a shorthand finds what it stands for, not its letters', () => {
  // "es" is in "increased" and "Resistances", "str" in "Strike True".
  assert.deepEqual(names('es'), ['Pure Power'])
  assert.deepEqual(names('str'), ["Kaom's Presence", 'Pure Power'])
  assert.deepEqual(names('as'), ['Strike True'])
})

test('chosen emotions keep the passives whose recipe takes all of them', () => {
  assert.deepEqual(names('', 'match', ['Ire']), ['Critical Overload', 'Overload', 'Strike True'])
  assert.deepEqual(names('', 'match', ['Ire', 'Fear']), ['Strike True'])
  assert.deepEqual(names('overload', 'match', ['Envy']), ['Overload'])
  assert.deepEqual(names('', 'match', ['Melancholy']), [])
})

test('by cost, a passive without a whole cost comes last either way', () => {
  assert.deepEqual(names('', 'cheap'), ['Critical Overload', "Kaom's Presence", 'Overload', 'Pure Power', 'Strike True'])
  assert.deepEqual(names('', 'dear'), ['Pure Power', 'Overload', "Kaom's Presence", 'Critical Overload', 'Strike True'])
})
