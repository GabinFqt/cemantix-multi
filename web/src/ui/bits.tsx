// Small drawings and controls used on several screens.
import type { ComponentChildren } from 'preact'
import { heat, HEAT_COLORS } from '../heat'
import type { Closeness, Player } from '../net/protocol'

// Dark enough for white letters.
const PLAYER_COLORS = [
  '#c22f2f', '#1f4fc4', '#0f766e', '#7a3fb8', '#b4460b', '#be185d',
  '#475569', '#166534', '#7c4a1e', '#0e6d92', '#86198f', '#4d5b0d',
]

export const Badge = ({ player }: { player: Player }) => (
  <span class="badge" style={{ background: PLAYER_COLORS[player.color % PLAYER_COLORS.length] }} aria-hidden="true">
    {[...player.name][0]?.toUpperCase()}
  </span>
)

/** How far up the top 1000 a word is. */
export const Gauge = ({ of }: { of?: Closeness }) => (
  <span class="gauge" aria-hidden="true">
    <i style={{ width: `${(of?.rank ?? 0) / 10}%`, background: HEAT_COLORS[heat(of)] }} />
  </span>
)

const ICONS = {
  back: 'M15 4 7 12l8 8',
  go: 'M4 12h15M13 5l7 7-7 7',
  close: 'M5 5l14 14M19 5 5 19',
}

type IconButtonProps = { icon: keyof typeof ICONS; label: string; onClick?: () => void; type?: 'submit'; disabled?: boolean }

export const IconButton = ({ icon, label, type, ...rest }: IconButtonProps) => (
  <button {...rest} type={type ?? 'button'} class="icon" aria-label={label}>
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d={ICONS[icon]} /></svg>
  </button>
)

type BigButtonProps = { onClick?: () => void; disabled?: boolean; children: ComponentChildren }

export const BigButton = (props: BigButtonProps) => <button type="button" {...props} class="big" />
