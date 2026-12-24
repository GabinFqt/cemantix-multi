// Prints the address of the game on the local network, with its QR code.
import { networkInterfaces } from 'node:os'
import { renderUnicodeCompact } from 'uqr'

const port = process.env.PORT || 5556
const host = Object.values(networkInterfaces()).flat()
  .find((a) => a.family === 'IPv4' && !a.internal && /^(192\.168|10|172\.(1[6-9]|2\d|3[01]))\./.test(a.address))?.address
if (!host) {
  console.log('Pas de réseau local : connecte cet ordinateur au wifi.')
  process.exit()
}
const url = `http://${host}:${port}`
// The library draws the light squares: white on black, whatever the terminal's colours.
const lines = renderUnicodeCompact(url, { border: 2 }).split('\n')
console.log('\n' + lines.map((l) => `  \x1b[97;40m${l}\x1b[0m`).join('\n') + `\n\n  ${url}  (même wifi)\n`)
