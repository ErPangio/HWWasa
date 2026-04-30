package api

import (
	"encoding/json"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

// doLoginRequest è la struttura del body JSON che il client manda
// quando fa il login. Contiene solo il nome utente.
type doLoginRequest struct {
	Username string `json:"username"`
}

// doLoginResponse è la struttura della risposta JSON che mandiamo
// al client dopo il login. Contiene l'identifier da usare come Bearer token.
type doLoginResponse struct {
	Identifier string `json:"identifier"`
}

// doLogin gestisce POST /session
// Crea un nuovo utente o riconosce uno esistente.
// Restituisce l'identifier da usare come Bearer token.
func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	// ------------------------------------------------------------------
	// PASSO 1: Leggiamo il body della richiesta
	// ------------------------------------------------------------------
	var req doLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Il body non è un JSON valido
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 2: Validiamo i dati
	// ------------------------------------------------------------------
	// Lo username non può essere vuoto
	if req.Username == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Lo username deve avere tra 3 e 16 caratteri (come da OpenAPI)
	if len(req.Username) < 3 || len(req.Username) > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 3: Chiamiamo il database
	// ------------------------------------------------------------------
	// CreateOrLoginUser crea l'utente se non esiste, altrimenti lo trova
	user, err := rt.db.CreateOrLoginUser(req.Username)
	if err != nil {
		// Errore interno del database
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 4: Rispondiamo al client con l'identifier
	// ------------------------------------------------------------------
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created

	if err := json.NewEncoder(w).Encode(doLoginResponse{
		Identifier: user.ID,
	}); err != nil {
		// Non possiamo fare molto se l'encoding fallisce
		// perché abbiamo già inviato lo status code
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}