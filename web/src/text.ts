// French wording shared by several screens.
import type { Pace } from './net/protocol'

export const plural = (n: number, word: string) => `${n} ${word}${n > 1 ? 's' : ''}`

export const paceName: Record<Pace, string> = { none: 'Aucun', normal: 'Normal', fast: 'Rapide' }
export const paceText: Record<Pace, string> = {
  none: 'Aucun indice : débrouillez-vous.',
  normal: 'Pour tout le monde : un mot tiède à 3 min, un mot chaud à 6, le nombre de lettres à 9, la première lettre à 12.',
  fast: 'Pour tout le monde : un mot tiède à 1 min 30, un mot chaud à 3 min, le nombre de lettres à 4 min 30, la première lettre à 6.',
}

export const degrees = (temp: number) => `${temp.toFixed(1).replace('.', ',').replace('-', '−')}°`

export function duration(seconds: number) {
  const minutes = Math.floor(seconds / 60)
  return minutes ? `${minutes} min ${String(seconds % 60).padStart(2, '0')}` : plural(seconds, 'seconde')
}
