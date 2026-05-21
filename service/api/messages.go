package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	apierrors "github.com/ErPangio/HWWasa/service/apierrors"

	"github.com/ErPangio/HWWasa/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

// sendMessageRequest è il body JSON per inviare un messaggio
type sendMessageRequest struct {
	Content   string  `json:"content"`
	Type      string  `json:"type"`    // "text" o "photo"
	ReplyToID *string `json:"replyTo"` // ID del messaggio a cui si risponde (opzionale)
}

// sendMessage gestisce POST /conversations/:conversationId/messages
// Invia un nuovo messaggio in una conversazione.
func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// ------------------------------------------------------------------
	// PASSO 1: Leggiamo i parametri dall'URL
	// ------------------------------------------------------------------
	conversationID := ps.ByName("conversationId")
	if conversationID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 2: Leggiamo il body della richiesta
	// ------------------------------------------------------------------
	var req sendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ctx.Logger.WithError(err).Error("errore lettura body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 3: Validiamo i dati
	// ------------------------------------------------------------------
	// Il tipo deve essere "text" o "photo"
	if req.Type != "text" && req.Type != "photo" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Il contenuto non può essere vuoto
	if req.Content == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 4: Salviamo il messaggio nel database
	// ------------------------------------------------------------------
	message, err := rt.db.CreateMessage(
		conversationID,
		ctx.UserID, // il mittente è l'utente autenticato
		req.Content,
		req.Type,
		req.ReplyToID,
	)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore creazione messaggio")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// ------------------------------------------------------------------
	// PASSO 5: Rispondiamo con il messaggio creato
	// ------------------------------------------------------------------
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	if err := json.NewEncoder(w).Encode(message); err != nil {
		ctx.Logger.WithError(err).Error("errore encoding risposta")
	}
}

// deleteMessage gestisce DELETE /conversations/:conversationId/messages/:messageId
// Cancella un messaggio. Solo il mittente può cancellare il proprio messaggio.
func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	conversationID := ps.ByName("conversationId")
	messageID := ps.ByName("messageId")

	if conversationID == "" || messageID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err := rt.db.DeleteMessage(conversationID, messageID, ctx.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore cancellazione messaggio")

		switch {
		case errors.Is(err, apierrors.ErrForbidden):
			w.WriteHeader(http.StatusForbidden)
		case errors.Is(err, apierrors.ErrMessageNotFound):
			w.WriteHeader(http.StatusNotFound)
		case errors.Is(err, apierrors.ErrConversationMismatch):
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// forwardMessage gestisce POST /conversations/:conversationId/messages/:messageId/forward
// Inoltra un messaggio esistente in un'altra conversazione.
func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {

	// Leggiamo i parametri dall'URL
	messageID := ps.ByName("messageId")
	if messageID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Il body contiene l'ID della conversazione di destinazione
	var req struct {
		TargetConversationID string `json:"targetConversationId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ctx.Logger.WithError(err).Error("errore lettura body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.TargetConversationID == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Inoltriamo il messaggio nella conversazione di destinazione
	message, err := rt.db.ForwardMessage(messageID, req.TargetConversationID, ctx.UserID)
	if err != nil {
		ctx.Logger.WithError(err).Error("errore inoltro messaggio")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Rispondiamo con il nuovo messaggio inoltrato
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(message); err != nil {
		ctx.Logger.WithError(err).Error("errore encoding risposta")
	}
}

// commentMessage gestisce PUT /conversations/:conversationId/messages/:messageId/reactions/:reactionId
// Aggiunge una reazione (emoji) a un messaggio.
func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	messageID := ps.ByName("messageId")

	var body struct {
		Reaction string `json:"reaction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		ctx.Logger.WithError(err).Error("errore lettura body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if messageID == "" || body.Reaction == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := rt.db.AddReaction(messageID, ctx.UserID, body.Reaction); err != nil {
		ctx.Logger.WithError(err).Error("errore aggiunta reazione")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// uncommentMessage gestisce DELETE /conversations/:conversationId/messages/:messageId/reactions/:reactionId
// Rimuove una reazione da un messaggio.
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	messageID := ps.ByName("messageId")

	var body struct {
		Reaction string `json:"reaction"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		ctx.Logger.WithError(err).Error("errore lettura body")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if messageID == "" || body.Reaction == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := rt.db.RemoveReaction(messageID, ctx.UserID, body.Reaction); err != nil {
		ctx.Logger.WithError(err).Error("errore rimozione reazione")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// updateMessageStatus gestisce PUT /conversations/:conversationId/messages/:messageId/status
func (rt *_router) updateMessageStatus(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	messageID := ps.ByName("messageId")

	// Legge il body JSON con il nuovo status
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.Status == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Aggiorna lo stato nel database
	userID := ctx.UserID
	if err := rt.db.UpdateMessageStatus(messageID, userID, req.Status); err != nil {
		ctx.Logger.WithError(err).Error("updateMessageStatus: errore nel database")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// editMessage gestisce PATCH /conversations/:conversationId/messages/:messageId
// Permette all'autore di un messaggio di modificarne il contenuto.
// Corrisponde all'operationId "editMessageInConversation" nella spec api.yaml.
func (rt *_router) editMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	messageID := ps.ByName("messageId")
	if messageID == "" {
		http.Error(w, "messageId mancante", http.StatusBadRequest)
		return
	}

	conversationID := ps.ByName("conversationId")
	if conversationID == "" {
		http.Error(w, "conversationId mancante", http.StatusBadRequest)
		return
	}

	var body struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "body non valido", http.StatusBadRequest)
		return
	}

	body.Content = strings.TrimSpace(body.Content)
	if body.Content == "" {
		http.Error(w, "content non può essere vuoto", http.StatusBadRequest)
		return
	}
	if len(body.Content) > 1000 {
		http.Error(w, "content supera 1000 caratteri", http.StatusBadRequest)
		return
	}

	updatedMsg, err := rt.db.EditMessage(conversationID, messageID, ctx.UserID, body.Content)
	if err != nil {
		if errors.Is(err, apierrors.ErrForbidden) {
			http.Error(w, "non sei l'autore di questo messaggio", http.StatusForbidden)
			return
		}
		if errors.Is(err, apierrors.ErrMessageNotFound) {
			http.Error(w, "messaggio non trovato", http.StatusNotFound)
			return
		}
		if errors.Is(err, apierrors.ErrConversationMismatch) {
			http.Error(w, "messaggio non appartenente alla conversazione", http.StatusNotFound)
			return
		}

		ctx.Logger.WithError(err).Error("editMessage: errore DB")
		http.Error(w, "errore interno del server", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(updatedMsg); err != nil {
		ctx.Logger.WithError(err).Error("editMessage: errore encoding risposta")
	}
}

// getMessages gestisce GET /conversations/:conversationId/messages
func (rt *_router) getMessages(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
	conversationID := ps.ByName("conversationId")

	messages, err := rt.db.GetMessages(conversationID, ctx.UserID)
	if err != nil {
		http.Error(w, "errore nel recupero messaggi", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(messages)
}
