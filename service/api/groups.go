package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/ErPangio/HWWasa/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

// addToGroup gestisce PUT /groups/:groupId/members/:userId
// Aggiunge un utente a un gruppo.
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// Leggiamo i parametri dall'URL
	groupID := ps.ByName("conversationId")
	userID := ps.ByName("userId")

	if groupID == "" || userID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Aggiungiamo il membro al gruppo nel database.
	// Passiamo anche ctx.UserID come "requesterID" per verificare
	// che chi fa la richiesta sia già membro del gruppo.
	if err := rt.db.AddMemberToGroup(groupID, userID, ctx.UserID); err != nil {
		ctx.Logger.WithError(err).Error("errore aggiunta membro al gruppo")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// 204 No Content → operazione riuscita
	w.WriteHeader(http.StatusNoContent)
}

// leaveGroup gestisce DELETE /groups/:groupId/members/:userId
// Rimuove un utente da un gruppo.
// Un utente può rimuovere solo se stesso (uscire dal gruppo).
func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// Leggiamo i parametri dall'URL
	groupID := ps.ByName("conversationId")
	userID := ctx.UserID // L'utente può rimuovere solo se stesso, quindi userID = ctx.UserID

	if groupID == "" || userID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Rimuoviamo il membro dal gruppo nel database
	if err := rt.db.RemoveMemberFromGroup(groupID, userID); err != nil {
		ctx.Logger.WithError(err).Error("errore rimozione membro dal gruppo")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// 204 No Content → operazione riuscita
	w.WriteHeader(http.StatusNoContent)
}

// setGroupName gestisce PUT /groups/:groupId/name
// Cambia il nome di un gruppo.
func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// Leggiamo il parametro dall'URL
	groupID := ps.ByName("conversationId")
	if groupID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Leggiamo il body della richiesta
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ctx.Logger.WithError(err).Error("errore lettura body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Validiamo il nome del gruppo
	if req.Name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if len(req.Name) < 3 || len(req.Name) > 16 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Aggiorniamo il nome nel database
	// Passiamo ctx.UserID per verificare che l'utente sia membro del gruppo
	if err := rt.db.UpdateGroupName(groupID, req.Name, ctx.UserID); err != nil {
		ctx.Logger.WithError(err).Error("errore aggiornamento nome gruppo")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// 204 No Content → aggiornamento riuscito
	w.WriteHeader(http.StatusNoContent)
}

// setGroupPhoto gestisce PUT /groups/:groupId/photo
// Cambia la foto di un gruppo.
func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// Leggiamo il parametro dall'URL
	groupID := ps.ByName("conversationId")
	if groupID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Leggiamo la foto dal body (dati binari grezzi)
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

	// Aggiorniamo la foto nel database
	// Passiamo ctx.UserID per verificare che l'utente sia membro del gruppo
	if err := rt.db.UpdateGroupPhoto(groupID, photoData, ctx.UserID); err != nil {
		ctx.Logger.WithError(err).Error("errore aggiornamento foto gruppo")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	// 204 No Content → aggiornamento riuscito
	w.WriteHeader(http.StatusNoContent)
}

// removeMember gestisce DELETE /conversations/:conversationId/members/:userId
func (rt *_router) removeMember(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	conversationID := ps.ByName("conversationId")

	err := rt.db.RemoveMemberFromGroup(conversationID, ctx.UserID)
	if err != nil {
		http.Error(w, "errore nella rimozione del membro", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
