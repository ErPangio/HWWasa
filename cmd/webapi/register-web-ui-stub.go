//go:build !webui

package main

import "net/http"

// registerWebUI è uno stub vuoto.
// Viene usato quando il progetto viene compilato SENZA il tag "webui",
// cioè durante lo sviluppo quando il frontend non è ancora compilato.
// In questo caso la funzione non fa nulla e passa la richiesta
// direttamente al router API.
func registerWebUI(hdl http.Handler) (http.Handler, error) {
	return hdl, nil
}
