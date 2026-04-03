package domain

import "errors"

var (
	// ErrOperacionInvalida indica que la cadena de operación no corresponde a ninguna operación conocida.
	ErrOperacionInvalida = errors.New("La operación indicada no es válida.")

	// ErrDivisionPorCero indica que no se puede dividir entre cero.
	ErrDivisionPorCero = errors.New("No se puede dividir por cero.")
)
