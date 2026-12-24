// Offers to put the game on the phone's home screen.
import { signal } from '@preact/signals'

/** Chrome's own event, which TypeScript does not know. */
type InstallEvent = Event & { prompt: () => Promise<unknown> }

const REFUSED_KEY = 'cemantix.noInstall'

const installed = matchMedia('(display-mode: standalone)').matches || 'standalone' in navigator && navigator.standalone === true
// iPads pretend to be Macs, but no Mac has a touch screen.
const isApple = /iPhone|iPad|iPod/.test(navigator.userAgent) || (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1)

/** 'button': the browser can install. 'manual': an iPhone, where only the user can. */
export const installOffer = signal<'button' | 'manual' | null>(null)

let event: InstallEvent | undefined

if (!installed && !localStorage.getItem(REFUSED_KEY)) {
  if (isApple) installOffer.value = 'manual'
  window.addEventListener('beforeinstallprompt', (e) => {
    if (!matchMedia('(pointer: coarse)').matches) return // computers keep the browser's own button
    e.preventDefault()
    event = e as InstallEvent
    installOffer.value = 'button'
  })
  window.addEventListener('appinstalled', () => (installOffer.value = null))
}

export function install() {
  installOffer.value = null // the event works only once
  event?.prompt()
}

export function refuseInstall() {
  installOffer.value = null
  localStorage.setItem(REFUSED_KEY, '1')
}
