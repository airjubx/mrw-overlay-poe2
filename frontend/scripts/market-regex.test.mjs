import { test } from 'node:test'
import assert from 'node:assert/strict'
import { boundedModifierPattern, buildMarketRegex, integerRange, modifierPattern } from '../src/lib/marketRegex.ts'

const texts = ['#% increased Pack Size in Map', '#% increased chance for Desecrated Currency from Abysses in Map',
  'Monsters have #% increased Effectiveness', 'Map has #% increased number of Rare Monsters', 'Map contains an additional Abyss']
const rivals = ['#% reduced Pack Size in Map', 'Breaches in Map have #% increased Pack Size',
  'Abyssal Monsters have #% increased Effectiveness for each closed Pit, up to 100%', 'Map contains an additional Shrine']
const catalogue = [...texts, ...rivals]
const choices = texts.map((text, i) => ({ selected: true, mod: { text, key: String(i), statId: 'explicit.' + i, type: 'explicit' } }))
const input = { choices, groups: [{ type: 'and', choiceKeys: choices.map(c => c.mod.key) }], filters: [], catalogue }
function matches(query, lines) {
  return [...query.matchAll(/"([^"]+)"/g)].every(([,pattern]) => {
    const negative = pattern.startsWith('!')
    const found = lines.some(line => new RegExp(negative ? pattern.slice(1) : pattern, 'i').test(line))
    return negative ? !found : found
  })
}
const tablet = ['5% increased Pack Size in Map', '21% increased chance for Desecrated Currency from Abysses in Map',
  'Monsters have 14% increased Effectiveness', 'Map has 31% increased number of Rare Monsters', 'Map contains an additional Abyss']

test('tablet all requires every selected modifier; any accepts each one independently', () => {
  const all = buildMarketRegex({ ...input, mode: 'all' }), any = buildMarketRegex({ ...input, mode: 'any' })
  assert.equal(all.error, ''); assert.equal(any.error, '')
  assert.ok(matches(all.text, tablet)); assert.ok(matches(any.text, tablet))
  for (let i = 0; i < tablet.length; i++) {
    assert.ok(!matches(all.text, tablet.filter((_, j) => i !== j)))
    assert.ok(matches(any.text, [tablet[i]]))
  }
  for (const other of rivals) assert.ok(!matches(any.text, [other.replaceAll('#', '5')]))
})

test('affix minimum applies in all and any; unchecked and removed rows stay out', () => {
  for (const mode of ['all', 'any']) {
    const result = buildMarketRegex({ ...input, choices: [{ ...choices[0], min: 25 }, { ...choices[1], selected: false },
      { ...choices[2], mod: { ...choices[2].mod, key: 'removed' } }], mode })
    for (const n of [25, 26, 40, 99, 100, 125]) assert.ok(matches(result.text, [`${n}% increased Pack Size in Map`]), `${mode} ${n}`)
    for (const n of [1, 9, 19, 24]) assert.ok(!matches(result.text, [`${n}% increased Pack Size in Map`]), `${mode} ${n}`)
    assert.ok(!matches(result.text, ['30% reduced Pack Size in Map']))
    assert.equal(result.omitted.length, 0)
    assert.equal(result.ignoredAffixBounds, false)
    assert.equal([...result.text.matchAll(/"/g)].length, 2)
  }
})

test('affix minimum: each modifier keeps its own threshold in any mode', () => {
  const lifeCatalogue = ['+# to maximum Life', '+# to maximum Energy Shield', '#% increased Armour', '#% increased Armour and Evasion',
    'Breaches have #% increased Armour', 'Adds # to # Fire Damage']
  const mods = lifeCatalogue.slice(0, 3).map((text, i) => ({ selected: true, min: [85, 40, 30][i], mod: { text, key: 'm' + i, statId: 's' + i, type: 'explicit' } }))
  const base = { choices: mods, groups: [{ type: 'and', choiceKeys: mods.map(m => m.mod.key) }], filters: [], catalogue: lifeCatalogue }
  const any = buildMarketRegex({ ...base, mode: 'any' }), all = buildMarketRegex({ ...base, mode: 'all' })
  assert.equal(any.ignoredAffixBounds, false)
  for (const line of ['+85 to maximum Life', '+120 to maximum Life', '+40 to maximum Energy Shield', '30% increased Armour', '45% increased Armour'])
    assert.ok(matches(any.text, [line]), line)
  for (const line of ['+84 to maximum Life', '+39 to maximum Energy Shield', '29% increased Armour', '50% increased Armour and Evasion', 'Breaches have 50% increased Armour'])
    assert.ok(!matches(any.text, [line]), line)
  assert.ok(matches(all.text, ['+90 to maximum Life', '+41 to maximum Energy Shield', '31% increased Armour']))
  assert.ok(!matches(all.text, ['+80 to maximum Life', '+41 to maximum Energy Shield', '31% increased Armour']))
  const two = { selected: true, min: 10, mod: { text: 'Adds # to # Fire Damage', key: 'f', statId: 'f', type: 'explicit' } }
  const presence = buildMarketRegex({ ...base, choices: [two], groups: [{ type: 'and', choiceKeys: ['f'] }], mode: 'all' })
  assert.equal(presence.ignoredAffixBounds, true)
  assert.ok(matches(presence.text, ['Adds 1 to 2 Fire Damage']))
})

test('Area wording matches Map wording and regex metacharacters are escaped', () => {
  const pattern = modifierPattern('Area contains an additional Abyss', catalogue)
  for (const text of ['Map contains an additional Abyss', 'Area contains an additional Abyss']) assert.ok(new RegExp(pattern,'i').test(text))
  assert.ok(new RegExp(modifierPattern('Grants Skill: Fire (Greater)', []),'i').test('Grants Skill: Fire (Greater)'))
})

test('integer bounds are exact across tens and digit counts', () => {
  for (const [lo, hi] of [[0,9],[5,25],[21,45],[31,99],[95,105],[120,250],[0,9999]]) {
    const re = new RegExp('^' + integerRange(lo,hi) + '$')
    for (let n = 0; n <= Math.min(10000,hi+2); n++) assert.equal(re.test(String(n)), n >= lo && n <= hi, `${lo}-${hi}: ${n}`)
  }
  assert.equal(integerRange(50,30),null); assert.equal(integerRange(1.5,10),null)
})

test('waystone summary and corruption are required even in any mode, without rounding', () => {
  const result = buildMarketRegex({ ...input, mode: 'any', filters: [
    { group:'map_filters',id:'map_magic_monsters',min:35 }, { group:'map_filters',id:'map_rare_monsters',min:30,max:100 },
    { group:'misc_filters',id:'corrupted',option:'true' }] })
  const summaries = ['Monster Effectiveness: +35%', 'Monster Rarity: +30%', 'Corrupted', tablet[0]]
  assert.equal(result.error,''); assert.ok(matches(result.text,summaries))
  assert.ok(!matches(result.text,[...summaries.filter(s=>!s.includes('Effectiveness')), 'Monster Effectiveness: +34%']))
  assert.ok(!matches(result.text,summaries.filter(s=>s !== 'Corrupted')))
  assert.ok(!matches(result.text,[...summaries.filter(s=>!s.includes('Rarity')), 'Monster Rarity: +101%']))
})

test('tablet uses minimum, negative mods and item title remain independent of any', () => {
  const uses = {selected:true,min:10,mod:{text:'# uses remaining (Tablets)',key:'uses',statId:'pseudo.uses',type:'pseudo'}}
  const result = buildMarketRegex({ ...input, choices: [choices[0],choices[4],uses], groups:[
    {type:'and',choiceKeys:['0','uses']},{type:'not',choiceKeys:['4']}], baseType:'Abyss Tablet', mode:'any' })
  assert.ok(matches(result.text,['Abyss Tablet', tablet[0], '10 uses remaining']))
  assert.ok(!matches(result.text,['Abyss Tablet', tablet[0], '6 uses remaining']))
  assert.ok(!matches(result.text,['Abyss Tablet',tablet[0],tablet[4],'10 uses remaining']))
  const noMinimum = buildMarketRegex({...input,choices:[{...uses,min:undefined}],groups:[{type:'and',choiceKeys:['uses']}],mode:'all'})
  assert.ok(matches(noMinimum.text,['8 uses remaining']))
})

test('unsupported pseudo and trade filters are reported; overlong output is not copyable', () => {
  const unsupported = {selected:true,mod:{text:'Total Resistance',key:'sum',statId:'pseudo.sum',type:'pseudo'}}
  const result=buildMarketRegex({...input,choices:[unsupported],groups:[{type:'and',choiceKeys:['sum']}],filters:[{group:'trade_filters',id:'price',min:1,label:'Price'}],mode:'all'})
  assert.equal(result.error,'empty'); assert.deepEqual(result.omitted,['Total Resistance','Price'])
  assert.equal(buildMarketRegex({...input,baseType:'a'.repeat(251),mode:'all'}).error,'long')
})

test('clearing numeric bounds removes the warning, including empty invalid/null values', () => {
  const choice = { ...choices[0], min: 10, max: 30 }
  const make = () => buildMarketRegex({ ...input, choices: [choice], mode: 'all' })
  assert.equal(make().ignoredAffixBounds, true)
  for (const blank of [undefined, null, NaN]) {
    choice.min = blank; choice.max = blank
    assert.equal(make().ignoredAffixBounds, false)
    assert.deepEqual(make().omitted, [])
  }
})

test('uses copied with an actual number keeps its threshold and has no omitted-affix warning', () => {
  const uses = { selected: true, min: 10, mod: { text: '6 uses remaining', key: 'uses', statId: 'explicit.uses', type: 'explicit' } }
  const result = buildMarketRegex({ ...input, choices: [uses], groups: [{ type: 'and', choiceKeys: ['uses'] }], mode: 'all' })
  assert.equal(result.ignoredAffixBounds, false)
  assert.deepEqual(result.omitted, [])
  assert.ok(matches(result.text, ['10 uses remaining']))
  assert.ok(!matches(result.text, ['6 uses remaining']))
})

test('bounded modifier minimum is exact for every value, with or without a range in brackets', () => {
  const cat = ['+# to maximum Life', 'Minions have +# to maximum Life', '+# to Level of all Projectile Skills', '+# to Level of all Spell Skills']
  for (const text of ['+# to maximum Life', '+# to Level of all Projectile Skills']) {
    for (const min of [0, 1, 5, 9, 10, 25, 85, 99, 100, 150]) {
      const re = new RegExp(boundedModifierPattern(text, cat, min), 'i')
      for (let n = 0; n <= 1200; n++) {
        const line = text.replace('#', String(n))
        assert.equal(re.test(line), n >= min, `${text} min ${min}: ${n}`)
        assert.equal(re.test(text.replace('#', `${n}(${n}-${n + 9})`)), n >= min, `${text} min ${min}: ${n} bracket`)
      }
      assert.ok(!re.test('Minions have +900 to maximum Life') || !text.includes('Life'))
      assert.ok(!re.test('+9 to Level of all Spell Skills'))
    }
  }
  assert.equal(boundedModifierPattern('Adds # to # Fire Damage', [], 5), null)
  assert.equal(boundedModifierPattern('+# to maximum Life', [], -5), null)
  assert.equal(boundedModifierPattern('+# to maximum Life', [], 1.5), null)
})

test('property minimum and range are exact for every value', () => {
  const lines = ['Monsters have #% increased Effectiveness', '#% increased Rarity of Items found in Map', 'Abyssal Monsters have #% increased Effectiveness for each closed Pit, up to 100%']
  const build = (id, min, max) => buildMarketRegex({ choices: [], groups: [], filters: [{ group: 'map_filters', id, min, max }], catalogue: lines, mode: 'all' }).text
  for (const [id, label, sign, unit] of [['map_rare_monsters', 'Monster Rarity', '+', '%'], ['map_magic_monsters', 'Monster Effectiveness', '+', '%'],
    ['quality', 'Quality', '+', '%'], ['ilvl', 'Item Level', '', ''], ['ar', 'Armour', '', '']]) {
    for (const [min, max] of [[0], [5], [9], [10], [18], [31], [50], [99], [100], [120], [5, 14], [30, 100], [undefined, 45]]) {
      const text = build(id, min, max)
      for (let n = 0; n <= 1300; n++) {
        const wanted = n >= (min ?? 0) && (max === undefined || n <= max)
        assert.equal(matches(text, [`${label}: ${sign}${n}${unit}`]), wanted, `${id} ${min}-${max}: ${n} with ${text}`)
        if (!unit) assert.equal(matches(text, [`${label}: ${n} (augmented)`]), wanted, `${id} ${min}-${max}: ${n} augmented`)
      }
    }
  }
  // A label is told from the other property lines and from modifiers.
  const rarity = build('map_rare_monsters', 20)
  for (const other of ['Item Rarity: +80%', 'Quality: +20%', 'Rarity: Rare', 'Monsters have 60% increased Effectiveness', 'Monster Effectiveness: +70%', '45% increased Rarity of Items found in Area'])
    assert.ok(!matches(rarity, [other]), other)
  assert.ok(!matches(build('gem_level', 15), ['Item Level: 80']))
  assert.ok(!matches(build('gem_level', 15), ['Requires: Level 65, 120 Int']))
  assert.ok(matches(build('gem_level', 15), ['Level: 19']))
})

test('a waystone search stays short: tier, rarity, summaries, and one clause for what must be absent', () => {
  const result = buildMarketRegex({ choices: [], groups: [], catalogue: catalogue, baseType: 'Waystone (Tier 15)', mode: 'all', filters: [
    { group: 'type_filters', id: 'rarity', option: 'rare' }, { group: 'misc_filters', id: 'corrupted', option: 'false' },
    { group: 'misc_filters', id: 'mirrored', option: 'false' }, { group: 'misc_filters', id: 'sanctified', option: 'false' },
    { group: 'map_filters', id: 'map_rare_monsters', min: 18 }, { group: 'map_filters', id: 'map_magic_monsters', min: 31 }] })
  assert.equal(result.error, ''); assert.deepEqual(result.omitted, [])
  assert.ok(result.text.length <= 100, `${result.text.length}: ${result.text}`)
  assert.equal([...result.text.matchAll(/"!/g)].length, 1)
  const waystone = ['Item Class: Waystones', 'Rarity: Rare', 'Dread Road', 'Waystone (Tier 15)', 'Waystone Tier: 15', 'Revives Available: 3',
    'Monster Rarity: +18%', 'Monster Effectiveness: +31%', 'Item Level: 80', 'Monsters have 31% increased Effectiveness']
  assert.ok(matches(result.text, waystone))
  for (const state of ['Corrupted', 'Twice Corrupted']) assert.ok(!matches(result.text, [...waystone, state]), state)
  // "No" to mirrored and sanctified comes with every price check and is left out; "yes" is written.
  for (const state of ['Mirrored', 'Sanctified']) assert.ok(matches(result.text, [...waystone, state]), state)
  const states = (filters) => buildMarketRegex({ choices: [], groups: [], catalogue, mode: 'all', filters: filters.map(([id, option]) => ({ group: 'misc_filters', id, option })) })
  assert.equal(states([['mirrored', 'false'], ['sanctified', 'false']]).error, 'empty')
  assert.deepEqual(states([['mirrored', 'false']]).omitted, [])
  assert.equal(states([['corrupted', 'any'], ['mirrored', 'any']]).error, 'empty')
  const present = states([['corrupted', 'true'], ['mirrored', 'true'], ['sanctified', 'true'], ['identified', 'false']]).text
  assert.ok(matches(present, ['Twice Corrupted', 'Mirrored', 'Sanctified', 'Unidentified']))
  for (const gone of ['Corrupted', 'Mirrored', 'Sanctified', 'Unidentified'])
    assert.ok(!matches(present, ['Corrupted', 'Mirrored', 'Sanctified', 'Unidentified', 'Corroded Greathelm', 'Sanctified Staff', 'Mirror of Kalandra',
      'Delirium Fog in Area spawns 20% increased Fracturing Mirrors', 'Enemies Pinned by you are Pacified'].filter((line) => line !== gone)), gone)
  assert.ok(matches(states([['twice_corrupted', 'true']]).text, ['Twice Corrupted']))
  assert.ok(!matches(states([['twice_corrupted', 'true']]).text, ['Corrupted', 'On-Kill Effects happen twice']))
  const swap = (from, to) => waystone.map((line) => line === from ? to : line)
  assert.ok(!matches(result.text, swap('Monster Rarity: +18%', 'Monster Rarity: +17%')))
  assert.ok(!matches(result.text, swap('Monster Effectiveness: +31%', 'Monster Effectiveness: +30%')))
  assert.ok(!matches(result.text, swap('Rarity: Rare', 'Rarity: Magic')))
  assert.ok(!matches(result.text, waystone.map((line) => line.replace('15', '14'))))
  assert.ok(matches(result.text, swap('Monster Rarity: +18%', 'Monster Rarity: +140%')))
  const tiers = buildMarketRegex({ choices: [], groups: [], catalogue, mode: 'all', filters: [{ group: 'map_filters', id: 'map_tier', min: 15 }] }).text
  for (let tier = 1; tier <= 16; tier++) assert.equal(matches(tiers, [`Waystone (Tier ${tier})`]), tier >= 15, `tier ${tier}`)
})

test('a line that is part of a longer one is matched end to end, and a number is not a word', () => {
  const cat = ['#% increased maximum Energy Shield', 'Small Passive Skills in Radius also grant #% increased maximum Energy Shield',
    '#% increased maximum Energy Shield from Equipped Focus', 'Recover # Mana when Used', 'Recover all Mana when Used',
    'Monsters have #% chance to inflict Bleeding on Hit', 'Attacks have #% chance to inflict Bleeding on Hit', '#% chance to inflict Bleeding on Hit',
    'Monsters have #% chance to Poison on Hit', 'Monsters have #% increased Stun Buildup']
  const shown = (text) => [text.replaceAll('#', '37'), text.replaceAll('#', '37(30-45)'), text.replaceAll('#', '+137')]
  for (const text of cat) {
    for (const pattern of [modifierPattern(text, cat), text.split('#').length === 2 ? boundedModifierPattern(text, cat, 25) : null]) {
      if (pattern === null) continue
      const re = new RegExp(pattern, 'i')
      for (const line of shown(text)) assert.ok(re.test(line), `${pattern} misses ${line}`)
      for (const other of cat) if (other !== text) for (const line of shown(other)) assert.ok(!re.test(line), `${pattern} fits ${line}`)
    }
  }
  assert.ok(modifierPattern(cat[5], cat).length <= 16, modifierPattern(cat[5], cat))
  // "Area" in the game, "Map" in the catalogue: a piece never holds half of the word.
  const maps = ['#% increased Pack Size in Map', '#% increased Magic Pack Size', 'Map has #% increased number of Rare Monsters', 'Has # Maple Charges', 'Map has patches of Ignited Ground']
  for (const text of maps) for (const pattern of [modifierPattern(text, maps), boundedModifierPattern(text, maps, 5)]) {
    if (pattern === null) continue
    assert.ok(new RegExp(pattern, 'i').test(text.replace('#', '12').replace(/\bMap\b/, 'Area')), `${pattern} <- ${text}`)
  }
})
