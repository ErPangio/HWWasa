package api

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

// liveness è un handler HTTP che verifica lo stato del server API.
// Viene chiamato periodicamente da Docker per sapere se il container
// è vivo e funzionante.
//
// Risponde con:
// - HTTP 200 OK → il server funziona correttamente
// - HTTP 500 Internal Server Error → il server ha un problema
func (rt *_router) liveness(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {

	// Controlliamo che il database sia raggiungibile
	// Ping() invia una piccola richiesta al database per verificare
	// che la connessione sia ancora attiva
	if err := rt.db.Ping(); err != nil {
		// Il database non risponde → il server non è sano
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Se arriviamo qui, tutto funziona.
	// In Go, se non scriviamo nulla nella risposta,
	// il server manda automaticamente 200 OK.
}
