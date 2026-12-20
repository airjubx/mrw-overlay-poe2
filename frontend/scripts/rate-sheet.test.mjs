import test from 'node:test'
import assert from 'node:assert/strict'
import { inUnit, rateAmount, rateSentence } from '../src/lib/rateSheet.ts'

test('a value in exalted is told in chaos and divine by their rates', () => {
  const divineEx = 300
  const chaosEx = 15
  assert.equal(inUnit(divineEx, chaosEx), 20)
  assert.equal(inUnit(chaosEx, divineEx), 0.05)
  assert.equal(inUnit(1, divineEx), 1 / 300)
  assert.equal(inUnit(80, 0), 0)
  assert.equal(inUnit(0, 15), 0)
})

test('amounts keep the digits that matter at every size', () => {
  assert.equal(rateAmount(395904.56), '395,905')
  assert.equal(rateAmount(300.75), '301')
  assert.equal(rateAmount(20.43), '20.4')
  assert.equal(rateAmount(14.0), '14')
  assert.equal(rateAmount(4.0945), '4.09')
  assert.equal(rateAmount(1), '1')
  assert.equal(rateAmount(0.0679), '0.068')
  assert.equal(rateAmount(0.003325), '0.0033')
  assert.equal(rateAmount(0.00006), '<0.001')
  assert.equal(rateAmount(0), '0')
  assert.equal(rateAmount(NaN), '0')
})

test('the sentence names the dearer currency first', () => {
  assert.equal(rateSentence('Divine Orb', 'Chaos Orb', 20.43), '1 Divine Orb = 20.4 Chaos Orb')
  assert.equal(rateSentence('Chaos Orb', 'Divine Orb', 1 / 20.43), '1 Divine Orb = 20.4 Chaos Orb')
  assert.equal(rateSentence('Scroll of Wisdom', 'Divine Orb', 0.0000615), '1 Divine Orb = 16,260 Scroll of Wisdom')
  assert.equal(rateSentence('Chaos Orb', 'Divine Orb', 0), '')
})
