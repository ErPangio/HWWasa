package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/mattn/go-sqlite3"
	"github.com/sirupsen/logrus"

	"github.com/ErPangio/HWWasa/service/api"
	"github.com/ErPangio/HWWasa/service/database"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {

	// 1. CONFIGURAZIONE webapi
	cfg, err := loadConfiguration()
	if err != nil {
		if errors.Is(err, ErrHelpWanted) {
			return nil
		}
		return err
	}

	// 2. LOGGER (STAMPA E GESTIONE DEI MESSAGGI SU CONSOLE)
	logger := logrus.New()
	logger.SetOutput(os.Stdout)
	if cfg.Debug {
		logger.SetLevel(logrus.DebugLevel)
	} else {
		logger.SetLevel(logrus.InfoLevel)
	}

	logger.Info("applicazione WASAText in inizializzazione")

	// 3. DATABASE SQLite
	logger.Info("inizializzazione database SQLite")

	dbconn, err := sql.Open("sqlite3", cfg.DB.Filename) // apre o crea il file SQLite
	if err != nil {
		logger.WithError(err).Error("errore apertura SQLite")
		return fmt.Errorf("apertura SQLite: %w", err)
	}
	defer func() { // assicura la chiusura del databse quando run() termina, anche in caso di errori
		logger.Debug("chiusura database")
		_ = dbconn.Close()
	}()

	db, err := database.New(dbconn) // inizializza il database (crea tabelle se non esistono, ecc.)
	if err != nil {
		logger.WithError(err).Error("errore creazione AppDatabase")
		return fmt.Errorf("creazione AppDatabase: %w", err)
	}

	// 4. SERVER API
	logger.Info("inizializzazione server API")

	// Canale per ricevere segnali di interruzione dal sistema operativo
	// (es. quando premi Ctrl+C nel terminale o Docker ferma il container)
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Canale per ricevere errori fatali del server HTTP
	serverErrors := make(chan error, 1)

	// Creiamo il router API passandogli logger e database
	apirouter, err := api.New(api.Config{
		Logger:   logger,
		Database: db,
	})
	if err != nil {
		logger.WithError(err).Error("errore creazione server API")
		return fmt.Errorf("creazione server API: %w", err)
	}
	router := apirouter.Handler()

	// Registriamo il frontend Vue.js come file statici
	router, err = registerWebUI(router)
	if err != nil {
		logger.WithError(err).Error("errore registrazione WebUI")
		return fmt.Errorf("registrazione WebUI: %w", err)
	}

	// Applichiamo il middleware CORS
	// (definito in cors.go, nella stessa cartella cmd/webapi/)
	router = applyCORSHandler(router)

	// Creiamo il server HTTP con i timeout dalla configurazione
	apiserver := http.Server{
		Addr:              cfg.Web.APIHost,
		Handler:           router,
		ReadTimeout:       cfg.Web.ReadTimeout,
		ReadHeaderTimeout: cfg.Web.ReadTimeout,
		WriteTimeout:      cfg.Web.WriteTimeout,
	}

	// 5. AVVIO IN GOROUTINE
	go func() {
		logger.Infof("API in ascolto su %s", apiserver.Addr)
		serverErrors <- apiserver.ListenAndServe()
		logger.Info("server API fermato")
	}()

	// 6. ATTESA: ERRORE FATALE O SEGNALE DI SPEGNIMENTO
	select {

	case err := <-serverErrors:
		// Il server è andato in crash per un errore non recuperabile
		return fmt.Errorf("errore server: %w", err)

	case sig := <-shutdown:
		// Abbiamo ricevuto Ctrl+C oppure SIGTERM (es. da Docker)
		logger.Infof("segnale %v ricevuto, avvio shutdown", sig)

		// Chiudiamo il router API (es. connessioni WebSocket se presenti)
		err := apirouter.Close()
		if err != nil {
			logger.WithError(err).Warning("errore shutdown apirouter")
		}

		// Diamo al server un timeout per finire le richieste in corso
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Web.ShutdownTimeout)
		defer cancel()

		// Spegniamo il server HTTP in modo pulito
		err = apiserver.Shutdown(ctx)
		if err != nil {
			logger.WithError(err).Warning("errore shutdown HTTP server")
			err = apiserver.Close()
		}

		// Gestiamo casi speciali di shutdown
		switch {
		case sig == syscall.SIGSTOP:
			return errors.New("problema di integrità ha causato lo shutdown")
		case err != nil:
			return fmt.Errorf("impossibile fermare il server in modo pulito: %w", err)
		}
	}

	return nil
}
