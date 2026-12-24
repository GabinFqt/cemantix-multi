import { it } from 'node:test'
import { sit, until, wifi } from './wifi.ts'

it('a clean cut reconnects at once', { timeout: 20_000 }, async (t) => {
  const air = await wifi()
  const me = await sit(air)
  t.after(() => { me.close(); air.close() })
  for (const s of air.sockets) s.destroy()
  await until('cut', () => me.links.includes('retrying'))
  await until('back', () => me.link === 'up', 3000)
})
