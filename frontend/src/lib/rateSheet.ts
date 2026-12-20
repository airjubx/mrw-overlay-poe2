// A value in Exalted Orbs told in another currency, given what one of that
// currency is worth in Exalted Orbs. 0 when the rate is unknown.
export function inUnit(valueEx: number, unitEx: number): number {
  return valueEx > 0 && unitEx > 0 ? valueEx / unitEx : 0
}

// Rates span from a Mirror in Exalted Orbs to a Scroll of Wisdom in Divine
// Orbs: whole numbers when large, two significant digits below one.
export function rateAmount(n: number): string {
  if (!Number.isFinite(n) || n <= 0) return '0'
  if (n >= 1000) return Math.round(n).toLocaleString('en-US')
  if (n >= 100) return n.toFixed(0)
  if (n >= 10) return n.toFixed(1).replace(/\.0$/, '')
  if (n >= 1) return n.toFixed(2).replace(/\.?0+$/, '')
  if (n >= 0.001) return String(Number(n.toPrecision(2)))
  return '<0.001'
}

// The rate as a sentence, turned around when the currency is the cheaper of
// the two: "1 Divine Orb = 20.4 Chaos Orb" reads better than 0.049.
export function rateSentence(name: string, unit: string, amount: number): string {
  if (!(amount > 0)) return ''
  return amount >= 1 ? `1 ${name} = ${rateAmount(amount)} ${unit}` : `1 ${unit} = ${rateAmount(1 / amount)} ${name}`
}
