import '@fontsource-variable/bricolage-grotesque/wght.css'
import './styles.css'
import { render } from 'preact'
import { useEffect } from 'preact/hooks'
import { heat, HEAT_COLORS } from './heat'
import { End } from './screens/End'
import { Home } from './screens/Home'
import { Lobby } from './screens/Lobby'
import { Play } from './screens/Play'
import { link, resume, resuming, room } from './store'
import { useWakeLock } from './useWakeLock'

function Screen() {
  const state = room.value
  if (!state) return resuming.value ? <main class="home"><p>On retrouve ta partie…</p></main> : <Home />
  if (state.phase === 'lobby') return <Lobby room={state} />
  if (state.phase === 'ended') return <End room={state} />
  return <Play room={state} />
}

/** The whole page warms up with your best word. */
function theme() {
  const state = room.value
  if (state?.phase === 'playing') return HEAT_COLORS[heat(state.tries?.[0])]
  return state?.result?.winner ? HEAT_COLORS[4] : HEAT_COLORS[0]
}

function App() {
  const color = theme()
  useWakeLock(room.value?.phase === 'playing')
  useEffect(() => {
    document.documentElement.style.setProperty('--heat', color)
    document.querySelector('meta[name=theme-color]')?.setAttribute('content', color)
  }, [color])
  useEffect(() => window.scrollTo(0, 0), [room.value?.phase])
  return (
    <>
      <Screen />
      {link.value === 'retrying' && room.value?.phase !== 'playing' && <p class="banner" role="status">Connexion perdue, on réessaie…</p>}
      {link.value === 'elsewhere' && (
        <button type="button" class="banner" onClick={resume}>Tu joues dans un autre onglet. Touche ici pour reprendre la partie.</button>
      )}
    </>
  )
}

// A new invitation opened in the installed app only changes the hash.
window.addEventListener('hashchange', () => location.reload())

resume()
render(<App />, document.getElementById('app')!)
