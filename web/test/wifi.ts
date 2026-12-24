// Helpers to run the real client against the real server, through wifi that can go silent: it
// stops delivering but closes nothing. Timings are the real ones,
// so each slow test has its own file: node runs files side by side.
import assert from 'node:assert/strict'
import { spawn, execFileSync, type ChildProcess } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { createServer, connect as dial, type Socket } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { after, before } from 'node:test'
import { connect, type Link } from '../src/net/connection.ts'
import type { RoomState } from '../src/net/protocol.ts'

const dir = mkdtempSync(join(tmpdir(), 'cemantix-'))
let server: ChildProcess
let port = 0

const freePort = () => new Promise<number>((done) => {
  const s = createServer().listen(0, '127.0.0.1', () => {
    const { port } = s.address() as { port: number }
    s.close(() => done(port))
  })
})

export async function until<T>(what: string, check: () => T | undefined | false, ms = 20_000): Promise<T> {
  for (const end = Date.now() + ms; Date.now() < end; await new Promise((r) => setTimeout(r, 20))) {
    const value = check()
    if (value) return value
  }
  throw new Error(`timed out: ${what}`)
}

before(async () => {
  const backend = join(import.meta.dirname, '../../backend')
  execFileSync('go', ['build', '-o', join(dir, 'server'), './cmd/server'], { cwd: backend })
  writeFileSync(join(dir, 'index.html'), 'test')
  port = await freePort()
  server = spawn(join(dir, 'server'), { env: { ...process.env, PORT: String(port), STATIC_DIR: dir }, stdio: 'ignore' })
  let up = false
  while (!up) up = await fetch(`http://127.0.0.1:${port}/`).then(() => true, () => new Promise<false>((r) => setTimeout(r, 50, false)))
  // What connection.ts needs from a browser. All the players share one page.
  const page = Object.assign(new EventTarget(), { hidden: false })
  Object.assign(globalThis, { window: Object.assign(new EventTarget(), { setTimeout, setInterval }), document: page })
})
after(() => {
  server?.kill()
  rmSync(dir, { recursive: true })
})

/** A proxy whose two directions can be muted, without closing anything. */
export async function wifi() {
  const air = { toPhone: true, toServer: true, sockets: new Set<Socket>(), port: 0, close: () => {} }
  const proxy = createServer((phone) => {
    const upstream = dial(port, '127.0.0.1')
    for (const s of [phone, upstream]) {
      air.sockets.add(s)
      s.on('error', () => {})
    }
    // Lost bytes never come back, so a muted connection stays broken.
    let broken = false
    phone.on('data', (d) => { if (!air.toServer) broken = true; if (!broken) upstream.write(d) })
    upstream.on('data', (d) => { if (!air.toPhone) broken = true; if (!broken) phone.write(d) })
    phone.on('close', () => upstream.destroy())
    upstream.on('close', () => { if (!broken) phone.destroy() })
  })
  await new Promise<void>((done) => proxy.listen(0, '127.0.0.1', done))
  air.port = (proxy.address() as { port: number }).port
  air.close = () => { proxy.close(); for (const s of air.sockets) s.destroy() }
  return air
}

export async function sit(air: { port: number }, code?: string) {
  const path = code ? `/api/rooms/${code}/players` : '/api/rooms'
  const seat = await fetch(`http://127.0.0.1:${port}${path}`, { method: 'POST', body: '{}' }).then((r) => r.json())
  const p = { seat, state: undefined as RoomState | undefined, link: 'up' as Link, links: [] as Link[], pending: [] as string[] }
  Object.assign(globalThis, { location: { origin: `http://127.0.0.1:${air.port}` } })
  const link = connect(seat, {
    state: (s) => (p.state = s),
    gone: () => assert.fail('the seat was lost'),
    link: (l) => { if (l !== p.link) p.links.push(l); p.link = l },
    pending: (w) => (p.pending = w),
  })
  await until('first state', () => p.state)
  return Object.assign(p, link)
}
