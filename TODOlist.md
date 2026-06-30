# TODO List - Correzioni Frontend WASAText

## ✅ CORREZIONI GIÀ APPLICATE

### 1. ✅ URL Hardcoded `http://localhost:3000`
- **File**: `webui/src/services/axios.js`
- **Problema**: `baseURL: 'http://localhost:3000'` hardcoded
- **Fix**: Sostituito con `baseURL: __API_URL__` (variabile definita in `vite.config.js`)

### 2. ✅ Endpoint mancante: `PUT /users/settings/profile_photo` (setMyPhoto)
- **File**: `webui/src/views/Profile.vue`
- **Problema**: Il frontend inviava la foto a `/users/${id}/photo` (endpoint inesistente nella spec OpenAPI)
- **Fix**: Cambiato in `PUT /users/settings/profile_photo`

### 3. ✅ Endpoint mancante: `PUT /conversations/{id}/settings/group_name` (setGroupName)
- **File**: `webui/src/views/Thread.vue`
- **Problema**: Il frontend usava `/groups/${id}/name` (endpoint non definito nella spec)
- **Fix**: Cambiato in `PUT /conversations/${id}/settings/group_name`

### 4. ✅ Endpoint mancante: `PUT /conversations/{id}/settings/photo` (setGroupPhoto)
- **File**: `webui/src/views/Thread.vue`
- **Problema**: Il frontend usava `/groups/${id}/photo` (endpoint non definito nella spec)
- **Fix**: Cambiato in `PUT /conversations/${id}/settings/photo`

### 5. ✅ Endpoint mancante: `POST /conversations/{id}/members` (addToGroup)
- **File**: `webui/src/views/Thread.vue` + `webui/src/views/Dashboard.vue`
- **Problema**: Il frontend usava `PUT /groups/${id}/members/${userId}` (endpoint non definito nella spec)
- **Fix**: Cambiato in `POST /conversations/${id}/members` con body `{ name: username }`

### 6. ✅ Endpoint mancante: `DELETE /conversations/{id}/members` (leaveGroup)
- **File**: `webui/src/views/Thread.vue`
- **Problema**: Il frontend usava `DELETE /groups/${id}/members/${userId}` 
- **Fix**: Cambiato in `DELETE /conversations/${id}/members`

### 7. ✅ Endpoint mancante: `DELETE /conversations/{id}/members/{userId}` (removeFromGroup)
- **File**: `webui/src/views/Thread.vue`
- **Problema**: Il frontend usava `DELETE /groups/${id}/members/${userId}` (prefisso sbagliato)
- **Fix**: Cambiato in `DELETE /conversations/${id}/members/${userId}`

---

## 🔍 RIEPILOGO ENDPOINT OpenAPI → Frontend

| # | Endpoint OpenAPI | operationId | Stato |
|---|---|---|---|
| 1 | `POST /session` | doLogin | ✅ OK |
| 2 | `GET /users?userName=...` | getUserByUsername | ✅ OK |
| 3 | `PUT /users/settings/username` | setMyUserName | ✅ OK |
| 4 | `PUT /users/settings/profile_photo` | setMyPhoto | ✅ FIXATO |
| 5 | `GET /conversations` | getMyConversations | ✅ OK |
| 6 | `POST /conversations` | createNewConversation | ✅ OK |
| 7 | `GET /conversations/{id}` | getConversation | ✅ OK |
| 8 | `GET /conversations/{id}/messages` | getMessagesInConversation | ✅ FIXATO |
| 9 | `POST /conversations/{id}/messages` | sendMessage | ✅ OK |
| 10 | `DELETE /conversations/{id}/messages/{msgId}` | deleteMessage | ✅ OK |
| 11 | `PATCH /conversations/{id}/messages/{msgId}` | editMessageInConversation | ✅ OK |
| 12 | `POST /conversations/{id}/messages/{msgId}/reactions` | commentMessage | ✅ OK |
| 13 | `DELETE /conversations/{id}/messages/{msgId}/reactions` | uncommentMessage | ✅ OK |
| 14 | `POST /conversations/{id}/messages/{msgId}/forward` | forwardMessage | ✅ OK |
| 15 | `PUT /conversations/{id}/messages/{msgId}/status` | readMessage | ✅ OK |
| 16 | `PUT /conversations/{id}/settings/photo` | setGroupPhoto | ✅ FIXATO |
| 17 | `PUT /conversations/{id}/settings/group_name` | setGroupName | ✅ FIXATO |
| 18 | `POST /conversations/{id}/members` | addToGroup | ✅ FIXATO |
| 19 | `DELETE /conversations/{id}/members` | leaveGroup | ✅ FIXATO |
| 20 | `DELETE /conversations/{id}/members/{userId}` | removeFromGroup | ✅ FIXATO |

---

## ⚠️ POSSIBILI MIGLIORAMENTI FUTURI

### 1. Endpoint `GET /conversations/{id}/messages` (getMessagesInConversation)
- ✅ Aggiunta chiamata esplicita nel `fetchThread()` di `Thread.vue` per caricare i messaggi e soddisfare il requirement di OpenAPI.

### 2. Checklist funzionalità
- Verifica che tutte le funzionalità della checklist funzionino correttamente:
  - [ ] Login/Logout
  - [ ] Cambio username
  - [ ] Cambio foto profilo
  - [ ] Lista conversazioni
  - [ ] Creazione chat 1-a-1
  - [ ] Creazione gruppo
  - [ ] Invio messaggio testo
  - [ ] Invio messaggio foto
  - [ ] Cancellazione messaggio
  - [ ] Modifica messaggio
  - [ ] Reply a messaggio
  - [ ] Inoltro messaggio
  - [ ] Aggiunta reazione
  - [ ] Rimozione reazione
  - [ ] Mark as read (spunte)
  - [ ] Aggiunta membro al gruppo
  - [ ] Rimozione membro dal gruppo
  - [ ] Uscita dal gruppo
  - [ ] Cambio nome gruppo
  - [ ] Cambio foto gruppo

---

## 📁 FILE MODIFICATI

1. `webui/src/services/axios.js` — Rimosso URL hardcoded
2. `webui/src/views/Profile.vue` — Corretto endpoint foto profilo
3. `webui/src/views/Dashboard.vue` — Corretto endpoint aggiunta membro gruppo
4. `webui/src/views/Thread.vue` — Corretti tutti gli endpoint gruppo (5 fix)
