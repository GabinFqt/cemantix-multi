import { useEffect } from 'preact/hooks'

/** Keeps the screen on while active, where the browser allows it. */
export function useWakeLock(active: boolean) {
  useEffect(() => {
    if (!active || !('wakeLock' in navigator)) return
    let lock: WakeLockSentinel | undefined
    let done = false
    const request = async () => {
      if (document.hidden) return
      try {
        const next = await navigator.wakeLock.request('screen')
        if (done) next.release()
        else lock = next
      } catch {
        // Refused, for instance in battery saver: the game works without it.
      }
    }
    request()
    document.addEventListener('visibilitychange', request) // the lock is lost when hidden
    return () => {
      done = true
      document.removeEventListener('visibilitychange', request)
      lock?.release()
    }
  }, [active])
}
