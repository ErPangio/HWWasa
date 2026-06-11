package reqcontext

import (
	"github.com/gofrs/uuid"
	"github.com/sirupsen/logrus"
)

// RequestContext contiene tutte le informazioni di contesto
// per una singola richiesta HTTP autenticata.
// Viene creato dalla funzione wrap() e passato a ogni handler protetto.
type RequestContext struct {

	// ReqUUID è un identificatore univoco per questa richiesta.
	// Viene generato casualmente ad ogni richiesta.
	// Utile per tracciare tutti i log relativi a una singola richiesta.
	ReqUUID uuid.UUID

	// Logger è il logger specifico per questa richiesta.
	// Contiene già l'UUID e l'IP del client come campi fissi,
	// quindi ogni messaggio di log sarà automaticamente etichettato.
	Logger *logrus.Entry

	// UserID è l'identifier dell'utente autenticato.
	// Viene estratto dal Bearer token nell'header Authorization.
	// Es: se il token è "Bearer mario123", UserID = "mario123"
	UserID string
}
