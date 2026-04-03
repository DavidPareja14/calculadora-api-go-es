package handlers

import (
	"net/http"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/usecases"
)

// Restar expone el manejador HTTP para GET /restar.
func Restar(casoUso usecases.CalculadoraCasoUso) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ejecutarCalculo(w, r, casoUso, "restar")
	}
}
