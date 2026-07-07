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
lint-openapi doc/api.yaml
```

Per WASAText la documentazione API deve restare coerente con i requisiti richiesti e con formato OpenAPI 3.0.[file:1][file:4]


## Come avviare il progetto

### Requisiti
- Docker
- Docker Compose

### Avvio

1. Clona la repository ed entra nella cartella:
   ```bash
   git clone https://github.com/ErPangio/HWWasa.git
   cd HWWasa
   ```

2. Avvia i container:
   ```bash
   docker-compose up --build
   ```

3. Trova l'IP di WSL2 (solo su Windows con WSL2):
   ```bash
   hostname -I
   ```

4. Apri il browser e accedi all'app:
   http://172.31.124.86:8080


### Fermare i container
```bash
docker-compose down
```
