// The state of the app: what the server last said.
import { computed, signal } from '@preact/signals'
import { connect, takeSeat, type JoinError, type Link, type Seat } from './net/connection'
import type { Command, News, RoomState } from './net/protocol'

const SEAT_KEY = 'cemantix.seat'
const NAME_KEY = 'cemantix.name'

export const room = signal<RoomState | null>(null)
export const link = signal<Link>('up')
/** Words typed that the server has not received yet. */
export const pending = signal<string[]>([])
/** True while a seat saved earlier is being taken back. */
export const resuming = signal(false)

/** The latest news, for a few seconds. */
export const headline = signal<News | null>(null)
/** When the next hint is due, on the performance.now() clock. */
export const hintAt = signal<number | null>(null)

export const isHost = computed(() => room.value !== null && room.value.host === room.value.you)

let connection: ReturnType<typeof connect> | null = null

export const send = (command: Command) => connection?.send(command)
export const guess = (word: string) => connection?.guess(word)

const HEADLINE_MS = 5000
let headlineTimer = 0

function tell(before: RoomState | null, next: RoomState) {
  if (next.phase !== 'playing') headline.value = null
  const latest = next.news?.at(-1)
  // What happened before you arrived is not news.
  if (!before || !latest || latest.seq <= (before.news?.at(-1)?.seq ?? 0)) return
  headline.value = latest
  if ((latest.kind === 'hint' && (latest.to?.includes(next.you) ?? true)) || (latest.kind === 'burning' && latest.player !== next.you)) navigator.vibrate?.(120)
  clearTimeout(headlineTimer)
  headlineTimer = window.setTimeout(() => (headline.value = null), HEADLINE_MS)
}

function receive(next: RoomState) {
  tell(room.value, next)
  hintAt.value = next.hintMs ? performance.now() + next.hintMs : null
  if (room.value?.phase === 'playing' && next.phase === 'ended') navigator.vibrate?.(250)
  resuming.value = false
  room.value = next
}

function sit(seat: Seat) {
  localStorage.setItem(SEAT_KEY, JSON.stringify(seat))
  history.replaceState(null, '', `#${seat.code}`)
  connection?.close()
  connection = connect(seat, {
    state: receive,
    gone: forget,
    link: (value) => (link.value = value),
    pending: (words) => (pending.value = words),
  })
}

function forget() {
  connection?.close()
  connection = null
  localStorage.removeItem(SEAT_KEY)
  history.replaceState(null, '', location.pathname)
  room.value = null
  resuming.value = false
  link.value = 'up'
  pending.value = []
  headline.value = null
}

export const savedName = () => localStorage.getItem(NAME_KEY) ?? ''
export const saveName = (name: string) => localStorage.setItem(NAME_KEY, name)

/** Joins the room with that code, or creates one. Returns why it failed. */
export async function play(name: string, code?: string): Promise<JoinError | null> {
  saveName(name)
  const seat = await takeSeat(name, code)
  if (typeof seat === 'string') return seat
  sit(seat)
  return null
}

export function leave() {
  send({ type: 'leave' })
  forget()
}

/** The room code in an invitation link such as http://…/#4827. */
export const invitedTo = () => /^#(\d{4})$/.exec(location.hash)?.[1]

/** Takes the saved seat back after a reload, unless invited elsewhere. */
export function resume() {
  try {
    const seat: Seat | null = JSON.parse(localStorage.getItem(SEAT_KEY) ?? 'null')
    const invitation = invitedTo()
    if (!seat || (invitation && invitation !== seat.code)) return
    resuming.value = true
    sit(seat)
  } catch {
    localStorage.removeItem(SEAT_KEY)
  }
}
