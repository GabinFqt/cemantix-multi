import { it } from 'node:test'
import { sit, until, wifi } from './wifi.ts'

it('a word that never reached the server is sent again', { timeout: 40_000 }, async (t) => {
  const air = await wifi()
  const me = await sit(air)
  t.after(() => { me.close(); air.close() })
  me.send({ type: 'start' })
  await until('game', () => me.state!.phase === 'playing')
  air.toPhone = air.toServer = false
  me.guess('maison')
  await until('the page notices', () => me.link === 'retrying', 12_000)
  air.toPhone = air.toServer = true
  await until('the word', () => me.state!.tries?.length === 1)
})
