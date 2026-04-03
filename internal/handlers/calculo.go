package handlers

import (
	"errors"
	"net/http"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/domain"
	"github.com/DavidPareja14/calculadora-api-go-es/internal/usecases"
)

func ejecutarCalculo(w http.ResponseWriter, r *http.Request, casoUso usecases.CalculadoraCasoUso, operacion string) {
	a, b, err := LeerOperandosConsulta(r)
	if err != nil {
		escribirJSON(w, http.StatusBadRequest, cuerpoError{Error: err.Error()})
		return
	}

	resultado, err := casoUso.Calcular(operacion, a, b)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrDivisionPorCero), errors.Is(err, domain.ErrOperacionInvalida):
			escribirJSON(w, http.StatusBadRequest, cuerpoError{Error: err.Error()})
			return
		default:
			escribirJSON(w, http.StatusInternalServerError, cuerpoError{Error: "Ocurrió un error interno al calcular."})
			return
		}
	}

	escribirJSON(w, http.StatusOK, cuerpoExitoCalculo{
		Operacion: operacion,
		A:         a,
		B:         b,
		Resultado: resultado,
	})
}
