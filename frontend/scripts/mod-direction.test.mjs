import test from 'node:test'
import assert from 'node:assert/strict'
import { moreIsBetter } from '../src/lib/modDirection.ts'

test('a reduction of something the player wants is a drawback', () => {
  for (const line of [
    '54(70-60)% less Life Flask Recovery',
    '10% reduced Movement Speed',
    '20% reduced maximum Life',
    '15% reduced Rarity of Items found',
    '30% reduced Mana Cost Efficiency',
    '25% less Spell Damage with Spells that cost Life',
    '12% reduced effect of Arcane Surge on you',
    '20% reduced Reservation Efficiency of Herald Skills',
  ]) assert.equal(moreIsBetter(line), false, line)
})

test('a reduction of a burden helps', () => {
  for (const line of [
    '20(15-25)% reduced Attribute Requirements',
    'Deferring Favours at Ritual Altars in Map costs 29(30-20)% reduced Tribute',
    '18% reduced Charges per use',
    '12% reduced Mana Cost of Skills',
    '10% reduced Damage taken',
    'Take 8% less Damage from Hits',
    '30% reduced Slowing Potency of Debuffs on You',
    '40% reduced Duration of Curses on you',
    '25% reduced Poison Duration on you',
    '35% reduced duration of Ailments on you',
    'Hits have 20% reduced Critical Hit Chance against you',
    '15% reduced Movement Speed Penalty from using Skills while moving',
  ]) assert.equal(moreIsBetter(line), true, line)
})

test('raising goes the other way round', () => {
  assert.equal(moreIsBetter('40% increased Spell Damage'), true)
  assert.equal(moreIsBetter('25% more Life Flask Recovery'), true)
  assert.equal(moreIsBetter('20% increased Attribute Requirements'), false)
  assert.equal(moreIsBetter('15% increased Damage taken'), false)
  assert.equal(moreIsBetter('Enemies you Curse take 8% increased Damage'), true)
  assert.equal(moreIsBetter('+37% to Cold Resistance'), true)
})
