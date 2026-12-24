#!/bin/sh
# Construit le jeu, affiche le QR code et lance le serveur sur le réseau local.
set -e
cd "$(dirname "$0")"
export PORT="${PORT:-5556}"
(cd web && { [ -d node_modules ] || npm ci; } && npm run build)
(cd backend && go build -o bin/server ./cmd/server)
(cd web && node scripts/qr.mjs)
# La veille du Mac couperait tout le monde : on l'empêche tant que le serveur tourne.
command -v caffeinate >/dev/null && caffeinate -i -w $$ &
cd backend && exec ./bin/server
