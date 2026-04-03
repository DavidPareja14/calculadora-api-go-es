package handlers

import (
	"encoding/json"
	"net/http"
)

type cuerpoExitoCalculo struct {
	Operacion string  `json:"operacion"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
	Resultado float64 `json:"resultado"`
}

type cuerpoError struct {
	Error string `json:"error"`
}

type cuerpoSalud struct {
	Estado string `json:"estado"`
}

func escribirJSON(w http.ResponseWriter, codigo int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(cuerpo)
}
