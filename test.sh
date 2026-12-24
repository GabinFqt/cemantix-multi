#!/bin/sh
# Lance toutes les vérifications, en parallèle. Compter une vingtaine de secondes.
cd "$(dirname "$0")"
[ -d web/node_modules ] || (cd web && npm ci) || exit 1
(cd backend && go vet ./... && go test -race ./... && go test -run Links ./internal/game -links) & a=$!
(cd web && npm run -s check) & b=$!
(cd web && npm run -s test) & c=$!
status=0
for job in $a $b $c; do wait $job || status=1; done
[ $status = 0 ] && echo "Tout est bon." || echo "Il y a des échecs, voir plus haut."
exit $status
