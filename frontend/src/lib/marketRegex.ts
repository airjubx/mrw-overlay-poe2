// Generated locally from the English trade catalogue; no third-party regex data.
export type RegexChoice = { selected: boolean; min?: number; max?: number; mod: { key: string; statId: string; text: string; type: string } }
export type RegexFilter = { group: string; id: string; min?: number; max?: number; option?: string; input?: string; label?: string }
export type RegexGroup = { type: string; choiceKeys: string[] }
export type RegexResult = { text: string; omitted: string[]; ignoredAffixBounds: boolean; error: 'empty' | 'long' | '' }
const escape = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
// The game says "Area" where the catalogue says "Map".
const word = (s: string) => escape(s).replace(/\bmap\b/g, '(map|area)')

// Property lines an item shows above its modifiers; `percent` ones end in "%".
const properties: Record<string, { label: string; percent: boolean }> = {
  map_iir: { label: 'item rarity', percent: true }, map_packsize: { label: 'pack size', percent: true },
  map_rare_monsters: { label: 'monster rarity', percent: true }, map_magic_monsters: { label: 'monster effectiveness', percent: true },
  map_bonus: { label: 'waystone drop chance', percent: true }, map_revives: { label: 'revives available', percent: false },
  ilvl: { label: 'item level', percent: false }, quality: { label: 'quality', percent: true }, gem_level: { label: 'level', percent: false },
  ar: { label: 'armour', percent: false }, ev: { label: 'evasion rating', percent: false }, es: { label: 'energy shield', percent: false },
  spirit: { label: 'spirit', percent: false }, ward: { label: 'runic ward', percent: false },
}
const propertyLine = (p: { label: string; percent: boolean }) => `${p.label}: #${p.percent ? '%' : ''}`
// Lines that are not modifiers. A piece that also fits one of them would not
// tell a modifier apart, so they count as rivals beside the catalogue.
const itemLines = [...Object.values(properties).map(propertyLine), 'item class: ', 'rarity: normal', 'rarity: magic', 'rarity: rare',
  'rarity: unique', 'requires: level #, # str, # dex, # int', 'sockets: s s', 'stack size: #/#', 'waystone tier: #', 'waystone (tier #)',
  '# uses remaining', 'corrupted', 'twice corrupted', 'mirrored', 'sanctified', 'unidentified', 'block chance: #%',
  'physical damage: #-#', 'elemental damage: #-#', 'critical hit chance: #%', 'attacks per second: #', 'reload time: #', 'limited to: #']

type Corpus = { templates: string[]; patterns: Map<string, string>; frames: Map<string, [string, string]>; labels: Map<string, string | null> }
const corpora = new WeakMap<string[], Corpus>()
function corpusOf(catalogue: string[]): Corpus {
  let corpus = corpora.get(catalogue)
  if (!corpus) {
    corpus = { templates: [...new Set([...catalogue.map(regexTemplate), ...itemLines])], patterns: new Map(), frames: new Map(), labels: new Map() }
    corpora.set(catalogue, corpus)
  }
  return corpus
}

export function regexTemplate(text: string): string {
  return text.toLowerCase().replace(/\[([^\]|]+)\|([^\]]+)\]/g, '$2')
    .replace(/\[([^\]]+)\]/g, '$1').replace(/\s*\((local|rune|implicit|enchant)\)/g, '')
    .replace(/[+-]?(?:\d+(?:\.\d+)?|#)/g, '#').replace(/\barea\b/g, 'map').replace(/\s+/g, ' ').trim()
}

// Pieces of the literal text between numbers, shortest first. A piece never
// cuts through the word "map", which the game may write as "area".
type Span = { part: string; a: number; b: number }
function spans(template: string, floor: number, ceiling: number): Span[] {
  const maps = [...template.matchAll(/\bmap\b/g)].map((m) => m.index)
  const out: Span[] = []
  for (let size = floor; size <= ceiling; size++) {
    for (const run of template.matchAll(/[^#]+/g)) {
      for (let start = 0; start + size <= run[0].length; start++) {
        const a = run.index + start, b = a + size
        const part = template.slice(a, b)
        if (part !== part.trim() || !/[a-z]/.test(part)) continue
        if (maps.some((m) => a < m + 3 && b > m && !(a <= m && b >= m + 3))) continue
        out.push({ part, a, b })
      }
    }
  }
  return out
}

// The shortest piece that `taken` does not claim: anywhere in the line, or
// tied to its start ("^") or end ("$") when the piece alone is not enough.
type Anchor = '' | '^' | '$'
function shortestPiece(template: string, floor: number, taken: (part: string, anchor: Anchor) => boolean): string | null {
  let best: { text: string; rank: number } | null = null
  const offer = (text: string, rank: number) => {
    if (!best || text.length < best.text.length || (text.length === best.text.length && rank < best.rank)) best = { text, rank }
  }
  for (const { part, a, b } of spans(template, floor, 32)) {
    if (best && part.length > (best as { text: string }).text.length) break
    const text = word(part)
    if (!taken(part, '')) { offer(text, 0); continue }
    if (a === 0 && !taken(part, '^')) offer('^' + text, 1)
    if (b === template.length && !taken(part, '$')) offer(text + '$', 2)
  }
  return best ? (best as { text: string }).text : null
}

// Two pieces in order, "a.*b", for a line no single piece tells apart.
function twoPieces(template: string, others: string[]): string | null {
  const all = spans(template, 3, 10)
  let best: string | null = null
  for (const first of all) {
    if (best !== null && first.part.length + 5 >= best.length) break
    const size = first.part.length
    const heads: Array<[string, string[], boolean]> = [[word(first.part), others.filter((s) => s.includes(first.part)), false]]
    if (first.a === 0) heads.push(['^' + word(first.part), others.filter((s) => s.startsWith(first.part)), true])
    for (const second of all) {
      if (second.a < first.b) continue
      for (const [head, rivals, atStart] of heads) {
        const pattern = head + '.*' + word(second.part)
        if (best !== null && pattern.length >= best.length) continue
        const from = (s: string) => (atStart ? 0 : s.indexOf(first.part)) + size
        if (!rivals.some((s) => s.indexOf(second.part, from(s)) >= 0)) best = pattern
        else if (second.b === template.length && (best === null || pattern.length + 1 < best.length)
          && !rivals.some((s) => s.endsWith(second.part) && s.length - second.part.length >= from(s))) best = pattern + '$'
      }
    }
  }
  return best
}

// The line from its first character to its last, "^start.*end$", for a line
// that is part of a longer one. A number is whatever stands up to the next space.
function wholeLine(template: string, others: string[]): string {
  const source = (s: string) => s.split('#').map(word).join('\\S+')
  const lines = others.map((s) => s.replaceAll('#', '5'))
  const maps = [...template.matchAll(/\bmap\b/g)].map((m) => m.index)
  const cuts = (at: number) => maps.some((m) => at > m && at < m + 3)
  let best: string | null = null
  for (let p = 1; p < template.length; p++) {
    if (template[p - 1] === ' ' || cuts(p)) continue
    const start = '^' + source(template.slice(0, p))
    if (best !== null && start.length + 4 >= best.length) break
    const opens = new RegExp(start)
    const rivals = lines.filter((line) => opens.test(line))
    for (let q = 1; p + q <= template.length; q++) {
      const from = template.length - q
      if (template[from] === ' ' || cuts(from)) continue
      const pattern = start + '.*' + source(template.slice(from)) + '$'
      if (best !== null && pattern.length >= best.length) continue
      const re = new RegExp(pattern)
      if (!rivals.some((line) => re.test(line))) best = pattern
    }
  }
  // Nothing shorter is free of rivals: a word can stand where the number
  // does ("recover all mana"), so the number has to hold a digit.
  return best ?? '^' + template.split('#').map(word).join('\\S*\\d\\S*') + '$'
}

// A short pattern that distinguishes this modifier from every other catalogue
// line: one piece of its text, two pieces in order, or the line end to end.
export function modifierPattern(text: string, catalogue: string[]): string {
  const template = regexTemplate(text)
  const corpus = corpusOf(catalogue)
  const cached = corpus.patterns.get(template)
  if (cached) return cached
  const others = corpus.templates.filter((s) => s !== template)
  let pattern = shortestPiece(template, 4, (part, anchor) =>
    others.some((s) => anchor === '^' ? s.startsWith(part) : anchor === '$' ? s.endsWith(part) : s.includes(part)))
  // A line that sits whole inside a longer one has no pieces of its own.
  if ((pattern === null || pattern.length > 8) && !others.some((s) => s.includes(template))) {
    const pair = twoPieces(template, others)
    if (pair !== null && (pattern === null || pair.length < pattern.length)) pattern = pair
  }
  pattern ??= wholeLine(template, others)
  corpus.patterns.set(template, pattern)
  return pattern
}

// Inclusive, exact integer ranges, including transitions such as 99 -> 100.
export function integerRange(min = 0, max = 9999): string | null {
  if (!Number.isInteger(min) || !Number.isInteger(max) || min < 0 || max < min || max > 9999) return null
  const between = (lo: string, hi: string) => Number(hi) === Number(lo) + 1 ? `[${lo}${hi}]` : `[${lo}-${hi}]`
  function digits(lo: string, hi: string): string[] {
    if (lo === hi) return [lo]
    if (/^0+$/.test(lo) && /^9+$/.test(hi)) return [lo.length === 1 ? '\\d' : `\\d{${lo.length}}`]
    if (lo[0] === hi[0]) return digits(lo.slice(1), hi.slice(1)).map((s) => lo[0] + s)
    if (lo.length === 1) return [between(lo, hi)]
    const tail = lo.length - 1
    const a = Number(lo[0]), b = Number(hi[0])
    const out: string[] = []
    const lowPartial = !/^0+$/.test(lo.slice(1)), highPartial = !/^9+$/.test(hi.slice(1))
    if (lowPartial) out.push(...digits(lo.slice(1), '9'.repeat(tail)).map((s) => a + s))
    const from = a + Number(lowPartial), to = b - Number(highPartial)
    if (from <= to) out.push((from === to ? String(from) : between(String(from), String(to))) + (tail === 1 ? '\\d' : `\\d{${tail}}`))
    if (highPartial) out.push(...digits('0'.repeat(tail), hi.slice(1)).map((s) => b + s))
    return out
  }
  const parts: string[] = []
  for (let length = String(min).length; length <= String(max).length; length++) {
    const lo = Math.max(min, length === 1 ? 0 : 10 ** (length - 1))
    const hi = Math.min(max, 10 ** length - 1)
    if (lo <= hi) parts.push(...digits(String(lo), String(hi)))
  }
  return parts.length === 1 ? parts[0] : `(${parts.join('|')})`
}

function filterRange(min?: number, max?: number): string | null {
  if (max !== undefined) return integerRange(min ?? 0, max)
  const lo = min ?? 0
  const length = String(lo).length
  const bounded = integerRange(lo, 10 ** length - 1)
  if (bounded === null) return null
  const inner = bounded.startsWith('(') ? bounded.slice(1, -1) : bounded
  return `(${inner}|[1-9]\\d{${length},})`
}

// "At least min", read from the first digit of a number: digits after a
// matched minimum only make the number larger, so nothing has to follow.
function atLeastFromStart(min: number): string | null {
  const range = filterRange(min)
  return range && range.replace(/\[1-9\]\\d\{(\d+),\}/, (_, n) => n === '1' ? '\\d\\d' : `\\d{${Number(n) + 1}}`)
}

// "At least min", read right before whatever ends the number ("%"): every
// alternative has a fixed width and opens with a digit, so the digits after
// the first can be any character, and one digit more is always enough.
function atLeastBeforeEnd(min: number): string | null {
  const length = String(min).length
  const same = integerRange(min, 10 ** length - 1)
  if (same === null) return null
  const parts = (same.startsWith('(') ? same.slice(1, -1) : same).split('|')
  parts.push(`\\d{${length + 1}}`)
  const loose = (part: string) => (part.match(/\[[^\]]+\]|\\d\{\d+\}|\\d|\d/g) ?? []).map((token, i) => {
    const count = token.startsWith('\\d{') ? Number(token.slice(3, -1)) : token === '\\d' ? 1 : 0
    if (!count) return token
    return i === 0 ? '\\d' + '.'.repeat(count - 1) : '.'.repeat(count)
  }).join('')
  return `(${parts.map(loose).join('|')})`
}

// What stands around the number of a single-number modifier: the text that
// leads up to it and, where other lines share that, a piece of what follows.
function frame(before: string, rest: string, others: string[]): [string, string] {
  const holes: Array<[string, string]> = []
  for (const s of others) for (let p = s.indexOf('#'); p >= 0; p = s.indexOf('#', p + 1)) holes.push([s.slice(0, p), s.slice(p + 1)])
  const tails = spans(rest, 3, 32)
  const maps = [...before.matchAll(/\bmap\b/g)].map((m) => m.index)
  const restMaps = [...rest.matchAll(/\bmap\b/g)].map((m) => m.index)
  const heads: Array<[string, (left: string) => boolean]> = [['^' + word(before), (left) => left === before]]
  for (let size = 1; size <= before.length; size++) {
    const a = before.length - size, part = before.slice(a)
    if (maps.some((m) => a > m && a < m + 3)) continue
    heads.push([word(part), (left) => left.endsWith(part)])
  }
  // A long lead-in by its two ends: "^start.*end" and then the number.
  if (before.length > 8) for (let p = 1; p <= 6; p++) for (let q = 1; q <= 6; q++) {
    const a = before.length - q, start = before.slice(0, p), end = before.slice(a)
    if (p + q > before.length || start.endsWith(' ') || maps.some((m) => (p > m && p < m + 3) || (a > m && a < m + 3))) continue
    heads.push(['^' + word(start) + '.*' + word(end), (left) => left.length >= p + q && left.startsWith(start) && left.endsWith(end)])
  }
  let best: [string, string] | null = null, length = Infinity
  for (const [head, fits] of heads) {
    if (head.length >= length) continue
    const rivals = holes.filter(([left]) => fits(left)).map(([, right]) => right)
    if (!rivals.length) { best = [head, '']; length = head.length; continue }
    for (const { part, b } of tails) {
      if (head.length + 2 + part.length >= length) break
      const text = word(part), size = head.length + 2 + text.length
      if (size < length && !rivals.some((right) => right.includes(part))) { best = [head, '.*' + text]; length = size; break }
      if (b === rest.length && size + 1 < length && !rivals.some((right) => right.endsWith(part))) { best = [head, '.*' + text + '$']; length = size + 1 }
    }
    if ((best as [string, string] | null)?.[0] === head) continue
    // Every piece is shared: what follows the number from its start to the
    // line end, "\S*start.*end$" (\S* takes the rest of the number).
    const lines = rivals.map((right) => right.replaceAll('#', '5'))
    for (let p = 1; p < rest.length; p++) {
      if (rest[p - 1] === ' ' || restMaps.some((m) => p > m && p < m + 3)) continue
      const start = '\\S*' + word(rest.slice(0, p))
      if (head.length + start.length + 4 >= length) break
      const opens = new RegExp('^' + start)
      const close = lines.filter((line) => opens.test(line))
      for (let q = 1; p + q <= rest.length; q++) {
        const from = rest.length - q
        if (rest[from] === ' ' || restMaps.some((m) => from > m && from < m + 3)) continue
        const tail = start + '.*' + word(rest.slice(from)) + '$'
        if (head.length + tail.length >= length) continue
        const re = new RegExp('^' + tail)
        if (!close.some((line) => re.test(line))) { best = [head, tail]; length = head.length + tail.length }
      }
    }
  }
  return best ?? ['^' + word(before), '\\S*' + word(rest) + '$']
}

// A modifier with one number and a minimum: the lead-in fixes where the
// number starts, and a piece after it tells the line from others.
export function boundedModifierPattern(text: string, catalogue: string[], min: number): string | null {
  const template = regexTemplate(text)
  const parts = template.split('#')
  if (parts.length !== 2 || !Number.isInteger(min) || min < 0) return null
  const number = atLeastFromStart(min)
  if (number === null) return null
  const corpus = corpusOf(catalogue)
  let around = corpus.frames.get(template)
  if (!around) {
    around = frame(parts[0], parts[1], corpus.templates.filter((s) => s !== template))
    corpus.frames.set(template, around)
  }
  return around[0] + '\\+?' + number + around[1]
}

// A property line with bounds: a short piece of its label, then the number.
function propertyPattern(id: string, min: number | undefined, max: number | undefined, corpus: Corpus): string | null {
  const property = properties[id]
  let piece = corpus.labels.get(id)
  if (piece === undefined) {
    // Another line is a rival only if a number of the same kind follows the piece.
    const own = propertyLine(property), after = property.percent ? '#%' : ': #'
    const others = corpus.templates.filter((s) => s !== own)
    const search = (anchored: boolean) => shortestPiece(property.label, 3, (part, anchor) => anchor === '$' || (anchor === '^') !== anchored
      || others.some((s) => {
        const at = anchored ? (s.startsWith(part) ? 0 : -1) : s.indexOf(part)
        return at >= 0 && s.indexOf(after, at + part.length) >= 0
      }))
    piece = search(false) ?? search(true)
    corpus.labels.set(id, piece)
  }
  const label = escape(property.label) + ':'
  if (property.percent) {
    if (max === undefined) { const n = atLeastBeforeEnd(min ?? 0); return n && `${piece ?? label}.*${n}%` }
    const range = integerRange(min ?? 0, max)
    return range && `${piece ?? label}.* \\+?${range}%`
  }
  const lead = piece ? piece + '.*: ' : label + ' '
  if (max === undefined) { const n = atLeastFromStart(min ?? 0); return n && lead + n }
  const range = integerRange(min ?? 0, max)
  return range && `${lead}${range}( |$)`
}

// State lines by a short ending or piece that no modifier line and no item name
// shares; "pted$" also takes "Twice Corrupted". The one other line it fits is
// the modifier "Can be modified while Corrupted".
const states: Record<string, string> = { corrupted: 'pted$', twice_corrupted: 'wice c', mirrored: 'rored$', sanctified: 'ctified$', identified: 'unid' }
// Written only when asked for: a price check answers "no" to these for every
// item that can still be modified, and a stash rarely holds one.
const whenPresent = new Set(['mirrored', 'sanctified'])

export function buildMarketRegex(input: {
  choices: RegexChoice[]; groups: RegexGroup[]; filters: RegexFilter[]; catalogue: string[];
  baseType?: string; name?: string; mode: 'all' | 'any';
}): RegexResult {
  const positive: string[] = [], required: string[] = [], negative: string[] = [], omitted: string[] = []
  let ignoredAffixBounds = false
  const quote = (s: string) => `"${s}"`
  const corpus = corpusOf(input.catalogue)
  const tier = /^waystone \(tier (\d+)\)$/i.exec(input.baseType ?? '')
  if (input.name) required.push(quote(escape(input.name.toLowerCase())))
  else if (tier) required.push(quote(`er ${tier[1]}\\)`))
  else if (input.baseType) required.push(quote(escape(input.baseType.toLowerCase())))
  for (const choice of input.choices.filter((c) => c.selected)) {
    const groups = input.groups.filter((g) => g.choiceKeys.includes(choice.mod.key))
    if (!groups.length) continue
    if (groups.some((g) => !['and', 'not', 'count'].includes(g.type))) { omitted.push(choice.mod.text); continue }
    const uses = /(?:#|\d+(?:\([^)]*\))?)\s+uses remaining\b/i.test(choice.mod.text)
    const min = typeof choice.min === 'number' && Number.isFinite(choice.min) ? choice.min : undefined
    const max = typeof choice.max === 'number' && Number.isFinite(choice.max) ? choice.max : undefined
    if (choice.mod.type === 'pseudo' && !uses) { omitted.push(choice.mod.text); continue }
    let pattern = uses ? 'uses remaining' : modifierPattern(choice.mod.text, input.catalogue)
    if (uses && (min !== undefined || max !== undefined)) {
      const range = filterRange(min, max)
      if (range === null) { omitted.push(choice.mod.text); continue }
      pattern = `^${range}(\\([^)]*\\))? uses remaining`
    } else if (min !== undefined || max !== undefined) {
      // The minimum is applied to single-number modifiers; maximums, and
      // modifiers with several or fractional numbers, stay presence-only.
      const bounded = min !== undefined ? boundedModifierPattern(choice.mod.text, input.catalogue, min) : null
      if (bounded) pattern = bounded
      if (!bounded || max !== undefined) ignoredAffixBounds = true
    }
    // Remaining uses is an item condition, independent of affix all/any.
    if (groups.every((g) => g.type === 'not')) negative.push(pattern)
    else if (uses) required.push(quote(pattern))
    else positive.push(pattern)
  }
  for (const filter of input.filters) {
    if (filter.option === 'any') continue
    if (filter.id === 'rarity') {
      if (['normal', 'magic', 'rare', 'unique'].includes(filter.option ?? '')) required.push(quote('y: ' + filter.option))
      else omitted.push(filter.label ?? filter.id)
      continue
    }
    if (filter.id === 'category') { if (!input.baseType && !input.name) omitted.push(filter.label ?? filter.id); continue }
    const state = filter.group === 'misc_filters' ? states[filter.id] : undefined
    if (state && ['true', 'false'].includes(filter.option ?? '')) {
      const absent = filter.id === 'identified' ? filter.option === 'true' : filter.option === 'false'
      if (absent && whenPresent.has(filter.id)) continue
      if (absent) negative.push(state)
      else required.push(quote(state))
      continue
    }
    const bounded = (filter.min !== undefined || filter.max !== undefined) && !filter.option && !filter.input
    let pattern: string | null = null
    if (bounded && filter.id === 'map_tier') {
      // Tiers end below 20, which keeps an open range short.
      const range = integerRange(filter.min ?? 1, filter.max ?? 19) ?? filterRange(filter.min, filter.max)
      pattern = range && `er ${range}\\)`
    } else if (bounded && properties[filter.id]) pattern = propertyPattern(filter.id, filter.min, filter.max, corpus)
    if (pattern) required.push(quote(pattern))
    else omitted.push(filter.label ?? filter.id)
  }
  const unique = [...new Set(positive)]
  const clauses = [...new Set(required)]
  // One negated clause: the game hides an item that matches any alternative.
  if (negative.length) clauses.push(quote('!' + [...new Set(negative)].join('|')))
  if (unique.length) clauses.push(...(input.mode === 'all' ? unique.map(quote) : [quote(unique.join('|'))]))
  const text = clauses.join(' ')
  return { text, omitted: [...new Set(omitted)], ignoredAffixBounds, error: !text ? 'empty' : text.length > 250 ? 'long' : '' }
}
