import assert from 'node:assert/strict'
import { it } from 'node:test'
import { takeSeat } from '../src/net/connection.ts'

it('joining fails with a reason instead of hanging', { timeout: 15_000 }, async (t) => {
  t.mock.method(globalThis, 'fetch', (_: string, { signal }: RequestInit) =>
    new Promise((_, no) => signal!.addEventListener('abort', () => no(signal!.reason))))
  assert.equal(await takeSeat('Léa', '1234'), 'network')
})
