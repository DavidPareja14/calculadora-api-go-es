package handlers

import (
	"net/http"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/usecases"
)

// Multiplicar expone el manejador HTTP para GET /multiplicar.
func Multiplicar(casoUso usecases.CalculadoraCasoUso) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ejecutarCalculo(w, r, casoUso, "multiplicar")
	}
}
