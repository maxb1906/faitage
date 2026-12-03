# Faîtage (nom provisoire)

**Audit en lecture seule d'un tenant Microsoft 365 / Entra ID** — suite d'audit [Géomètre](https://github.com/maxb1906/geometre).

Beaucoup de PME, communes et pharmacies n'ont plus d'Active Directory local : [Trousseau](https://github.com/maxb1906/trousseau) ne couvre que le lien hybride. Faîtage lit le tenant par Microsoft Graph (requêtes `GET` uniquement) et produit un rapport FR/NL/EN.

## Contrôles

| Famille | Contrôles |
|---|---|
| MFA | MFA imposée (paramètres de sécurité par défaut ou accès conditionnel « tous ») ; administrateurs et utilisateurs sans méthode enregistrée |
| Accès conditionnel | authentification héritée non bloquée, stratégies en mode rapport, exclusions de la stratégie MFA |
| Rôles | nombre d'administrateurs généraux (1 ou > 4), invités administrateurs, administrateurs synchronisés depuis l'AD |
| Courriel | règles de boîte et transferts de boîte vers l'extérieur (exports Exchange Online) |
| Partage | liens « Tout le monde », repartage par les invités |
| Invités | invitations ouvertes à tous, invités inactifs > 90 jours |
| Applications | consentement utilisateur hérité, inscription d'applications par tous |
| Comptes et licences | comptes inactifs > 90 jours, comptes désactivés avec licence, licences non attribuées |

Un contrôle impossible (licence Entra ID P1 absente, droit ou consentement manquant) devient une **lacune** du rapport, jamais un « OK ».

## Utilisation

```
faitage audit [--tenant client.be] [--exo regles.json --exo boites.json] [--save relevé.json | --no-save]
faitage analyse relevé.json [--exo regles.json]
```
Options communes : `--json f|-`, `--html f`, `--ticket f`, `--lang fr|nl|en`, `--data dossier`, `--quiet`, `--version`.

1. `faitage audit` affiche une URL et un code : connectez-vous **avec le compte du client** (rôle *Lecteur général* suffisant). Le client public utilisé par défaut est « Microsoft Graph Command Line Tools » ; ses étendues en lecture (`*.Read.All`) exigent **un consentement administrateur** la première fois. `--client-id` permet d'utiliser une application inscrite par le client.
2. Le jeton reste en mémoire ; il n'est jamais écrit. `FAITAGE_ACCESS_TOKEN` permet de fournir un jeton déjà obtenu (débogage, recette).
3. Le relevé est enregistré dans `faitage-data/releves/` (ou `--save`). **Il contient des noms d'utilisateurs** : protégez-le comme le dossier d'intervention.

### Transferts de courriel (Exchange Online)
Graph en mode délégué ne lit pas les règles des autres boîtes. Exportez-les avec le module ExchangeOnlineManagement (cmdlets `Get-*` en lecture seule), puis passez les fichiers par `--exo` :
```powershell
Connect-ExchangeOnline
Get-EXOMailbox -ResultSize Unlimited -Properties ForwardingSmtpAddress,ForwardingAddress,DeliverToMailboxAndForward | ConvertTo-Json -Depth 3 > boites.json
Get-EXOMailbox -ResultSize Unlimited | ForEach-Object { Get-InboxRule -Mailbox $_.UserPrincipalName } | ConvertTo-Json -Depth 3 > regles.json
```

## Mode suite (console Géomètre)

`faitage suite info --json` · `faitage suite run --profile analyse …` (contrat suite v2). Le mode suite ne pose aucune question : il **n'ouvre pas** de session Microsoft et analyse le relevé passé en paramètre `snapshot` (sinon le plus récent de `--data/releves`). Sans relevé, le résultat le dit (constat d'information et lacune).

## Réseau et données
Accès réseau uniquement vers `login.microsoftonline.com` et `graph.microsoft.com` (le tenant audité), et seulement dans `faitage audit`. Aucune télémétrie. Données dans `faitage-data/` à côté de l'exe.

## Compilation
`make all` (gofmt, vet Linux/Windows amd64/arm64, tests, exe dans `dist/`), `make lint`. Go pur, `CGO_ENABLED=0`. Validation réelle : [docs/RECETTE.md](docs/RECETTE.md).

## Licence
[GPL-3.0](LICENSE).
