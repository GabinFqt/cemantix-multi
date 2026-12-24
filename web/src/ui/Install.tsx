import { install, installOffer, refuseInstall } from '../install'
import { IconButton } from './bits'

export function Install() {
  const offer = installOffer.value
  if (!offer) return null
  return (
    <aside class="install">
      <img src="/icon-192.png" alt="" width="48" height="48" />
      <div>
        <b>Le jeu sur ton écran d’accueil</b>
        {offer === 'button' ? (
          <p>Il s’ouvre comme une appli.</p>
        ) : (
          <p>
            Touche Partager <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 15V3M8 7l4-4 4 4M7 11H5v10h14V11h-2" /></svg>{' '}
            (ou d’abord •••), puis « Sur l’écran d’accueil ».
          </p>
        )}
      </div>
      <IconButton icon="close" label="Ne plus proposer" onClick={refuseInstall} />
      {offer === 'button' && <button type="button" class="plain" onClick={install}>Installer</button>}
    </aside>
  )
}
