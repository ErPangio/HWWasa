package api

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"

	"github.com/ErPangio/HWWasa/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

// setUsernameRequest è il body JSON della richiesta per cambiare username
type setUsernameRequest struct {
	Username string `json:"username"`
}

// setMyUserName gestisce PUT /users/:userId
// Permette all'utente autenticato di cambiare il proprio username.
func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// ------------------------------------------------------------------
	// PASSO 1: Leggiamo il parametro userId dall'URL
	// ------------------------------------------------------------------
	// Quando il client chiama PUT /users/mario123,
	// ps.ByName("userId") restituisce "mario123"
	userID := ps.ByName("userId")

	// ------------------------------------------------------------------
	// PASSO 2: Controlliamo che l'utente stia modificando se stesso
	// ------------------------------------------------------------------
	// Un utente può cambiare SOLO il proprio username,
	// non quello di un altro utente.
	// ctx.UserID è l'identifier estratto dal Bearer token.
	if userID != ctx.UserID {
		// L'utente sta cercando di modificare un altro utente → 403 Forbidden
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 3: Leggiamo il body della richiesta
	// ------------------------------------------------------------------
	var req setUsernameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 4: Validiamo il nuovo username
	// ------------------------------------------------------------------
	if req.Username == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if len(req.Username) < 3 || len(req.Username) > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 5: Aggiorniamo il database
	// ------------------------------------------------------------------
	if err := rt.db.UpdateUsername(userID, req.Username); err != nil {
		ctx.Logger.WithError(err).Error("errore aggiornamento username")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 6: Rispondiamo con il nuovo utente aggiornato
	// ------------------------------------------------------------------
	user, err := rt.db.GetUser(userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore recupero utente aggiornato")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
	if err := json.NewEncoder(w).Encode(user); err != nil {
		ctx.Logger.WithError(err).Error("errore encoding risposta")
	}
}

// setMyPhoto gestisce PUT /users/:userId/photo
// Permette all'utente autenticato di cambiare la propria foto profilo.
func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// ------------------------------------------------------------------
	// PASSO 1: Leggiamo il parametro userId dall'URL
	// ------------------------------------------------------------------
	userID := ps.ByName("userId")

	// ------------------------------------------------------------------
	// PASSO 2: Controlliamo che l'utente stia modificando se stesso
	// ------------------------------------------------------------------
	if userID != ctx.UserID {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 3: Leggiamo il body della richiesta (dati binari della foto)
	// ------------------------------------------------------------------
	// La foto arriva come dati binari (bytes) nel body della richiesta,
	// non come JSON. Usiamo io.ReadAll per leggere tutti i bytes.
	photoData, err := io.ReadAll(r.Body)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore lettura foto")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Controlliamo che la foto non sia vuota
	if len(photoData) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 4: Salviamo la foto nel database
	// ------------------------------------------------------------------
	if err := rt.db.UpdateUserPhoto(userID, photoData); err != nil {
		ctx.Logger.WithError(err).Error("errore salvataggio foto")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 5: Rispondiamo con 204 No Content (aggiornamento riuscito)
	// ------------------------------------------------------------------
	// 204 significa "ok, ho fatto tutto, non ho niente da dirti"
	w.WriteHeader(http.StatusNoContent)
}

// getUsers gestisce GET /users?username=... e restituisce la lista utenti filtrata
func (rt *_router) getUsers(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	// Legge il parametro query ?username=
	username := r.URL.Query().Get("username")
	if username == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Cerca gli utenti nel database
	users, err := rt.db.SearchUsers(username)
	if err != nil {
		ctx.Logger.WithError(err).Error("getUsers: errore nel database")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Risponde con la lista in formato JSON
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

// getUser gestisce GET /users/:userId e restituisce i dati dell'utente
func (rt *_router) getUser(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	userID := ps.ByName("userId")
	if userID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	user, err := rt.db.GetUser(userID)
	if err != nil {
		ctx.Logger.WithError(err).Error("getUser: utente non trovato")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Converti la foto in base64 se presente
	type userResponse struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Photo    string `json:"photo,omitempty"`
	}
	resp := userResponse{
		ID:       user.ID,
		Username: user.Username,
	}
	if len(user.Photo) > 0 {
		resp.Photo = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(user.Photo)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}
