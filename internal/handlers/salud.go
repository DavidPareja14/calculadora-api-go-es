package handlers

import "net/http"

// Salud expone el manejador HTTP para GET /salud.
func Salud() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		escribirJSON(w, http.StatusOK, cuerpoSalud{Estado: "ok"})
	}
}
