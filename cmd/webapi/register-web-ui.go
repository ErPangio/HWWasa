//go:build webui

package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	// Importiamo il package webui che contiene i file compilati di Vue.js
	// Questo package esiste solo dopo aver compilato il frontend
	"github.com/ErPangio/HWWasa/webui"
)

// registerWebUI serve i file statici del frontend Vue.js.
// Viene usato quando il progetto viene compilato CON il tag "webui",
// cioè quando si vuole distribuire il progetto completo (es. con Docker).
func registerWebUI(hdl http.Handler) (http.Handler, error) {

	// Prendiamo la sottocartella "dist" dai file embedded del frontend
	// "dist" è la cartella che Vite (il build tool di Vue) crea
	// quando compili il frontend con "npm run build"
	distDirectory, err := fs.Sub(webui.Dist, "dist")
	if err != nil {
		return nil, fmt.Errorf("errore embedding WebUI dist/ directory: %w", err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Se la richiesta inizia con "/dashboard/", serviamo i file del frontend
		if strings.HasPrefix(r.RequestURI, "/dashboard/") {
			http.StripPrefix("/dashboard/", http.FileServer(http.FS(distDirectory))).ServeHTTP(w, r)
			return
		}

		// Altrimenti passiamo la richiesta al router API normalmente
		hdl.ServeHTTP(w, r)

	}), nil
}