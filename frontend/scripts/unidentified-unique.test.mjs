import test from 'node:test'
import assert from 'node:assert/strict'
import { needsUniqueSelection, onlyUnique, uniquesOnBase } from '../src/lib/unidentifiedUnique.ts'

const catalog = { items: [
  { id: 'weapon', label: 'Weapons', entries: [
    { type: 'Forked Spear' },
    { name: 'Tangletongue', type: 'Forked Spear' },
    { name: 'Tangletongue', type: 'Forked Spear' },
    { name: 'Splinter of Loratta', type: 'Hardwood Spear' },
    { name: 'Daevata\'s Wind', type: 'War Spear' },
    { name: 'Chainsting', type: 'War Spear' },
  ] },
  { id: 'accessory', label: 'Accessories' },
] }
const item = (over) => ({ name: '', baseType: 'Forked Spear', rarity: 'unique', unidentified: true, ...over })

test('an unidentified unique without a name has to be told', () => {
  assert.equal(needsUniqueSelection(item()), true)
  assert.equal(needsUniqueSelection(item({ name: 'Tangletongue' })), false)
  assert.equal(needsUniqueSelection(item({ unidentified: false })), false)
  assert.equal(needsUniqueSelection(item({ rarity: 'rare' })), false)
})

test('the uniques on a base, each name once, the bare base left out', () => {
  assert.deepEqual(uniquesOnBase(catalog, 'Forked Spear').map((e) => e.name), ['Tangletongue'])
  assert.deepEqual(uniquesOnBase(catalog, 'War Spear').map((e) => e.name), ["Daevata's Wind", 'Chainsting'])
  assert.deepEqual(uniquesOnBase(catalog, 'Barbed Spear'), [])
  assert.deepEqual(uniquesOnBase(null, 'Forked Spear'), [])
})

test('a base with one unique answers the question itself', () => {
  assert.equal(onlyUnique(catalog, item())?.name, 'Tangletongue')
  // Two uniques share the base: the player picks.
  assert.equal(onlyUnique(catalog, item({ baseType: 'War Spear' })), null)
  // None in the catalogue, or no catalogue yet.
  assert.equal(onlyUnique(catalog, item({ baseType: 'Barbed Spear' })), null)
  assert.equal(onlyUnique(null, item()), null)
  // Nothing to settle on an identified item.
  assert.equal(onlyUnique(catalog, item({ name: 'Tangletongue', unidentified: false })), null)
})
