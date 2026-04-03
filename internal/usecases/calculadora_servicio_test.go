package usecases

import (
	"errors"
	"testing"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/domain"
)

func TestCalcular(t *testing.T) {
	t.Parallel()

	casoUso := NuevoCalculadoraCasoUso()

	pruebas := []struct {
		nombre        string
		operacion     string
		a             float64
		b             float64
		resultado     float64
		errorEsperado error
	}{
		{
			nombre:    "suma exitosa",
			operacion: "sumar",
			a:         10,
			b:         5,
			resultado: 15,
		},
		{
			nombre:    "resta exitosa",
			operacion: "restar",
			a:         10,
			b:         5,
			resultado: 5,
		},
		{
			nombre:    "multiplicacion exitosa",
			operacion: "multiplicar",
			a:         10,
			b:         5,
			resultado: 50,
		},
		{
			nombre:    "division exitosa",
			operacion: "dividir",
			a:         10,
			b:         5,
			resultado: 2,
		},
		{
			nombre:        "division por cero",
			operacion:     "dividir",
			a:             10,
			b:             0,
			errorEsperado: domain.ErrDivisionPorCero,
		},
		{
			nombre:        "operacion invalida",
			operacion:     "potencia",
			a:             2,
			b:             3,
			errorEsperado: domain.ErrOperacionInvalida,
		},
	}

	for _, prueba := range pruebas {
		prueba := prueba
		t.Run(prueba.nombre, func(t *testing.T) {
			t.Parallel()

			resultado, err := casoUso.Calcular(prueba.operacion, prueba.a, prueba.b)

			if prueba.errorEsperado != nil {
				if !errors.Is(err, prueba.errorEsperado) {
					t.Fatalf("se esperaba error %v, se obtuvo %v", prueba.errorEsperado, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("no se esperaba error, se obtuvo %v", err)
			}

			if resultado != prueba.resultado {
				t.Fatalf("resultado inesperado: se esperaba %v, se obtuvo %v", prueba.resultado, resultado)
			}
		})
	}
}
