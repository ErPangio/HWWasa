package api

import (
	"errors"
	"net/http"

	"github.com/ErPangio/HWWasa/service/database"
	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
)

// Config contiene le dipendenze necessarie per creare il server API.
type Config struct {
	Logger   logrus.FieldLogger
	Database database.AppDatabase
}

// Router è l'interfaccia pubblica del server API.
type Router interface {
	Handler() http.Handler
	Close() error
}

// _router è la struttura interna che implementa Router.
type _router struct {
	router     *httprouter.Router
	baseLogger logrus.FieldLogger
	db         database.AppDatabase
}

// New crea una nuova istanza del server API.
func New(cfg Config) (Router, error) {
	if cfg.Logger == nil {
		return nil, errors.New("il logger è obbligatorio")
	}
	if cfg.Database == nil {
		return nil, errors.New("il database è obbligatorio")
	}

	router := httprouter.New()
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false

	return &_router{
		router:     router,
		baseLogger: cfg.Logger,
		db:         cfg.Database,
	}, nil
}
