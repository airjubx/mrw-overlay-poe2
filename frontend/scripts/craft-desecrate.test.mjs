import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile, readdir } from 'node:fs/promises';
import { createItem, setRarity } from '../public/craft/engine.mjs';
import { omenDefinitions, omenEffects } from '../public/craft/omens.mjs';
import { applySpecial, startReveal, boneRows } from '../public/craft/special.mjs';
import { desecrateOdds } from '../public/craft/odds.mjs';

const folder = new URL('../public/craft/data/', import.meta.url);
const json = async name => JSON.parse(await readFile(new URL(name, folder)));
const rules = await json('currency-rules.source.json'), special = (await json('special-currencies.json')).rules;
const omens = omenDefinitions(rules);
const pages = await Promise.all((await readdir(folder)).filter(f => f.endsWith('.mods.json')).map(json));
const median = list => { const s = [...list].sort((a, b) => a - b), n = s.length; return n % 2 ? s[(n - 1) / 2] : (s[n / 2 - 1] + s[n / 2]) / 2; };
const lords = { Ulaman: 'ulaman_mod', Amanamu: 'amanamu_mod', Kurgal: 'kurgal_mod' };
const dagger = () => ({ ...setRarity(createItem(), 'Rare'), ilvl: 82 });
const doubled = 'game:AbyssModDaggerUlamanPrefixDaggerChanceToDoubleProjectiles';

// No source knows a desecrated modifier's weight. It weighs what a normal
// modifier without an equivalent weighs: the median of the page's normal rows
// on its side. (Jewel pages weigh every row the same.)
test('a desecrated modifier weighs the median of its page and side', () => {
  let seen = 0;
  for (const page of pages) {
    const normal = side => page.mods.filter(m => m.pool === 'normal' && m.affix === side).map(m => m.weight);
    for (const row of page.mods.filter(m => m.pool === 'desecrated' && ['Prefix', 'Suffix'].includes(m.affix))) {
      const weights = normal(row.affix);
      if (weights.every(w => w === 1)) { assert.equal(row.weight, 1, page.page); continue; }
      assert.equal(row.weight, Math.trunc(median(weights)), `${page.page}: ${row.text}`);
      assert.deepEqual(row.weightNote, { kind: 'estimated', basis: 'median' }, `${page.page}: ${row.text}`);
      seen++;
    }
  }
  assert.ok(seen > 600);
});

test('every modifier named after a lord carries a lord tag', () => {
  for (const page of pages) for (const row of page.mods.filter(m => m.pool === 'desecrated')) {
    if (!Object.keys(lords).some(name => row.name.includes(name))) continue;
    assert.ok(row.tags.some(tag => Object.values(lords).includes(tag)), `${page.page}: ${row.text}`);
  }
});

test("Sovereign on a dagger offers the dagger's own Ulaman prefixes", async () => {
  const data = await json('Daggers.mods.json'), bone = special['preserved-jawbone'];
  const effects = omenEffects(omens, ['omen-of-sinistral-necromancy', 'omen-of-the-sovereign'], 'preserved-jawbone', bone, data);
  const rows = boneRows(dagger(), data, bone, effects);
  assert.deepEqual(rows.map(m => m.families[0]).sort(), ['AmbushDamage', 'DaggerChanceToDoubleProjectiles', 'LightningResistancePenetration']);
  const next = startReveal(applySpecial(dagger(), data, bone, () => 0, effects), data, {}, () => 0);
  assert.equal(next.reveal.choices.length, 3);
  assert.ok(next.reveal.choices.every(m => m.name === "Ulaman's" && m.tags.includes('ulaman_mod')));
  // Three rows, three options: each is always among them.
  assert.ok(Math.abs(desecrateOdds(dagger(), data, bone, effects).get(doubled) - 1) < 1e-9);
});

test('without a lord omen a dagger reveal still reaches a desecrated prefix', async () => {
  const data = await json('Daggers.mods.json'), bone = special['preserved-jawbone'];
  const effects = omenEffects(omens, ['omen-of-sinistral-necromancy'], 'preserved-jawbone', bone, data);
  const rows = boneRows(dagger(), data, bone, effects);
  const weight = list => list.reduce((sum, m) => sum + m.weight, 0);
  const share = weight(rows.filter(m => m.pool === 'desecrated')) / weight(rows);
  assert.ok(share > 0.1 && share < 0.2, String(share));
  const p = desecrateOdds(dagger(), data, bone, effects).get(doubled);
  assert.ok(p > 0.04 && p < 0.06, String(p));
});
