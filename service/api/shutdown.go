package api

// Close chiude tutte le risorse aperte dal server API.
// Viene chiamato da main.go durante lo spegnimento pulito del server,
// quando arriva un segnale Ctrl+C o SIGTERM da Docker.
//
// Per WASAText non ci sono risorse speciali da chiudere a questo livello
// (il database viene chiuso direttamente in main.go tramite defer).
// Questo metodo esiste per soddisfare l'interfaccia Router e
// per eventuali risorse future (es. goroutine in background).
func (rt *_router) Close() error {
	// Per ora non abbiamo nulla da chiudere.
	// Restituiamo nil = nessun errore.
	return nil
}
