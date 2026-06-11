# README rapido progetto WASAText

Repository full-stack con backend **Go** e frontend **Vue/Vite** separati. La struttura tipica del progetto richiede di eseguire i comandi Go solo nelle cartelle backend e i comandi Yarn nella cartella `webui/`, dove risiede il frontend e il relativo workspace/package manager.[file:4][web:52]

## Struttura essenziale

- `service/`, `cmd/`, `api/`, `internal/` o cartelle equivalenti: codice backend Go, da lintare con `golangci-lint` limitando i package reali del backend.[file:4]
- `webui/`: frontend Vue con `package.json`, `yarn.lock` e configurazione Yarn Berry; i comandi frontend vanno lanciati qui dentro.[web:57][web:52]
- `webui/public/`: asset statici; eventuali file vendor come Bootstrap copiati qui non dovrebbero essere inclusi nel lint del codice sorgente applicativo.[web:69][web:75]
- `openapi.yaml` o file equivalente: documentazione API OpenAPI/Swagger da validare con un linter dedicato, non con ESLint.[file:1][web:79]

## Comandi utili backend

```bash
golangci-lint run ./service/...
```

- Usa questo approccio per evitare che `golangci-lint` analizzi directory non pertinenti come `webui/node_modules`, che possono contenere codice estraneo al backend Go.[web:12][web:15]

## Comandi utili frontend

```bash
cd webui
yarn install
yarn lint
yarn lint --fix
```

- `yarn install` sincronizza dipendenze, lockfile e workspace del progetto.[web:33][page:1]
- `yarn add <pacchetto>` aggiunge una dipendenza al `package.json` del workspace corrente e aggiorna anche il lockfile condiviso.[web:57][web:52]

Esempio per Bootstrap/Popper:

```bash
cd webui
yarn add @popperjs/core
```

Bootstrap richiede `@popperjs/core` come peer dependency in vari setup Yarn, quindi può essere necessario aggiungerlo esplicitamente.[web:40][web:46]

## Lint documentazione API

Per validare la specifica OpenAPI da terminale:

```bash
npx @stoplight/spectral-cli lint openapi.yaml
```

oppure:

```bash
npx @redocly/cli@latest lint openapi.yaml
```

Per WASAText la documentazione API deve restare coerente con i requisiti richiesti e con formato OpenAPI 3.0.[file:1][file:4]

## Aggiornare `.gitignore`

Aggiungi regole per evitare di versionare dipendenze, build locali e file temporanei. In un progetto Go + Vue/Yarn Berry, è opportuno ignorare almeno `node_modules`, eventuali build output frontend e file di ambiente locale; inoltre conviene evitare di lintare file vendor statici dentro `public/` anche se restano nel repo.[web:69][web:75][web:52]

Esempio minimo:

```gitignore
# Frontend
webui/node_modules/
webui/dist/
webui/.env
webui/.env.*

# Editor / OS
.vscode/
.idea/
.DS_Store

# Go
coverage.out
*.test
```

Se usi Yarn Berry, **non ignorare automaticamente** `.yarn/` in blocco senza controllare il contenuto: alcune sottocartelle possono dover restare versionate a seconda della configurazione del progetto Yarn.[web:52][page:1]

## Nota operativa

Se ESLint segnala errori su file come `webui/public/bootstrap/js/bootstrap.bundle.js`, la soluzione preferibile è escludere i file vendor dal lint invece di trattarli come sorgente applicativo.[web:69][web:75][web:64]
