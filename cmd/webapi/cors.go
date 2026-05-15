package main

import "net/http"

// applyCORSHandler aggiunge le policy CORS a tutte le risposte del server.
// Viene chiamato in main.go per avvolgere il router principale.
func applyCORSHandler(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Permettiamo richieste da qualsiasi origine (*)
		// Questo è necessario perché frontend e backend girano su porte diverse
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Indichiamo per quanti secondi il browser può cachare
		// i risultati della richiesta OPTIONS (preflight)
		// Il professore richiede esplicitamente il valore 1
		w.Header().Set("Access-Control-Max-Age", "1")

		// Indichiamo quali metodi HTTP sono permessi
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH,  DELETE, OPTIONS")

		// Indichiamo quali header HTTP sono permessi nelle richieste
		// Authorization è fondamentale per il nostro Bearer token
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Gestiamo le richieste OPTIONS (preflight)
		// Il browser invia una richiesta OPTIONS PRIMA di quella vera
		// per chiedere "posso fare questa richiesta?"
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent) // risposta 204: ok, niente contenuto
			return
		}

		// Se non è una richiesta OPTIONS, passiamo la richiesta
		// al prossimo handler (il router con le nostre rotte)
		h.ServeHTTP(w, r)
	})
}
