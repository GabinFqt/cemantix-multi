import type { TargetedSubmitEvent } from 'preact'
import { useState } from 'preact/hooks'
import { HEAT_COLORS } from '../heat'
import type { JoinError } from '../net/connection'
import { invitedTo, play, savedName } from '../store'
import { BigButton, IconButton } from '../ui/bits'
import { Install } from '../ui/Install'

const ERRORS: Record<JoinError, string> = {
  notFound: 'Aucun salon avec ce code.',
  full: 'Ce salon est complet.',
  busy: 'Trop de demandes en ce moment, réessaie dans une minute.',
  network: 'Le serveur ne répond pas. Vérifie ta connexion.',
}

export function Home() {
  const [invitation, setInvitation] = useState(invitedTo())
  const [name, setName] = useState(savedName())
  const [code, setCode] = useState('')
  const [error, setError] = useState<JoinError | null>(null)
  const [busy, setBusy] = useState(false)

  async function go(code?: string) {
    setBusy(true)
    const failure = await play(name.trim(), code)
    setBusy(false)
    setError(failure)
    if (failure === 'notFound') setInvitation(undefined)
  }

  function join(e: TargetedSubmitEvent<HTMLFormElement>) {
    e.preventDefault()
    if (code.length === 4) go(code)
  }

  return (
    <main class="home">
      <header>
        <h1>Cémantix Multi</h1>
        <p>Un mot secret, tout le monde cherche. Plus ton mot a un sens proche, plus ça chauffe. Le premier qui trouve gagne.</p>
      </header>
      <div class="actions">
        {error && <p class="error" role="alert">{ERRORS[error]}</p>}
        <label class="field">
          <span>Ton prénom</span>
          <input value={name} maxLength={14} autocomplete="given-name" enterkeyhint="done"
            onInput={(e) => setName(e.currentTarget.value)} onKeyDown={(e) => e.key === 'Enter' && e.currentTarget.blur()} />
        </label>
        {invitation ? (
          <>
            <BigButton onClick={() => go(invitation)} disabled={busy}>Rejoindre le salon {invitation}</BigButton>
            <button type="button" class="link" onClick={() => setInvitation(undefined)}>Autre salon</button>
          </>
        ) : (
          <>
            <BigButton onClick={() => go()} disabled={busy}>Créer un salon</BigButton>
            <form class="field" onSubmit={join}>
              <label for="code">J’ai un code</label>
              <input id="code" class="code" inputMode="numeric" autocomplete="off" maxLength={4} placeholder="0000" value={code}
                onInput={(e) => setCode((e.currentTarget.value = e.currentTarget.value.replace(/\D/g, '')))} />
              <IconButton icon="go" type="submit" label="Rejoindre" disabled={busy || code.length !== 4} />
            </form>
            <Install />
          </>
        )}
      </div>
      <div class="stripes" aria-hidden="true">{HEAT_COLORS.map((c) => <i key={c} style={{ background: c }} />)}</div>
    </main>
  )
}
