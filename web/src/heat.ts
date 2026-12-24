import type { Closeness } from './net/protocol'

export type Heat = 0 | 1 | 2 | 3 | 4

export const HEAT_COLORS = ['#bfe0f2', '#a5dccb', '#ffd45c', '#ff9a4d', '#f4583f'] as const
export const HEAT_NAMES = ['Glacial', 'Frais', 'Tiède', 'Chaud', 'Brûlant'] as const

/** The top 1000 is what matters; the temperature only tells apart what is outside. */
export function heat(c: Closeness | undefined): Heat {
  if (!c) return 0
  if (c.rank >= 950) return 4
  if (c.rank >= 700) return 3
  if (c.rank > 0) return 2
  return c.temp >= 15 ? 1 : 0
}
