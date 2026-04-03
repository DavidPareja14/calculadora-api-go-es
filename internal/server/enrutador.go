package server

import (
	"net/http"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/handlers"
	"github.com/DavidPareja14/calculadora-api-go-es/internal/usecases"
	"github.com/go-chi/chi/v5"
)

// NuevoEnrutador configura el router Chi con todas las rutas de la API.
func NuevoEnrutador(casoUso usecases.CalculadoraCasoUso) http.Handler {
	r := chi.NewRouter()

	r.Get("/sumar", handlers.Sumar(casoUso))
	r.Get("/restar", handlers.Restar(casoUso))
	r.Get("/multiplicar", handlers.Multiplicar(casoUso))
	r.Get("/dividir", handlers.Dividir(casoUso))
	r.Get("/salud", handlers.Salud())

	return r
}
