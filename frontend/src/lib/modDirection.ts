// What a "reduced" or "less" line lowers is either a burden on the player
// (requirements, costs, damage taken, an ailment's time on you), and then
// more of the reduction is better, or something the player wants (flask
// recovery, movement speed), and then the line is a drawback and less of it
// is better. The same holds the other way round for "increased" and "more".
const burden = new RegExp([
  'Requirements?\\b', 'Charges per use', 'Charges used',
  // "Mana Cost of Skills", not "Cost Efficiency" or "Spells that cost Life".
  'Cost(?! Efficiency)', 'costs? .*Tribute', 'Reservation(?! Efficiency)',
  'Damage [Tt]aken', '\\bTake\\b.*\\bDamage\\b', 'against you', 'Penalty', 'Slowing Potency',
  // An ailment's or curse's hold on the player; "effect of Arcane Surge on
  // you" is a buff's and no burden.
  '(?:[Dd]uration|Magnitude|[Ee]ffect) of (?:Bleeding|Poison|Ignite|Chill|Freeze|Shock|Curses?|[\\w -]*Ailments?)[\\w ,]* on [Yy]ou',
  '(?:Bleeding|Poison|Ignite|Chill|Freeze|Shock) Duration on [Yy]ou',
  'Detonation Time', 'Reload Time', '\\bdelay\\b',
].join('|'))

// moreIsBetter tells whether a larger number on the line as the game writes
// it ("54% less Life Flask Recovery") is better for the player. Lines that
// neither raise nor lower anything count as better with more.
export function moreIsBetter(text: string): boolean {
  const lowers = /\b(?:reduced|less)\b/i.test(text)
  const raises = /\b(?:increased|more)\b/i.test(text)
  if (!lowers && !raises) return true
  return lowers === burden.test(text)
}
