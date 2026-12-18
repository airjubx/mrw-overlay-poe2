import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { createItem, manualAdd, currencyReason, applyCurrency, setCraftRules, count } from '../public/craft/engine.mjs';
import { applicable, unrevealedIndex } from '../public/craft/special.mjs';
import { markName, forgemarks, withBloodmarks, vialRows, forgeReason, markReason, markable, applyMark, forgeRows, reforge, reforgeReason, nextTier, tierTag } from '../public/craft/forgemark.mjs';
import { forgeOdds } from '../public/craft/odds.mjs';
import { importItem } from '../public/craft/import.mjs';

const json = async name => JSON.parse(await readFile(new URL('../public/craft/data/' + name, import.meta.url)));
const craftRules = await json('craft-rules.json');
const currencyRules = await json('currency-rules.source.json');
setCraftRules(craftRules);
const forge = Object.fromEntries(Object.entries(craftRules.specials).filter(([, r]) => r.operation === 'forge'));
const page = async name => withBloodmarks(await json(`${name}.mods.json`), craftRules.bloodmarks);
const robes = await page('Body_Armours_int'), bows = await page('Bows'), quivers = await page('Quivers'), amulets = await page('Amulets');
const zero = () => 0;
// A seeded generator, so a failing run can be repeated.
const seeded = seed => () => {
  seed = (seed + 0x6D2B79F5) | 0;
  let x = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  x = (x + Math.imul(x ^ (x >>> 7), 61 | x)) ^ x;
  return ((x ^ (x >>> 14)) >>> 0) / 2 ** 32;
};

// A Rare with one modifier of each of the first families of both sides.
function rare(data, { prefixes = 3, suffixes = 3, ilvl = 81 } = {}) {
  let item = { ...createItem(data.page), ilvl, rarity: 'Rare' };
  for (const [side, wanted] of [['Prefix', prefixes], ['Suffix', suffixes]]) {
    const seen = new Set();
    for (const row of data.mods) {
      if (count(item, side) >= wanted) break;
      if (row.pool !== 'normal' || row.affix !== side || row.required_ilvl > ilvl || seen.has(row.families[0])) continue;
      seen.add(row.families[0]);
      try { item = manualAdd(item, row, zero); } catch { /* a family already on the item */ }
    }
  }
  return item;
}
const indexOf = (item, side) => item.mods.findIndex(m => m.affix === side);

test('the shipped rules hold the Forgemark currencies and the Bloodmark pool', () => {
  assert.equal(Object.keys(forge).length, 17);
  assert.deepEqual(['crimson-iron', 'sanguine-iron', 'sovereign-iron', 'sanguar-resin'].map(id => forge[id].mark),
    ['forgemark', 'greater', 'perfect', 'upgrade']);
  assert.equal(forge['sanguine-iron'].minimum, 35);
  assert.equal(forge['sovereign-iron'].minimum, 50);
  assert.equal(forge['crimson-iron'].maxItemLevel, 64);
  assert.equal(forge['sanguar-thread'].maxItemLevel, 35);
  assert.equal(markName(forge['undying-hide']), 'Perfect Forgemark');
  assert.equal(craftRules.bloodmarks.length, 67);
  // Bows: the four the game lists, from Komaki's vial.
  assert.deepEqual(vialRows(bows, 'komaki').map(m => m.text).sort(), [
    '(20—30)% chance to gain Nature\'s Archon when your Plants Overgrow',
    'Always Poison on Hit with Attacks',
    'Repeatable Attacks have (15—25)% chance to Repeat an additional time',
    'Trigger Toxic Pustule when you Poison an enemy',
  ]);
  assert.ok(vialRows(bows, 'komaki').every(m => m.affix === 'Suffix' && m.required_ilvl === 65 && m.weight === 1));
  // Each currency is offered only on its own item classes.
  assert.equal(applicable(forge['sovereign-iron'], bows), true);
  assert.equal(applicable(forge['sovereign-iron'], robes), false);
  assert.equal(applicable(forge['bloodvial-of-komaki'], quivers), false);
  assert.equal(applicable(forge['undying-hide'], robes), true);
});

test('a Forgemark takes the place of the chosen affix, on its side', () => {
  const item = rare(robes), index = indexOf(item, 'Prefix'), rule = forge['undying-hide'];
  const marked = applyMark(item, robes, rule, index);
  assert.equal(marked.mods.length, item.mods.length);
  assert.equal(marked.mods[index].affix, 'Prefix');
  assert.equal(marked.mods[index].name, 'Perfect Forgemark');
  assert.equal(marked.mods[index].forgemark.minimum, 50);
  assert.equal(marked.mods[index].unrevealed, true);
  assert.deepEqual(forgemarks(marked), [index]);
  // It is not a Desecrated modifier waiting at the Well of Souls.
  assert.equal(unrevealedIndex(marked), -1);
  // A Forgemark cannot be marked again; the other affixes can.
  assert.ok(markReason(marked, robes, rule, index));
  assert.equal(markable(marked, robes, rule).length, item.mods.length - 1);
});

test('what stops a Forgemark currency', () => {
  const item = rare(robes);
  assert.equal(forgeReason(item, robes, forge['undying-hide']), '');
  // A Fractured modifier on the item.
  const fractured = { ...item, mods: item.mods.map((m, i) => i === 0 ? { ...m, fractured: true } : m) };
  assert.ok(forgeReason(fractured, robes, forge['undying-hide']));
  // Item level limits: the plain Forgemark up to 64, Upgrading up to 35.
  assert.ok(forgeReason(item, robes, forge['scarlet-hide']));
  assert.equal(forgeReason({ ...item, ilvl: 64 }, robes, forge['scarlet-hide']), '');
  assert.ok(forgeReason({ ...item, ilvl: 36 }, robes, forge['sanguar-thread']));
  // The wrong item class, and an item without affixes.
  assert.ok(forgeReason(item, robes, forge['sovereign-iron']));
  assert.ok(forgeReason({ ...item, mods: [] }, robes, forge['undying-hide']));
  assert.ok(forgeReason({ ...item, corrupted: true }, robes, forge['undying-hide']));
  assert.throws(() => applyMark(fractured, robes, forge['undying-hide'], 1));
});

test('reforging opens every Forgemark into a Fractured modifier of its side', () => {
  for (let seed = 1; seed <= 40; seed++) {
    const random = seeded(seed), item = rare(robes);
    const prefix = indexOf(item, 'Prefix'), suffix = indexOf(item, 'Suffix');
    let marked = applyMark(item, robes, forge['undying-hide'], prefix);
    marked = applyMark(marked, robes, forge['incurable-hide'], suffix);
    marked = applyMark(marked, robes, forge['undying-hide'], prefix + 1);
    const done = reforge(marked, robes, random);
    assert.equal(forgemarks(done).length, 0);
    assert.equal(done.mods.length, item.mods.length);
    for (const [index, minimum] of [[prefix, 50], [suffix, 35], [prefix + 1, 50]]) {
      const mod = done.mods[index];
      assert.equal(mod.fractured, true);
      assert.equal(mod.affix, item.mods[index].affix);
      assert.equal(mod.pool, 'normal');
      // The minimum modifier level, unless the family's best tier is lower.
      const best = Math.max(...robes.mods.filter(r => r.pool === 'normal' && r.affix === mod.affix && r.families[0] === mod.families[0]).map(r => r.required_ilvl));
      assert.ok(mod.required_ilvl >= minimum || mod.required_ilvl === best, `${mod.name} ${mod.required_ilvl}`);
    }
    // No family twice on a side.
    for (const side of ['Prefix', 'Suffix']) {
      const families = done.mods.filter(m => m.affix === side).map(m => m.families[0]);
      assert.equal(new Set(families).size, families.length);
    }
    // The item is Fractured now: no more Forgemarks, no Fracturing Orb.
    assert.ok(forgeReason(done, robes, forge['undying-hide']));
    assert.ok(currencyReason(done, robes, 'fracturing-orb', currencyRules['fracturing-orb']));
    assert.ok(reforgeReason(done));
  }
});

test('an Upgrading Forgemark raises the tier by one, whatever the item level', () => {
  const lowest = quivers.mods.filter(r => r.pool === 'normal' && /to Accuracy Rating/.test(r.text)).sort((a, b) => b.tier - a.tier)[0];
  assert.deepEqual(lowest.ranges.map(r => [r.min, r.max]), [[11, 32]]);
  const item = manualAdd({ ...createItem('Quivers'), ilvl: 2 }, lowest, zero);
  const marked = applyMark(item, quivers, forge['sanguar-resin'], 0);
  assert.equal(marked.mods[0].forgemark.was.source_id, lowest.source_id);
  const done = reforge(marked, quivers, zero);
  assert.equal(done.mods[0].tier, lowest.tier - 1);
  assert.deepEqual(done.mods[0].ranges.map(r => [r.min, r.max]), [[33, 60]]);
  assert.ok(done.mods[0].required_ilvl > item.ilvl);
  assert.equal(done.mods[0].fractured, true);
  // The best tier has nothing above it.
  const best = quivers.mods.filter(r => r.pool === 'normal' && /to Accuracy Rating/.test(r.text)).sort((a, b) => a.tier - b.tier)[0];
  assert.equal(nextTier(best, quivers), null);
  assert.ok(forgeReason(manualAdd({ ...createItem('Quivers'), ilvl: 35 }, { ...best, required_ilvl: 1 }, zero), quivers, forge['sanguar-resin']));
});

test('mark, Fracturing Orb, then reforge: both end up Fractured', () => {
  const item = rare(robes), orb = currencyRules['fracturing-orb'];
  // Five affixes left beside the Forgemark; the orb needs four it can lock.
  const marked = applyMark(item, robes, forge['undying-hide'], indexOf(item, 'Suffix'));
  assert.equal(currencyReason(marked, robes, 'fracturing-orb', orb), '');
  for (let seed = 1; seed <= 20; seed++) {
    const locked = applyCurrency(marked, robes, 'fracturing-orb', orb, seeded(seed));
    // Never the Forgemark itself.
    assert.equal(locked.mods.filter(m => m.fractured).length, 1);
    assert.equal(locked.mods.find(m => m.fractured).forgemark, undefined);
    // Placed before the item was Fractured, the Forgemark still opens; no new one goes on.
    assert.ok(forgeReason(locked, robes, forge['undying-hide']));
    const done = reforge(locked, robes, seeded(seed + 100));
    assert.equal(done.mods.filter(m => m.fractured).length, 2);
  }
  // With three affixes beside the Forgemark the orb has too few.
  const small = applyMark(rare(robes, { prefixes: 2, suffixes: 2 }), robes, forge['undying-hide'], 0);
  assert.ok(currencyReason(small, robes, 'fracturing-orb', orb));
});

test('a Bloodmark: suffixes only, one per item, a modifier of the vial', () => {
  const item = rare(amulets), rithva = forge['bloodvial-of-rithva'], sevira = forge['bloodvial-of-sevira'];
  const prefix = indexOf(item, 'Prefix'), suffix = indexOf(item, 'Suffix');
  assert.ok(markReason(item, amulets, rithva, prefix));
  assert.equal(markReason(item, amulets, rithva, suffix), '');
  assert.ok(forgeReason({ ...item, ilvl: 64 }, amulets, rithva));
  const marked = applyMark(item, amulets, rithva, suffix);
  assert.equal(marked.mods[suffix].name, 'Bloodmark');
  // A second Bloodmark, from either vial, is refused; a Forgemark is not.
  assert.ok(forgeReason(marked, amulets, rithva));
  assert.ok(forgeReason(marked, amulets, sevira));
  assert.equal(forgeReason(marked, amulets, forge['eternal-gold']), '');
  const rows = forgeRows(marked, amulets, suffix);
  assert.ok(rows.length >= 5 && rows.every(m => m.vials.includes('rithva')));
  assert.ok(vialRows(amulets, 'sevira').some(m => !m.vials.includes('rithva')));
  const seen = new Set();
  for (let seed = 1; seed <= 60; seed++) {
    const done = reforge(marked, amulets, seeded(seed)), mod = done.mods[suffix];
    assert.equal(mod.pool, 'bloodmark');
    assert.equal(mod.name, 'of Blood');
    assert.equal(mod.fractured, true);
    assert.ok(mod.vials.includes('rithva'));
    seen.add(mod.source_id);
  }
  assert.equal(seen.size, rows.length);
});

test('reforge odds: weight shares, a family once per side', () => {
  const near = (a, b) => assert.ok(Math.abs(a - b) < 1e-9, `${a} != ${b}`);
  // One Bloodmark on a bow: four modifiers, a quarter each.
  let bow = manualAdd({ ...createItem('Bows'), rarity: 'Rare' }, bows.mods.find(r => r.pool === 'normal' && r.affix === 'Suffix'), zero);
  bow = applyMark(bow, bows, forge['bloodvial-of-komaki'], 0);
  const blood = forgeOdds(bow, bows);
  assert.equal(blood.size, 4);
  for (const p of blood.values()) near(p, 0.25);
  // One Perfect Forgemark: each row's weight over the rows it can become.
  const item = rare(robes), prefix = indexOf(item, 'Prefix');
  const one = applyMark(item, robes, forge['undying-hide'], prefix);
  const rows = forgeRows(one, robes, prefix), total = rows.reduce((sum, r) => sum + r.weight, 0);
  const odds = forgeOdds(one, robes);
  assert.equal(odds.size, rows.length);
  for (const row of rows) near(odds.get(row.source_id), row.weight / total);
  near([...odds.values()].reduce((a, b) => a + b, 0), 1);
  // Two on the same side: two modifiers come out, and a family's chance is
  // P(first) + Σ_g≠f P(first = g) · w(f) / (W − w(g)).
  const two = applyMark(one, robes, forge['undying-hide'], prefix + 1);
  const both = forgeOdds(two, robes);
  near([...both.values()].reduce((a, b) => a + b, 0), 2);
  const list = forgeRows(two, robes, prefix), W = list.reduce((sum, r) => sum + r.weight, 0);
  const weightOf = family => list.filter(r => r.families[0] === family).reduce((sum, r) => sum + r.weight, 0);
  const families = [...new Set(list.map(r => r.families[0]))];
  const f = families[0];
  const expected = weightOf(f) / W + families.filter(g => g !== f).reduce((sum, g) => sum + weightOf(g) / W * weightOf(f) / (W - weightOf(g)), 0);
  near(list.filter(r => r.families[0] === f).reduce((sum, r) => sum + both.get(r.source_id), 0), expected);
  // A suffix mark changes nothing for the prefixes.
  const mixed = applyMark(one, robes, forge['incurable-hide'], indexOf(one, 'Suffix'));
  const mixedOdds = forgeOdds(mixed, robes);
  for (const row of rows) near(mixedOdds.get(row.source_id), row.weight / total);
});

test('copied items: a Bloodmark modifier and a reforged one come in Fractured', () => {
  const amulet = { class: 'Amulets', rarity: 'rare', baseType: 'Solar Amulet', itemLevel: 81, raw: `Item Class: Amulets
Rarity: Rare
Storm Idol
Solar Amulet
--------
Item Level: 81
--------
{ Implicit Modifier }
+14(10-15) to Spirit
--------
Grants Skill: Level 18 Impurity
--------
{ Prefix Modifier "Countess'" (Tier: 1) }
+49(47-50) to Spirit
{ Fractured Suffix Modifier "of Blood" (Tier: 1) }
Grants Skill: Impurity — Unscalable Value
{ Suffix Modifier "of the Rainbow" (Tier: 2) — Elemental, Fire, Cold, Lightning, Resistance }
+16(15-16)% to all Elemental Resistances
--------
Fractured Item` };
  const { item, unmatched } = importItem(amulet, 'Amulets', amulets);
  assert.deepEqual(unmatched, []);
  const blood = item.mods.find(m => m.name === 'of Blood');
  assert.equal(blood.pool, 'bloodmark');
  assert.equal(blood.text, 'Grants Skill: Impurity');
  assert.equal(blood.fractured, true);
  // Fractured already: it takes no Forgemark.
  assert.ok(forgeReason(item, amulets, forge['eternal-gold']));
  const robe = { class: 'Body Armours', rarity: 'rare', baseType: 'Vile Robe', itemLevel: 81, raw: `Item Class: Body Armours
Rarity: Rare
Wrath Veil
Vile Robe
--------
Item Level: 81
--------
{ Fractured Prefix Modifier "Pope's" (Tier: 1) — Life, Energy Shield }
40(39-42)% increased Energy Shield
+47(42-49) to maximum Life
{ Prefix Modifier "Resplendent" (Tier: 1) — Energy Shield }
+92(91-96) to maximum Energy Shield
--------
Fractured Item` };
  const read = importItem(robe, 'Body_Armours_int', robes);
  assert.deepEqual(read.unmatched, []);
  const popes = read.item.mods.find(m => m.name === "Pope's");
  assert.equal(popes.fractured, true);
  assert.equal(tierTag(popes), 'CoW');
  assert.equal(tierTag(read.item.mods.find(m => m.name === 'Resplendent')), 'T1');
});

test('the tier tag: the league tag on a Forgemark and on a Bloodmark modifier', () => {
  const item = rare(amulets);
  const marked = applyMark(item, amulets, forge['bloodvial-of-rithva'], indexOf(item, 'Suffix'));
  assert.equal(tierTag(marked.mods[forgemarks(marked)[0]]), 'CoW');
  assert.equal(tierTag(vialRows(amulets, 'rithva')[0]), 'CoW');
  const plain = item.mods.find(m => m.affix === 'Prefix');
  assert.equal(tierTag(plain), `T${plain.tier}`);
  const opened = reforge(marked, amulets, zero);
  assert.equal(tierTag(opened.mods.find(m => m.pool === 'bloodmark')), 'CoW');
  // What a plain Forgemark opens into keeps its tier, but shows the tag.
  const robe = rare(robes), at = indexOf(robe, 'Prefix');
  const forged = reforge(applyMark(robe, robes, forge['undying-hide'], at), robes, zero).mods[at];
  assert.ok(forged.forged && forged.fractured && Number.isFinite(forged.tier));
  assert.equal(tierTag(forged), 'CoW');
  // A Fracturing Orb's modifier is not the bench's.
  assert.equal(tierTag({ ...plain, fractured: true }), `T${plain.tier}`);
});
