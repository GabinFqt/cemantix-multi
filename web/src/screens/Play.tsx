import type { TargetedSubmitEvent } from 'preact'
import { useEffect, useRef, useState } from 'preact/hooks'
import { heat, HEAT_COLORS, HEAT_NAMES } from '../heat'
import type { Closeness, Hint, News, Player, RoomState, Try } from '../net/protocol'
import { guess, headline, hintAt, isHost, leave, link, pending, send } from '../store'
import { degrees, plural } from '../text'
import { Badge, Gauge, IconButton } from '../ui/bits'

export function Play({ room }: { room: RoomState }) {
  const tries = room.tries ?? []
  const last = room.last
  const latest = last && last.status !== 'unknown' ? tries.find((t) => t.word === last.word) : undefined

  return (
    <main class="play">
      <header>
        <Quit />
        <Headline room={room} />
        <span>{plural(tries.length, 'essai')}</span>
      </header>
      <Rivals room={room} />
      <Hints hints={room.hints ?? []} />
      <div class="entry">
        <GuessForm />
        {/* Here and not at the bottom, where the phone's keyboard would hide it. */}
        {(link.value === 'retrying' || pending.value.length > 0) && <Waiting />}
        {/* Keyed so that each answer is announced, and animated, again. */}
        <div class="answer" role="status" key={last?.seq}>
          {!last && <p>Propose un premier mot, au hasard.</p>}
          {last?.status === 'unknown' && <p>Je ne connais pas « {last.word} ».</p>}
          {last?.status === 'repeated' && <p>Tu as déjà essayé « {last.word} ».</p>}
          {latest && <Row t={latest} />}
        </div>
      </div>
      {tries.length > 0 && (
        <ol class="tries">
          {tries.map((t) => <li key={t.n} class={t === latest ? 'latest' : ''}><Row t={t} /></li>)}
        </ol>
      )}
    </main>
  )
}

/** The room's name gives way to the news for a few seconds. */
function Headline({ room }: { room: RoomState }) {
  const news = headline.value
  return (
    <div class="headline" role="status">
      {news ? <p key={news.seq}>{describe(news, room)}</p> : <h1>Salon {room.code}</h1>}
    </div>
  )
}

function describe(news: News, room: RoomState) {
  if (news.kind === 'noHint') return 'Pas besoin d’indice, vous brûlez !'
  if (news.kind === 'hint') {
    if (!news.to) return 'Nouvel indice !'
    if (news.to.includes(room.you)) return 'Un coup de pouce pour toi !'
    const names = room.players.filter((p) => news.to?.includes(p.id)).map((p) => p.name)
    return `Coup de pouce pour ${names.length > 2 ? `${names.length} joueurs` : names.join(' et ')}`
  }
  const you = news.player === room.you
  const name = you ? 'Tu' : (room.players.find((p) => p.id === news.player)?.name ?? 'Quelqu’un')
  if (news.kind === 'lead') return `${name} ${you ? 'prends' : 'prend'} la tête : ${news.rank} ‰`
  return `${name} ${news.kind === 'hot' ? (you ? 'chauffes' : 'chauffe') : you ? 'brûles' : 'brûle'} : ${news.rank} ‰`
}

function Hints({ hints }: { hints: Hint[] }) {
  if (hints.length === 0 && hintAt.value === null) return null
  return (
    <ul class="hints" aria-label="Indices">
      {hints.map((h) => (
        <li key={h.kind === 'word' ? h.score.word : h.kind} class={h.kind} style={h.kind === 'word' ? { background: HEAT_COLORS[heat(h.score)] } : undefined}>
          {h.kind === 'word' && <><b>{h.score.word}</b> {h.score.rank} ‰</>}
          {h.kind === 'length' && <><b>{h.length}</b> lettres</>}
          {h.kind === 'riddle' && <>« {h.riddle.replace(/ ([?!:;])/g, '\u00a0$1')} »</>}
          {h.kind === 'initial' && <>commence par <b>{h.initial}</b></>}
        </li>
      ))}
      {hintAt.value !== null && <Countdown to={hintAt.value} />}
    </ul>
  )
}

function Countdown({ to }: { to: number }) {
  const [, tick] = useState(0)
  useEffect(() => {
    const timer = setInterval(() => tick((n) => n + 1), 500)
    return () => clearInterval(timer)
  }, [])
  const s = Math.max(0, Math.ceil((to - performance.now()) / 1000))
  return <li class="countdown">Indice dans {Math.floor(s / 60)}:{String(s % 60).padStart(2, '0')}</li>
}

function Waiting() {
  const words = pending.value.map((w) => `« ${w} »`).join(', ')
  return (
    <p class="lost" role="status">
      {link.value !== 'retrying' ? `Envoi de ${words}…`
        : words ? `Connexion perdue, on réessaie. ${words} partira dès qu’elle revient.`
        : 'Connexion perdue, on réessaie…'}
    </p>
  )
}

function GuessForm() {
  const [word, setWord] = useState('')
  const input = useRef<HTMLInputElement>(null)
  function submit(e: TargetedSubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    if (word.trim()) {
      guess(word.trim())
      setWord('')
    }
    input.current?.focus() // keeps the phone's keyboard open
  }
  return (
    <form class="field" onSubmit={submit}>
      <input ref={input} aria-label="Ton mot" placeholder="Ton mot" value={word} maxLength={30} autofocus
        autocomplete="off" autocapitalize="none" autocorrect="off" spellcheck={false} enterkeyhint="send"
        onInput={(e) => setWord(e.currentTarget.value)} />
      <IconButton icon="go" type="submit" label="Essayer ce mot" />
    </form>
  )
}

const Row = ({ t }: { t: Try }) => (
  <div class="try">
    <small>{t.n}</small>
    <b>{t.word}</b>
    <span class="temp">{degrees(t.temp)}</span>
    <Gauge of={t} />
    <span class="rank">{t.rank > 0 ? `${t.rank} ‰` : HEAT_NAMES[heat(t)]}</span>
  </div>
)

const closer = (a?: Closeness, b?: Closeness) => (b?.rank ?? -1) - (a?.rank ?? -1) || (b?.temp ?? -101) - (a?.temp ?? -101)

/** Everybody's best word so far, without the word. */
function Rivals({ room }: { room: RoomState }) {
  if (room.players.length < 2) return null
  return (
    <ul class="rivals" aria-label="Où en est chacun">
      {[...room.players].sort((a, b) => closer(a.best, b.best)).map((p) => <Rival key={p.id} player={p} you={p.id === room.you} />)}
    </ul>
  )
}

const Rival = ({ player, you }: { player: Player; you: boolean }) => (
  <li class={player.online ? '' : 'offline'}>
    <Badge player={player} />
    <b>{you ? 'Toi' : player.name}</b>
    <span>{!player.best ? '–' : player.best.rank > 0 ? `${player.best.rank} ‰` : degrees(player.best.temp)}</span>
    <Gauge of={player.best} />
  </li>
)

/** Reveals the word to everybody if you are the host, or else just leaves. */
function Quit() {
  const host = isHost.value
  const quit = () => {
    if (!confirm(host ? 'Arrêter la partie et dévoiler le mot à tout le monde ?' : 'Quitter la partie ?')) return
    if (host) send({ type: 'giveUp' })
    else leave()
  }
  return <IconButton icon="close" label={host ? 'Arrêter et dévoiler le mot' : 'Quitter la partie'} onClick={quit} />
}
