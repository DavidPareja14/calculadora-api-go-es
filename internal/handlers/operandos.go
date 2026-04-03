package handlers

import (
	"errors"
	"net/http"
	"strconv"
)

// LeerOperandosConsulta obtiene y valida los parámetros de consulta "a" y "b".
func LeerOperandosConsulta(r *http.Request) (a float64, b float64, err error) {
	q := r.URL.Query()
	aCadena := q.Get("a")
	bCadena := q.Get("b")

	if aCadena == "" {
		return 0, 0, errors.New("El parámetro 'a' es obligatorio y debe ser numérico.")
	}
	if bCadena == "" {
		return 0, 0, errors.New("El parámetro 'b' es obligatorio y debe ser numérico.")
	}

	a, err = strconv.ParseFloat(aCadena, 64)
	if err != nil {
		return 0, 0, errors.New("El parámetro 'a' es obligatorio y debe ser numérico.")
	}

	b, err = strconv.ParseFloat(bCadena, 64)
	if err != nil {
		return 0, 0, errors.New("El parámetro 'b' es obligatorio y debe ser numérico.")
	}

	return a, b, nil
}
