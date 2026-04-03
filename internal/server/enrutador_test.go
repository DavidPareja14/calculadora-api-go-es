package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/usecases"
)

func TestEndpointSumarExitoso(t *testing.T) {
	t.Parallel()

	enrutador := NuevoEnrutador(usecases.NuevoCalculadoraCasoUso())
	solicitud := httptest.NewRequest(http.MethodGet, "/sumar?a=10&b=5", nil)
	respuesta := httptest.NewRecorder()

	enrutador.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusOK {
		t.Fatalf("codigo inesperado: se esperaba %d, se obtuvo %d", http.StatusOK, respuesta.Code)
	}

	var cuerpo struct {
		Operacion string  `json:"operacion"`
		A         float64 `json:"a"`
		B         float64 `json:"b"`
		Resultado float64 `json:"resultado"`
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("no se pudo interpretar el cuerpo JSON: %v", err)
	}

	if cuerpo.Operacion != "sumar" || cuerpo.A != 10 || cuerpo.B != 5 || cuerpo.Resultado != 15 {
		t.Fatalf("respuesta inesperada: %+v", cuerpo)
	}
}

func TestEndpointSumarParametroInvalido(t *testing.T) {
	t.Parallel()

	enrutador := NuevoEnrutador(usecases.NuevoCalculadoraCasoUso())
	solicitud := httptest.NewRequest(http.MethodGet, "/sumar?a=abc&b=5", nil)
	respuesta := httptest.NewRecorder()

	enrutador.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusBadRequest {
		t.Fatalf("codigo inesperado: se esperaba %d, se obtuvo %d", http.StatusBadRequest, respuesta.Code)
	}

	var cuerpo struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("no se pudo interpretar el cuerpo JSON: %v", err)
	}

	const mensajeEsperado = "El parámetro 'a' es obligatorio y debe ser numérico."
	if cuerpo.Error != mensajeEsperado {
		t.Fatalf("mensaje inesperado: se esperaba %q, se obtuvo %q", mensajeEsperado, cuerpo.Error)
	}
}

func TestEndpointDividirPorCero(t *testing.T) {
	t.Parallel()

	enrutador := NuevoEnrutador(usecases.NuevoCalculadoraCasoUso())
	solicitud := httptest.NewRequest(http.MethodGet, "/dividir?a=10&b=0", nil)
	respuesta := httptest.NewRecorder()

	enrutador.ServeHTTP(respuesta, solicitud)

	if respuesta.Code != http.StatusBadRequest {
		t.Fatalf("codigo inesperado: se esperaba %d, se obtuvo %d", http.StatusBadRequest, respuesta.Code)
	}

	var cuerpo struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("no se pudo interpretar el cuerpo JSON: %v", err)
	}

	const mensajeEsperado = "No se puede dividir por cero."
	if cuerpo.Error != mensajeEsperado {
		t.Fatalf("mensaje inesperado: se esperaba %q, se obtuvo %q", mensajeEsperado, cuerpo.Error)
	}
}
