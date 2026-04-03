package usecases

import "github.com/DavidPareja14/calculadora-api-go-es/internal/domain"

// calculadoraServicio implementa CalculadoraCasoUso aplicando las reglas del dominio.
type calculadoraServicio struct{}

// NuevoCalculadoraCasoUso expone la implementación concreta del caso de uso.
func NuevoCalculadoraCasoUso() CalculadoraCasoUso {
	return &calculadoraServicio{}
}

func (*calculadoraServicio) Calcular(operacion string, a float64, b float64) (float64, error) {
	op, err := domain.OperacionDesdeCadena(operacion)
	if err != nil {
		return 0, err
	}

	switch op {
	case domain.OperacionSumar:
		return a + b, nil
	case domain.OperacionRestar:
		return a - b, nil
	case domain.OperacionMultiplicar:
		return a * b, nil
	case domain.OperacionDividir:
		if b == 0 {
			return 0, domain.ErrDivisionPorCero
		}
		return a / b, nil
	default:
		return 0, domain.ErrOperacionInvalida
	}
}
