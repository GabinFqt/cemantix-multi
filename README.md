# Cémantix Multi

Un mot secret, tout le monde cherche en même temps. Plus ton mot a un sens proche, plus ça chauffe. Le premier qui trouve gagne.

Pour jouer : <https://cemantix.gab1.fr>

- De 1 à 12 joueurs, sur téléphone ou sur ordinateur, sans compte ni installation.
- Le jeu propose de s'installer sur l'écran d'accueil du téléphone (en HTTPS seulement).
- Un joueur crée un salon à 4 chiffres, les autres scannent le QR code ou tapent le code.
- Pendant la partie, chacun voit où en sont les autres, mais pas leurs mots. Les exploits sont annoncés en direct.
- Des indices aident ceux qui sont derrière : deux mots, à mi-chemin entre leur meilleur mot et celui du premier, jamais au-dessus. Si tout le monde est perdu ou à égalité, chacun reçoit le même mot. Ensuite, pour tous : le nombre de lettres, puis une devinette. Toutes les 3 minutes, toutes les 90 secondes ou jamais, au choix du créateur du salon.

## Lancer le jeu

Il faut Go 1.24 et Node 22 (ou plus récents).

```bash
./play.sh
```

Le script construit le jeu, affiche un QR code et lance le serveur sur <http://localhost:5556>. Les téléphones doivent être sur le même wifi. `PORT` change le port, `STATIC_DIR` le dossier de l'interface compilée.

Pour travailler sur l'interface, laisse le serveur tourner et lance `npm run dev` dans `web/`.

Avec Docker : `docker compose up -d --build`.

## Le mettre en ligne

Sur un serveur avec Docker, Nginx et certbot (remplace `cemantix.gab1.fr` par ton domaine dans `deploy/`) :

```bash
git clone https://github.com/GabinFqt/cemantix-multi.git && cd cemantix-multi
docker compose up -d --build   # le jeu, sur 127.0.0.1:5556
sudo ./deploy/nginx.sh         # le site public en HTTPS
```

Ensuite, `./deploy.sh` met à jour. Les salons sont gardés en mémoire : une mise à jour efface les parties en cours.

## Lire un score

- **La température** : la proximité de sens entre ton mot et le mot secret, sur 100°.
- **Le ‰** : le rang parmi les 1000 mots les plus proches. 999 ‰ est le plus proche de tous, 1000 ‰ le mot lui-même. Toutes les formes d'un mot (pluriel, féminin, conjugaison) ont le même rang et la même température : ceux de la forme la plus proche.

## Vérifier

```bash
./test.sh
```

Les règles, les salons et le serveur sont testés en Go. `web/test/` fait jouer la vraie interface réseau contre le vrai serveur, à travers un wifi qui se tait sans prévenir : aucun mot ne doit être perdu ni compté deux fois.

## Si la connexion saute

Le jeu détecte un wifi muet en 8 secondes environ, l'affiche, réessaie tout seul et renvoie les mots en attente. Si ça dure, le serveur écrit `no longer answers, check the wifi` : certaines box laissent passer les demandes des téléphones vers l'ordinateur, mais pas les réponses. Coupe et réactive le wifi de l'ordinateur, branche-le en Ethernet, ou utilise le partage de connexion d'un téléphone.

## Organisation

```
backend/
  cmd/server/        démarrage
  cmd/words/         fabrique words.bin, utile seulement pour changer le vocabulaire
  internal/game/     les mots et leurs distances, sans réseau
  internal/room/     les salons : joueurs, essais, victoire, ce que chacun a le droit de voir
  internal/server/   HTTP, WebSocket et fichiers statiques
web/src/             l'interface (Preact), un fichier par écran dans screens/
```

Les mots à deviner sont dans `backend/internal/game/secrets.txt` : ajoute ou retire ce que tu veux, puis relance. Les liens évidents que le modèle ne voit pas (« serveur » et « restaurant ») sont ajoutés à la main dans `links.txt`. Les devinettes sont dans `riddles.txt`, à côté : un mot sans devinette donne sa première lettre.

## Sources et licences

Projet non officiel, sans lien avec [Cémantix](https://cemantix.certitudes.org), le jeu d'enigmatix dont vient le principe.

Le code est sous licence [MIT](LICENSE). `backend/internal/game/words.bin` est sous licence [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/deed.fr) : il est dérivé, par `backend/cmd/words`, de ces deux sources (mots communs aux deux, vecteurs réduits à 8 bits).

- Vecteurs de mots : [frWac](https://fauconnier.github.io/#data) (`frWac_non_lem_no_postag_no_phrase_200_cbow_cut100`), Jean-Philippe Fauconnier, [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).
- Dictionnaire : [Lexique 3.83](http://www.lexique.org), Boris New et Christophe Pallier, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/deed.fr).
