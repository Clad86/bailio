# Bailio

Les loyers d'une SCI, sur un ordinateur Windows : qui a payé, les quittances, les courriers de taxe foncière. Un seul fichier, rien à installer.

![Le tableau des loyers](docs/tableau.png)

## Télécharger

[Télécharger `Bailio.exe`](https://github.com/Clad86/bailio/releases/latest/download/Bailio.exe) (Windows 10 ou 11, 64 bits). Les versions précédentes et leurs notes sont sur la page [Releases](https://github.com/Clad86/bailio/releases).

## Commencer

1. Mettre `Bailio.exe` dans un dossier à soi, par exemple « Documents ».
2. Double-cliquer dessus. La première fois, Windows affiche « Windows a protégé votre ordinateur », parce que le programme n'est pas signé : « Informations complémentaires », puis « Exécuter quand même ».
3. Remplir « La SCI », puis ajouter une ligne par location. Une SCI qui a choisi la TVA la règle au même endroit (taux, mois de départ, numéro) : les loyers commerciaux se saisissent alors hors taxes, et chaque montant montre sa TVA.

Aucun droit d'administrateur n'est demandé.

## Ce que fait Bailio

- **Le tableau de l'année** : une ligne par location, une case par mois. Vert, tout est payé ; jaune, une partie ; rose, en retard. Un clic sur une case ouvre le document du mois.
- **Les quittances** : une quittance quand le mois est entièrement payé, un reçu sinon, avec les mentions prévues par la loi. Bailio l'envoie par mail, après relecture, ou en fait un PDF.
- **Le loyer dans le temps** : un nouveau loyer s'applique à partir du mois choisi. Les quittances déjà faites ne changent jamais.
- **La taxe foncière** : en habitation, seule la taxe d'ordures ménagères peut être demandée au locataire, sans les frais de gestion. En bail commercial, le reste aussi, si le bail l'écrit. Bailio calcule le reste à payer et écrit le courrier.
- **Les documents envoyés** : tous gardés, à rouvrir ou à renvoyer.

![Une quittance](docs/quittance.png)

## Envoyer par mail

Dans « La SCI », « Boîte mail d'envoi » : choisir son fournisseur et donner son mot de passe. Un message d'essai part avant l'enregistrement. Gmail, Yahoo et iCloud demandent un « mot de passe d'application », à créer dans la sécurité du compte. Outlook.com et Hotmail n'acceptent plus ce type d'envoi : récupérer alors le PDF.

Le mot de passe est chiffré par Windows, pour ce compte et cet ordinateur seulement. Le locataire doit accepter de recevoir ses documents par mail : une case le note sur sa fiche.

## Où sont les données

Dans le dossier « Données Bailio », créé à côté du programme : un fichier `bailio.json`, les PDF par année et une copie de chaque jour d'utilisation (les 30 dernières). Rien ne part sur internet, sauf les mails envoyés.

- **Changer de place ou d'ordinateur** : fermer Bailio, puis déplacer ensemble le programme et ce dossier. Sur un autre ordinateur, le mot de passe de la boîte mail est à redonner.
- **Sauvegarder** : « La SCI », « Copier les données sur une clé USB ». « Reprendre une copie » fait l'inverse, et met d'abord de côté les données en place.
- **Nouvelle version** : fermer Bailio, puis remplacer `Bailio.exe`. Les données restent.

## Limites

Bailio gère une seule SCI, sur un ordinateur à la fois. Il aide à écrire des documents justes, mais ne remplace pas la lecture du bail ni un conseil juridique.

## Construire

Avec [Go](https://go.dev) 1.27, sous Linux, macOS ou Windows (Git Bash) :

```sh
go test ./...                 # pdftotext (poppler-utils) est nécessaire
outils/construire.sh 1.0.0    # dist/Bailio.exe, et dist/bailio pour les essais
```

Les essais d'écran pilotent le vrai programme dans un navigateur, sous Linux avec Node 22 (leur faux serveur de mail écoute sur le port 465, qui doit être libre et permis) :

```sh
npm install --no-save playwright@1.66.1 && npx playwright install chromium
node --test ecran/ecran.test.mjs
```

| Dossier | Contenu |
|---|---|
| `interne/gestion` | les règles (loyers, quittances, taxe foncière) et l'enregistrement |
| `interne/pdf`, `interne/courriel` | les documents et leur envoi |
| `interne/serveur`, `interne/web` | l'écran, servi à la seule fenêtre de Bailio |
| `interne/poste` | ce qui est propre à Windows |

`Bailio.exe -exemple` ouvre une SCI inventée, si aucune donnée n'existe encore à côté du programme.

## Licence

MIT. Les licences des bibliothèques et des polices sont dans « La SCI », « Licences ».
