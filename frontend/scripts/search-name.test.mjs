import test from 'node:test'
import assert from 'node:assert/strict'
import { searchParts, savedDetail } from '../src/lib/searchName.ts'

const stats = { life: '# to maximum Life', cold: '#% to Cold Resistance', fire: 'Adds # to # Fire Damage', speed: '#% increased Attack Speed' }
const names = {
  filter: (_group, id) => ({ ilvl: 'Item Level', account: 'Seller Account' })[id] ?? '',
  option: (_group, _id, option) => ({ 'accessory.ring': 'Ring' })[option] ?? '',
  stat: (id) => stats[id] ?? '',
}
const ring = { group: 'type_filters', id: 'category', option: 'accessory.ring' }
const rare = { group: 'type_filters', id: 'rarity', option: 'rare' }
const ilvl = { group: 'type_filters', id: 'ilvl', min: 80 }
const query = (filters, ids = []) => ({ name: '', baseType: '', filters, stats: null, groups: [{ type: 'and', stats: ids.map((id) => ({ id })) }] })

test('a search by type is named after its category', () => {
  assert.deepEqual(searchParts(query([rare, ilvl, ring], ['life', 'cold']), names), ['Ring', 'maximum Life', 'Cold Resistance', 'Item Level'])
})

test('without a category the first stat names it, then a filter', () => {
  assert.equal(searchParts(query([rare, ilvl], ['speed']), names)[0], 'increased Attack Speed')
  assert.equal(searchParts(query([], ['fire']), names)[0], 'Adds # to # Fire Damage')
  assert.equal(searchParts(query([rare, ilvl]), names)[0], 'Item Level')
  assert.deepEqual(searchParts(query([rare]), names), [])
})

test('disabled stats, unknown ids and repeats are left out', () => {
  const groups = [{ type: 'and', stats: [{ id: 'life', disabled: true }, { id: 'gone' }, { id: 'cold' }] }, { type: 'count', stats: [{ id: 'cold' }] }]
  assert.deepEqual(searchParts({ filters: null, stats: null, groups }, names), ['Cold Resistance'])
  assert.deepEqual(searchParts({ filters: null, groups: null, stats: [{ id: 'life' }] }, names), ['maximum Life'])
})

test('the line under a save shows the item, or what the name leaves out', () => {
  assert.equal(savedDetail('My belt', { ...query([]), name: 'Mageblood', baseType: 'Utility Belt' }, names), 'Mageblood')
  assert.equal(savedDetail('Ring 2', query([ring], ['life']), names), 'maximum Life')
  assert.equal(savedDetail('For my witch', query([ring], ['life']), names), 'Ring \u00b7 maximum Life')
  assert.equal(savedDetail('Ring', query([ring]), names), 'Ring')
})
