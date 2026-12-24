// Messages exchanged with the server. Mirrors backend/internal/room/view.go.

/** Rank 1000 is the secret word, 999 the closest one, 0 is beyond the top 1000. */
export type Closeness = { temp: number; rank: number }
export type Score = Closeness & { word: string }
/** A scored guess. n counts from 1, in the order they were made. */
export type Try = Score & { n: number }

export type Player = {
  id: string
  name: string
  color: number
  online: boolean
  wins: number
  tries: number
  best?: Closeness
}

/** What became of the last word sent. */
export type Attempt = { seq: number; status: 'scored' | 'repeated' | 'unknown'; word: string }

export type Result = {
  secret: string
  /** Absent if the host gave up. */
  winner?: string
  name?: string
  tries?: number
  seconds: number
  closest: Score[]
  boards: { player: string; best: Try[] }[]
  /** How many hints the winner got. */
  hints?: number
  awards: Award[]
}

export type Award = { player: string; name: string } & (
  | { kind: 'tries'; value: number }
  | { kind: 'comeback'; word: string; value: number }
  | { kind: 'furthest'; word: string; temp: number }
)

/** How often hints come: never, every 3 minutes, or every 90 seconds. */
export type Pace = 'none' | 'normal' | 'fast'

export type Hint =
  | { kind: 'word'; score: Score }
  | { kind: 'length'; length: number }
  | { kind: 'riddle'; riddle: string }
  | { kind: 'initial'; initial: string }

/** One line about the game. seq grows, even from one game to the next. */
/** Without 'to', a hint is for everybody. */
export type News = { seq: number } & ({ kind: 'hint'; to?: string[] } | { kind: 'noHint' } | { kind: 'lead' | 'hot' | 'burning'; player: string; rank: number })

export type RoomState = {
  type: 'state'
  code: string
  phase: 'lobby' | 'playing' | 'ended'
  you: string
  host: string
  players: Player[]
  /** Yours only, the closest first. */
  tries?: Try[]
  last?: Attempt
  result?: Result
  pace: Pace
  hints?: Hint[]
  /** Time until the next hint, when this message left. Absent if there is none. */
  hintMs?: number
  news?: News[]
  /** Id of the last guess of yours that arrived. */
  acked: number
}

export type ServerMessage = RoomState | { type: 'gone' } | { type: 'beat' }

export type Command =
  | { type: 'leave' | 'start' | 'giveUp' | 'toLobby' }
  | { type: 'rename'; name: string }
  | { type: 'setPace'; pace: Pace }
  | { type: 'guess'; word: string; id: number }
