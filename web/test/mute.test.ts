import assert from 'node:assert/strict'
import { it } from 'node:test'
import { sit, until, wifi } from './wifi.ts'

it('a word typed while the server cannot answer is not lost', { timeout: 40_000 }, async (t) => {
  const air = await wifi()
  const me = await sit(air)
  t.after(() => { me.close(); air.close() })
  me.send({ type: 'start' })
  await until('game', () => me.state!.phase === 'playing')
  me.guess('maison')
  await until('first word', () => me.state!.tries?.length === 1)
  assert.deepEqual(me.pending, [])

  air.toPhone = false // what happened at home: requests arrive, answers do not
  me.guess('voiture')
  assert.deepEqual(me.pending, ['voiture'])
  await until('the page notices', () => me.link === 'retrying', 12_000)
  me.guess('soleil') // the player goes on typing

  air.toPhone = true
  await until('both words', () => me.state!.tries?.length === 3)
  assert.deepEqual(me.pending, [])
  assert.equal(me.link, 'up')
  assert.equal(me.state!.last!.status, 'scored', '"voiture" had arrived: it must not count as a repeat')
})
