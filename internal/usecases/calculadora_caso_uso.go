package usecases

// CalculadoraCasoUso define el contrato del caso de uso de cálculo.
type CalculadoraCasoUso interface {
	Calcular(operacion string, a float64, b float64) (float64, error)
}
