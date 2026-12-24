// Phones silently stop offering the installation if an icon is missing or has the wrong size.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { test } from 'node:test'

const file = (name: string) => readFileSync(join(import.meta.dirname, '../public', name))
const size = (name: string) => {
  const png = file(name)
  assert.equal(png.toString('latin1', 1, 4), 'PNG', name)
  return `${png.readUInt32BE(16)}x${png.readUInt32BE(20)}`
}

test('phones can install the game', () => {
  const manifest = JSON.parse(file('manifest.json').toString())
  assert.equal(manifest.display, 'standalone')
  for (const icon of manifest.icons) assert.equal(size(icon.src), icon.sizes, icon.src)
  const sizes = manifest.icons.filter((i: { purpose?: string }) => !i.purpose).map((i: { sizes: string }) => i.sizes)
  assert.deepEqual(sizes, ['192x192', '512x512'])
  assert.equal(size('apple-touch-icon.png'), '180x180')
})
