import type { Command, RoomState, ServerMessage } from './protocol'

export type Seat = { code: string; token: string }
export type JoinError = 'notFound' | 'full' | 'busy' | 'network'

/** The server beats every 3 seconds: past this silence, the connection is dead. */
const SILENCE_MS = 8000
/** A new connection answers at once, or never will. */
const OPENING_MS = 4000
const RETRY_MS = [300, 1000, 2000, 4000]

/** Takes a seat in a room, or opens a new room if there is no code. */
export async function takeSeat(name: string, code?: string): Promise<Seat | JoinError> {
  const giveUp = new AbortController()
  const timer = setTimeout(() => giveUp.abort(), SILENCE_MS)
  try {
    const url = code ? `/api/rooms/${encodeURIComponent(code)}/players` : '/api/rooms'
    const res = await fetch(url, { method: 'POST', body: JSON.stringify({ name }), signal: giveUp.signal })
    const body = await res.json()
    return res.ok ? body : body.error
  } catch {
    return 'network'
  } finally {
    clearTimeout(timer)
  }
}

/** 'elsewhere' means that this seat is now open in another tab or browser. */
export type Link = 'up' | 'retrying' | 'elsewhere'

type Handlers = {
  state: (state: RoomState) => void
  gone: () => void
  link: (link: Link) => void
  /** The words sent that the server has not received yet, as far as we know. */
  pending: (words: string[]) => void
}

type Guess = Extract<Command, { type: 'guess' }>

/** Keeps a WebSocket open for a seat until close() is called. */
export function connect(seat: Seat, on: Handlers) {
  let ws: WebSocket
  let retries = 0
  let timer = 0
  let heardAt = 0
  let patience = OPENING_MS
  let hiddenAt = 0
  let lastId = 0
  let closed = false
  let taken = false
  let pending: Guess[] = []

  function open() {
    clearTimeout(timer)
    heardAt = Date.now()
    patience = OPENING_MS
    const socket = new WebSocket(`${location.origin.replace(/^http/, 'ws')}/ws`)
    ws = socket
    socket.onopen = () => {
      socket.send(JSON.stringify(seat))
      // The server counts a guess once, even if it had already arrived.
      for (const guess of pending) socket.send(JSON.stringify(guess))
    }
    socket.onmessage = (e) => {
      if (socket !== ws || closed) return
      retries = 0
      heardAt = Date.now()
      patience = SILENCE_MS
      on.link('up')
      const message: ServerMessage = JSON.parse(e.data)
      if (message.type === 'gone') on.gone()
      else if (message.type === 'state') {
        lastId = Math.max(lastId, message.acked)
        settle(message.phase === 'playing' ? pending.filter((g) => g.id > message.acked) : [])
        on.state(message)
      }
    }
    socket.onclose = (e) => {
      if (socket !== ws || closed) return
      // The server only closes cleanly when the seat is taken from elsewhere.
      if (e.code === 1000) {
        taken = true
        return on.link('elsewhere')
      }
      on.link('retrying')
      timer = window.setTimeout(open, RETRY_MS[Math.min(retries++, RETRY_MS.length - 1)])
    }
  }

  function settle(next: Guess[]) {
    if (next.length === pending.length) return
    pending = next
    on.pending(pending.map((g) => g.word))
  }

  function reopen() {
    if (taken) return // or two tabs would fight for the seat
    const old = ws
    open()
    old.close()
  }

  // Bad wifi does not close connections, it just stops delivering: without this
  // the page would look connected and swallow words.
  const watchdog = window.setInterval(() => {
    if (taken || document.hidden || Date.now() - heardAt < patience) return
    on.link('retrying')
    reopen()
  }, 1000)

  // A phone that wakes up may hold a socket that is dead without knowing it.
  function onVisibility() {
    if (document.hidden) hiddenAt = Date.now()
    else if (ws.readyState !== WebSocket.OPEN || Date.now() - hiddenAt > 5000) reopen()
  }

  document.addEventListener('visibilitychange', onVisibility)
  window.addEventListener('online', reopen)
  open()

  return {
    /** Dropped if the connection is down. */
    send(command: Command) {
      if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(command))
    },
    /** Never dropped: kept, and sent again if needed, until the server has it. */
    guess(word: string) {
      // The clock makes ids grow across reloads of the page.
      lastId = Math.max(lastId + 1, Date.now())
      const guess: Guess = { type: 'guess', word, id: lastId }
      settle([...pending, guess])
      if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify(guess))
    },
    close() {
      closed = true
      clearTimeout(timer)
      clearInterval(watchdog)
      document.removeEventListener('visibilitychange', onVisibility)
      window.removeEventListener('online', reopen)
      ws.close()
    },
  }
}
