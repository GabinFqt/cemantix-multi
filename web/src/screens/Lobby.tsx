import { useEffect, useState } from 'preact/hooks'
import type { Pace, Player, RoomState } from '../net/protocol'
import { isHost, leave, saveName, send } from '../store'
import { paceName, paceText, plural } from '../text'
import { Badge, BigButton, IconButton } from '../ui/bits'

export function Lobby({ room }: { room: RoomState }) {
  return (
    <main class="lobby">
      <Invitation code={room.code} />
      <section>
        <h2>{plural(room.players.length, 'joueur')}</h2>
        <ul class="players">
          {room.players.map((p) => <PlayerCard key={p.id} player={p} you={p.id === room.you} />)}
        </ul>
        <fieldset class="paces" disabled={!isHost.value}>
          <legend>Les indices</legend>
          {(['none', 'normal', 'fast'] as Pace[]).map((pace) => (
            <label key={pace} class={pace === room.pace ? 'on' : ''}>
              <input type="radio" name="pace" checked={pace === room.pace} onChange={() => send({ type: 'setPace', pace })} />
              {paceName[pace]}
            </label>
          ))}
        </fieldset>
        <p>{paceText[room.pace]}</p>
        <p>Le mot secret est un nom commun, le même pour tous. Les accents sont facultatifs. Personne ne voit tes mots pendant la partie.</p>
        {isHost.value ? (
          <BigButton onClick={() => send({ type: 'start' })}>Lancer la partie</BigButton>
        ) : (
          <p class="waiting">{room.players.find((p) => p.id === room.host)?.name} va lancer la partie…</p>
        )}
      </section>
    </main>
  )
}

/** The address of this site for the other devices of the house. */
function useOrigin() {
  const [origin, setOrigin] = useState(location.origin)
  useEffect(() => {
    if (!['localhost', '127.0.0.1'].includes(location.hostname)) return
    fetch('/api/lan')
      .then((res) => res.json())
      .then(({ host }) => host && setOrigin(`http://${host}:${location.port}`))
      .catch(() => {}) // the link still works on this machine
  }, [])
  return origin
}

function Invitation({ code }: { code: string }) {
  const [copied, setCopied] = useState(false)
  const [qr, setQr] = useState({ path: '', size: 25 })
  const link = `${useOrigin()}/#${code}`

  useEffect(() => {
    let current = true
    // Only this screen needs the QR code library.
    import('uqr').then(({ encode }) => {
      const { data, size } = encode(link, { border: 0 })
      const path = data.map((row, y) => row.map((on, x) => (on ? `M${x} ${y}h1v1h-1z` : '')).join('')).join('')
      if (current) setQr({ path, size })
    })
    return () => void (current = false)
  }, [link])

  async function share() {
    try {
      if (navigator.share) return await navigator.share({ title: 'Cémantix Multi', text: `Rejoins mon salon, code ${code}`, url: link })
      await navigator.clipboard.writeText(link)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      // The player closed the share sheet, or the browser refused: the code is on screen anyway.
    }
  }

  return (
    <header class="invitation">
      <IconButton icon="back" label="Quitter le salon" onClick={leave} />
      <div>
        <h1><span>Salon</span> {code}</h1>
        {/* Browsers only allow sharing and copying over HTTPS or on localhost. */}
        {window.isSecureContext && <button type="button" class="plain" onClick={share}>{copied ? 'Lien copié' : 'Envoyer le lien'}</button>}
      </div>
      <svg class="qr" viewBox={`-3 -3 ${qr.size + 6} ${qr.size + 6}`} role="img" aria-label="QR code pour rejoindre le salon"><path d={qr.path} /></svg>
    </header>
  )
}

const PlayerCard = ({ player, you }: { player: Player; you: boolean }) => (
  <li class={player.online ? '' : 'offline'}>
    <Badge player={player} />
    {you ? <NameInput name={player.name} /> : <b>{player.name}</b>}
    <span>{!player.online ? 'Absent' : player.wins > 0 ? plural(player.wins, 'victoire') : you ? 'Toi' : ''}</span>
  </li>
)

function NameInput({ name }: { name: string }) {
  const rename = (el: HTMLInputElement) => {
    const next = el.value.trim()
    if (next && next !== name) {
      saveName(next)
      send({ type: 'rename', name: next })
    } else el.value = name
  }
  return (
    <input aria-label="Ton prénom" maxLength={14} defaultValue={name} key={name} autocomplete="off"
      onBlur={(e) => rename(e.currentTarget)} onKeyDown={(e) => e.key === 'Enter' && e.currentTarget.blur()} />
  )
}
