#!/bin/sh
# Met à jour le jeu sur le serveur. Les parties en cours sont perdues.
set -e
cd "$(dirname "$0")"
git pull --ff-only
docker compose up -d --build
docker compose ps
