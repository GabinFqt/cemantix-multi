import assert from 'node:assert/strict'
import { it } from 'node:test'
import { sit, wifi } from './wifi.ts'

it('a quiet game stays connected', { timeout: 20_000 }, async (t) => {
  const air = await wifi()
  const me = await sit(air)
  t.after(() => { me.close(); air.close() })
  await new Promise((r) => setTimeout(r, 10_000)) // longer than the silence allowed
  assert.deepEqual(me.links, [])
})
