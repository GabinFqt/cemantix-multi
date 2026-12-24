import { defineConfig } from 'vite'

const server = 'http://localhost:5556'

export default defineConfig({
  server: { host: true, proxy: { '/api': server, '/ws': { target: server, ws: true } } },
})
