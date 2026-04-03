package main

import (
	"log"
	"net/http"
	"os"

	"github.com/DavidPareja14/calculadora-api-go-es/internal/server"
	"github.com/DavidPareja14/calculadora-api-go-es/internal/usecases"
)

func main() {
	casoUso := usecases.NuevoCalculadoraCasoUso()
	enrutador := server.NuevoEnrutador(casoUso)

	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = "8080"
	}

	direccion := ":" + puerto
	if err := http.ListenAndServe(direccion, enrutador); err != nil {
		log.Fatalf("No se pudo iniciar el servidor en el puerto %s: %v", puerto, err)
	}
}
