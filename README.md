# Placard

Ce qu'il reste à la maison, et ce qu'il faut racheter, d'après les tickets de caisse que
Super U envoie par mail, ceux de Carrefour que le foyer transfère, et les fichiers déposés dans l'appli
(factures Le Fourgon, tickets Super U et Carrefour).

Un seul binaire Go : PocketBase comme base de données, les règles métier, le scan des mails et
la PWA React.

## Essayer en cinq minutes

Il faut Go 1.27, Node 22 et `pdftotext` (paquet `poppler-utils`).

```sh
make setup    # télécharge les dépendances et crée go.sum (à commiter)
make demo     # données inventées, sans fournisseur de connexion ni boîte mail
```

Ouvrir http://localhost:8090 avec le mot de passe affiché dans le terminal.

Tester un vrai ticket, sans donner accès à la boîte mail :

```sh
./bin/placard import --dir demo_data mon-ticket.eml
```

Pour un ticket transféré, ajouter devant `ALLOWED_EMAILS=<adresse de l'expéditeur>`.

## Installer pour de vrai

### 1. Réglages
```sh
cp .env.example .env
```
Mettre dans `ALLOWED_EMAILS` les adresses du foyer, les mêmes que dans le groupe Cloudflare.

### 2. Connexion par Cloudflare Access
La connexion passe par Cloudflare Access, qui sert de fournisseur OpenID (ADR 0008). Google
reste la méthode de connexion côté Cloudflare. L'appli peut rester sur le réseau local.

Dans Cloudflare Zero Trust :
1. Créer un Access group avec les adresses du foyer (le même peut ouvrir d'autres applis).
2. Créer une application SaaS, protocole OIDC, une par instance (test, prod), avec PKCE et
   ces URL de redirection :
   - `https://<votre-domaine>/auth/callback`
   - `http://localhost:8090/auth/callback` pour `make run`
   - `http://localhost:5173/auth/callback` pour `make dev-web`
3. Lui donner une policy qui inclut le groupe.

Reporter l'issuer, l'identifiant et le secret de l'application dans `.env`. Ne jamais ajouter
`/api/oauth2-redirect` (ADR 0005). Le serveur doit pouvoir joindre Cloudflare : il lit la
configuration de l'issuer à chaque démarrage.

### 3. Boîte mail
Créer un [mot de passe d'application](https://myaccount.google.com/apppasswords) (la validation
en deux étapes doit être active), puis remplir `IMAP_USER` et `IMAP_PASSWORD`.

Les tickets de Super U arrivent seuls. Carrefour n'en envoie pas : télécharger le PDF, puis l'envoyer
depuis une adresse de `ALLOWED_EMAILS` à la boîte mail suivie de `+tickets`, par exemple
`vous+tickets@gmail.com`. Un ticket par mail, l'objet est inutile. Un mail refusé apparaît avec sa raison
dans Administration, « Tous les tickets ».

Sans passer par la boîte mail : Administration, « Sources de données », puis « Choisir des fichiers ». C'est la seule voie
pour les factures Le Fourgon. L'appli analyse les PDF, et ne charge rien avant validation.

### 4. Démarrer
```sh
APP_VERSION=$(scripts/version.sh) docker compose up -d --build
```
L'appli écoute sur `127.0.0.1:8090` ; le reverse proxy ajoute le HTTPS. Au premier démarrage,
créer le compte administrateur de PocketBase :

```sh
docker compose exec placard placard --dir /data superuser upsert vous@example.com <mot-de-passe>
```

L'admin est sur `/_/`. Si l'appli est publique, réserver ce chemin au réseau interne dans le
reverse proxy.

### 5. Premier import
Administration, « Sources de données », puis le bouton « Chercher les tickets » importe tout l'historique ; la collecte se
suit étape par étape. Les anciens mails de Super U n'ont pas de verdict DMARC et sont refusés : `ACCEPT_WITHOUT_DMARC=1`
dans `.env` accepte ceux que l'enseigne a signés ; une case d'Administration fait de même pour une seule collecte ([ADR 0025](docs/decisions/0025-mails-without-dmarc.md)). Elle repart ensuite toute seule, toutes les heures (`SCAN_CRON`). Ranger ensuite les
libellés, les plus achetés d'abord : les bocaux apparaissent.

**À sauvegarder** : le volume `placard-data`. Il contient toute la base, le secret OIDC et votre `needs.txt`.

### 6. Adapter les familles (facultatif)
Ranger propose une famille par besoin : « croissants », quels que soient la marque, la taille et le magasin. Les
besoins connus sont dans [needs.txt](internal/infrastructure/needs/needs.txt). Pour les changer, créer un
`needs.txt` dans le dossier de données (`/data` avec Docker, `dev_data/` avec `make dev`), avec seulement vos différences :

```
# nom de la famille: début du nom d'un produit | un autre | un autre @rayon
skyr: skyr
steak haché: steak haché | haché | sh @bouch
mimolette:
```

Un nouveau nom ajoute un besoin, un nom déjà connu remplace ses termes, un nom sans terme le supprime. Avec
`@bouch`, le terme ne compte que dans les rayons dont le nom contient « bouch ». Redémarrer ensuite l'appli : une
ligne incorrecte l'arrête, avec le numéro de la ligne. Seules les prochaines propositions changent. Pour tout ranger à
nouveau : Administration, « Réinitialiser », qui efface aussi les noms corrigés, les réglages, la liste et le plan.

## Développer

```sh
make dev       # vraies données (.env), front et serveur Go rechargés à chaque modification
make run       # le serveur, avec .env
make dev-web   # à côté : front avec rechargement à chaud, http://localhost:5173
make check     # à faire passer avant chaque commit
pre-commit install
```

Avec `make dev`, ouvrir http://localhost:5173 : le port 8090 peut montrer un ancien front. Il faut
un `.env` rempli ; une valeur qui contient des espaces s'y écrit entre guillemets. La base est dans
`dev_data/`, conservée d'un lancement à l'autre et séparée de celle de `make run`. La collecte ne
part que du bouton d'Administration et se limite aux mails des 90 derniers jours ; `SCAN_CRON` et
`SCAN_MAX_DAYS` dans `.env` changent cela. Un rechargement du serveur interrompt la collecte en
cours : la relancer reprend où elle en était.

La version affichée dans la barre vient de `scripts/version.sh` : `VERSION` contient majeur.mineur, et chaque
commit fait avancer le correctif ([ADR 0024](docs/decisions/0024-version-by-impact.md)).

## Structure

```
AGENTS.md            <- règles des agents de code (source unique), CLAUDE.md l'importe
main.go              <- assemblage
internal/
  domain/            <- règles : rythmes, stock, ports (sans E/S)
  application/       <- cas d'usage
  infrastructure/    <- PocketBase, IMAP, lecture des tickets, routes, réglages
  architecture/      <- test qui fait respecter les couches
migrations/          <- schéma des collections
web/                 <- PWA React, textes dans src/i18n.ts
docs/
  specs/             <- ce que fait l'appli aujourd'hui
  decisions/         <- ADR courts, jamais modifiés, seulement remplacés
  changes/           <- une fiche par itération en cours
```

## Boucle d'itération

1. Écrire la fiche dans `docs/changes/` : but, specs touchées, critères d'acceptation, hors
   périmètre. Dix lignes suffisent.
2. L'agent la lit et pose ses questions avant de coder.
3. Il implémente, avec des tests tirés des critères.
4. Il met à jour `docs/specs/` avec le code. Vous relisez et commitez les deux ensemble ; la
   fiche est supprimée.
5. Une décision d'architecture donne un ADR.
