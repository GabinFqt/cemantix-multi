#!/bin/sh
# Met le jeu en ligne derrière Nginx, en HTTPS. À lancer sur le serveur :
#   sudo ~/cemantix-multi/deploy/nginx.sh
# On peut le relancer après un changement de nginx.conf.
set -e
domain=cemantix.gab1.fr
site=/etc/nginx/sites-available/$domain
link=/etc/nginx/sites-enabled/$domain
[ "$(id -u)" = 0 ] || { echo "Lance ce script avec sudo."; exit 1; }

old=""
if [ -f "$site" ]; then old=$(mktemp); cp "$site" "$old"; fi
cp "$(dirname "$0")/nginx.conf" "$site"
ln -sf "$site" "$link"

# Une erreur ici ne doit pas gêner les autres sites : on revient en arrière.
if ! nginx -t; then
    if [ -n "$old" ]; then cp "$old" "$site"; else rm -f "$site" "$link"; fi
    echo "Configuration refusée, rien n'a changé."
    exit 1
fi
systemctl reload nginx
certbot --nginx -d "$domain" --redirect --keep-until-expiring --non-interactive
echo "En ligne : https://$domain"
