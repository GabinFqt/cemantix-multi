import type { Award, RoomState } from '../net/protocol'
import { isHost, leave, send } from '../store'
import { degrees, duration, plural } from '../text'
import { Badge, BigButton, IconButton } from '../ui/bits'
import { Install } from '../ui/Install'

function describe(a: Award): [title: string, reason: string] {
  switch (a.kind) {
    case 'comeback': return ['la plus belle remontée', `+${a.value} ‰ avec « ${a.word} »`]
    case 'tries': return ['moulin à paroles', `${a.value} essais`]
    case 'furthest': return ['à côté de la plaque', `« ${a.word} », ${degrees(a.temp)}`]
  }
}

export function End({ room }: { room: RoomState }) {
  const { result } = room
  if (!result) return null
  const won = result.winner === room.you
  return (
    <main class="end">
      <header>
        <IconButton icon="close" label="Quitter le salon" onClick={leave} />
        <p>{!result.winner ? 'Personne n’a trouvé. C’était' : won ? 'Gagné ! C’était bien' : `${result.name} a trouvé en premier. C’était`}</p>
        <h1>{result.secret}</h1>
        <p>{result.tries ? `${plural(result.tries, 'essai')} en ${duration(result.seconds)}${result.hints ? `, avec ${plural(result.hints, 'indice')}` : ''}` : `Partie arrêtée après ${duration(result.seconds)}`}</p>
      </header>
      <section>
        {isHost.value ? (
          <>
            <BigButton onClick={() => send({ type: 'start' })}>Nouveau mot</BigButton>
            <button type="button" class="link" onClick={() => send({ type: 'toLobby' })}>Retour au salon</button>
          </>
        ) : (
          <p class="waiting">{room.players.find((p) => p.id === room.host)?.name} va lancer le mot suivant…</p>
        )}
        <h2>Les scores</h2>
        <ul class="scores">
          {[...room.players].sort((a, b) => b.wins - a.wins).map((p) => {
            const best = result.boards.find((b) => b.player === p.id)?.best
            return (
              <li key={p.id} class={p.online ? '' : 'offline'}>
                <Badge player={p} />
                <div>
                  <b>{p.name}</b>
                  <span>{best ? best.map((t) => t.word).join(', ') : p.id === result.winner ? 'Trouvé du premier coup' : 'Aucun mot'}</span>
                </div>
                <strong>{p.wins}</strong>
              </li>
            )
          })}
        </ul>
        <Install />
        {result.awards.length > 0 && (
          <>
            <h2>Les titres</h2>
            <ul class="scores">
              {result.awards.map((a) => {
                const player = room.players.find((p) => p.id === a.player)
                const [title, reason] = describe(a)
                return <li key={a.kind}>{player && <Badge player={player} />}<div><b>{a.name}, {title}</b><span>{reason}</span></div></li>
              })}
            </ul>
          </>
        )}
        <h2>Les mots les plus proches</h2>
        <ol class="closest">
          {result.closest.map((s) => <li key={s.word}><b>{s.word}</b> {degrees(s.temp)}</li>)}
        </ol>
      </section>
    </main>
  )
}
