package api

import (
	"encoding/json"
	"net/http"

	"github.com/ErPangio/HWWasa/service/api/reqcontext"
	"github.com/ErPangio/HWWasa/service/database"
	"github.com/julienschmidt/httprouter"
)

// Crea una nuova conversazione diretta con un altro utente
func (rt *_router) createConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	var body struct {
		RecipientUsername string `json:"recipientUsername"`
		IsGroup           bool   `json:"isGroup"`
		GroupName         string `json:"groupName"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Payload JSON non valido", http.StatusBadRequest)
		return
	}

	// Se è un gruppo
	if body.IsGroup {
		if body.GroupName == "" {
			http.Error(w, "Il campo 'groupName' è obbligatorio per i gruppi", http.StatusBadRequest)
			return
		}
		conversation, err := rt.db.CreateGroup(ctx.UserID, body.GroupName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(conversation)
		return
	}

	// Altrimenti è una chat 1-a-1
	if body.RecipientUsername == "" {
		http.Error(w, "Il campo 'recipientUsername' è obbligatorio", http.StatusBadRequest)
		return
	}
	conversation, err := rt.db.CreateConversation(ctx.UserID, body.RecipientUsername)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(conversation)
}

// getMyConversations gestisce GET /conversations
// Restituisce la lista di tutte le conversazioni dell'utente autenticato.
func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// ------------------------------------------------------------------
	// PASSO 1: Recuperiamo le conversazioni dal database
	// ------------------------------------------------------------------
	// Usiamo ctx.UserID (l'identifier estratto dal Bearer token)
	// per sapere di quale utente vogliamo le conversazioni
	conversations, err := rt.db.GetConversations(ctx.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore recupero conversazioni")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 2: Rispondiamo con la lista in JSON
	// ------------------------------------------------------------------
	// Se l'utente non ha conversazioni, restituiamo un array vuoto []
	// non nil, per evitare che il frontend riceva "null" invece di "[]"
	if conversations == nil {
		conversations = []database.Conversation{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(conversations); err != nil {
		ctx.Logger.WithError(err).Error("errore encoding risposta")
	}
}

// getConversation gestisce GET /conversations/:conversationId
// Restituisce una singola conversazione con tutti i suoi messaggi.
func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// ------------------------------------------------------------------
	// PASSO 1: Leggiamo il parametro conversationId dall'URL
	// ------------------------------------------------------------------
	conversationID := ps.ByName("conversationId")

	if conversationID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 2: Recuperiamo la conversazione dal database
	// ------------------------------------------------------------------
	// Passiamo anche ctx.UserID per verificare che l'utente
	// sia effettivamente membro di questa conversazione
	conversation, err := rt.db.GetConversation(conversationID, ctx.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore recupero conversazione")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 3: Rispondiamo con la conversazione in JSON
	// ------------------------------------------------------------------
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(conversation); err != nil {
		ctx.Logger.WithError(err).Error("errore encoding risposta")
	}
}
