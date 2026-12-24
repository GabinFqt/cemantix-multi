// French wording shared by several screens.
import type { Pace } from './net/protocol'

export const plural = (n: number, word: string) => `${n} ${word}${n > 1 ? 's' : ''}`

export const paceName: Record<Pace, string> = { none: 'Aucun', normal: 'Normal', fast: 'Rapide' }
export const paceText: Record<Pace, string> = {
  none: 'Aucun indice : débrouillez-vous.',
  normal: 'À 3 et 6 min, un mot pour aider ceux qui sont derrière, sans les amener devant le premier. Puis pour tous : le nombre de lettres à 9 min, une devinette à 12.',
  fast: 'À 1 min 30 et 3 min, un mot pour aider ceux qui sont derrière, sans les amener devant le premier. Puis pour tous : le nombre de lettres à 4 min 30, une devinette à 6 min.',
}

export const degrees = (temp: number) => `${temp.toFixed(1).replace('.', ',').replace('-', '−')}°`

export function duration(seconds: number) {
  const minutes = Math.floor(seconds / 60)
  return minutes ? `${minutes} min ${String(seconds % 60).padStart(2, '0')}` : plural(seconds, 'seconde')
}
