package api

import (
	"net/http"
	"strings"

	"github.com/ErPangio/HWWasa/service/api/reqcontext"
	"github.com/gofrs/uuid"
	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
)

// httpRouterHandler è il tipo delle nostre funzioni handler protette.
// Rispetto al tipo base di httprouter, ha un quarto parametro: il contesto.
type httpRouterHandler func(
	http.ResponseWriter,
	*http.Request,
	httprouter.Params,
	reqcontext.RequestContext,
)

// wrap è il middleware di autenticazione.
// Riceve un handler protetto e restituisce una funzione compatibile
// con httprouter che prima controlla il token e poi chiama l'handler.
func (rt *_router) wrap(fn httpRouterHandler) func(http.ResponseWriter, *http.Request, httprouter.Params) {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

		// ------------------------------------------------------------------
		// PASSO 1: Generiamo un UUID univoco per questa richiesta
		// ------------------------------------------------------------------
		reqUUID, err := uuid.NewV4()
		if err != nil {
			rt.baseLogger.WithError(err).Error("impossibile generare UUID")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// ------------------------------------------------------------------
		// PASSO 2: Creiamo il contesto con UUID e logger specifico
		// ------------------------------------------------------------------
		var ctx = reqcontext.RequestContext{
			ReqUUID: reqUUID,
		}

		// Il logger specifico per questa richiesta include
		// automaticamente UUID e IP del client in ogni messaggio
		ctx.Logger = rt.baseLogger.WithFields(logrus.Fields{
			"reqid":     ctx.ReqUUID.String(),
			"remote-ip": r.RemoteAddr,
		})

		// ------------------------------------------------------------------
		// PASSO 3: Controlliamo il Bearer token
		// ------------------------------------------------------------------

		// Leggiamo l'header Authorization dalla richiesta
		authHeader := r.Header.Get("Authorization")

		// Se l'header è assente → 401 Unauthorized
		if authHeader == "" {
			ctx.Logger.Warning("richiesta senza header Authorization")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// Se l'header non inizia con "Bearer " → 401 Unauthorized
		if !strings.HasPrefix(authHeader, "Bearer ") {
			ctx.Logger.Warning("Authorization non è un Bearer token")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// Estraiamo l'identifier rimuovendo il prefisso "Bearer "
		userID := strings.TrimPrefix(authHeader, "Bearer ")

		// Se il token è vuoto → 401 Unauthorized
		if userID == "" {
			ctx.Logger.Warning("Bearer token vuoto")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// ------------------------------------------------------------------
		// PASSO 4: Tutto ok, salviamo lo userID e chiamiamo l'handler
		// ------------------------------------------------------------------
		ctx.UserID = userID

		// Aggiorniamo il logger per includere anche lo userID
		ctx.Logger = ctx.Logger.WithField("user-id", userID)

		// Chiamiamo l'handler vero passandogli il contesto completo
		fn(w, r, ps, ctx)
	}
}
