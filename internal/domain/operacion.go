package domain

// Operacion representa una operación aritmética soportada por la calculadora.
type Operacion string

const (
	OperacionSumar       Operacion = "sumar"
	OperacionRestar      Operacion = "restar"
	OperacionMultiplicar Operacion = "multiplicar"
	OperacionDividir     Operacion = "dividir"
)

// OperacionDesdeCadena valida y convierte una cadena en un tipo Operacion.
func OperacionDesdeCadena(s string) (Operacion, error) {
	switch Operacion(s) {
	case OperacionSumar, OperacionRestar, OperacionMultiplicar, OperacionDividir:
		return Operacion(s), nil
	default:
		return "", ErrOperacionInvalida
	}
}
