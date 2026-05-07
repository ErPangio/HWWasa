package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ardanlabs/conf"
)

var ErrHelpWanted = conf.ErrHelpWanted

// WebAPIConfiguration contiene tutte le impostazioni del programma.
// Identica struttura al progetto Fantastic Coffee del professore.
type WebAPIConfiguration struct {

	// Config permette di specificare un file di configurazione YAML
	Config struct {
		Path string `conf:"default:/conf/config.yml"`
	}

	// Web contiene le impostazioni del server HTTP
	Web struct {
		APIHost         string        `conf:"default:0.0.0.0:3000"`
		DebugHost       string        `conf:"default:0.0.0.0:4000"`
		ReadTimeout     time.Duration `conf:"default:5s"`
		WriteTimeout    time.Duration `conf:"default:5s"`
		ShutdownTimeout time.Duration `conf:"default:5s"`
	}

	// Debug attiva i log dettagliati
	Debug bool

	// DB contiene le impostazioni del database SQLite
	DB struct {
		Filename string `conf:"default:wasatext.db"`
	}
}

func loadConfiguration() (WebAPIConfiguration, error) {
	var cfg WebAPIConfiguration

	if err := conf.Parse(os.Args[1:], "WASATEXT", &cfg); err != nil {
		if errors.Is(err, conf.ErrHelpWanted) {
			usage, _ := conf.Usage("WASATEXT", &cfg)
			_, _ = fmt.Fprintln(os.Stdout, usage)
			return cfg, ErrHelpWanted
		}
		return cfg, err
	}

	return cfg, nil
}
