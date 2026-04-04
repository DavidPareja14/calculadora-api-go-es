# calculadora-api-go-es

API REST en **Go** que expone operaciones aritméticas básicas (suma, resta, multiplicación y división) mediante **Chi** y **Clean Architecture**. Servicio pensado como base para comparar consumo de tokens en prompts en español frente a otros idiomas.

## Arquitectura

El código sigue una separación explícita de capas:

| Capa | Ubicación | Rol |
|------|-----------|-----|
| Entrega (HTTP) | `internal/handlers` | Manejadores: lectura de parámetros, respuestas JSON y códigos HTTP. |
| Aplicación | `internal/usecases` | Caso de uso único `Calcular`: orquesta la operación sobre el dominio. |
| Dominio | `internal/domain` | Tipos de operación, validación de operaciones y errores de negocio. |
| Infraestructura HTTP | `internal/server` | Router **Chi** y registro de rutas. |
| Punto de entrada | `cmd/api/main.go` | Composición manual de dependencias e inicio del servidor. |

## Requisitos

- Go **1.22** o superior
- (Opcional) **Docker** para ejecutar en contenedor

## Ejecución local

Desde la raíz del repositorio:

```bash
go run ./cmd/api
```

Por defecto el servicio escucha en el puerto **8080**. Puede cambiarse con la variable de entorno **`PUERTO`**:

```bash
PUERTO=3000 go run ./cmd/api
```

## Docker

Construcción multi-etapa: compilación con la imagen oficial de Go y ejecución en **Alpine**.

```bash
docker build -t calculadora-api-go-es .
docker run --rm -p 8080:8080 -e PUERTO=8080 calculadora-api-go-es
```

Si usa otro puerto dentro del contenedor, mapee el puerto del host en consecuencia, por ejemplo:

```bash
docker run --rm -p 3000:3000 -e PUERTO=3000 calculadora-api-go-es
```

## Endpoints

| Método y ruta | Descripción |
|---------------|-------------|
| `GET /sumar?a=&b=` | Suma de `a` y `b`. |
| `GET /restar?a=&b=` | Resta de `a` y `b`. |
| `GET /multiplicar?a=&b=` | Producto de `a` y `b`. |
| `GET /dividir?a=&b=` | Cociente de `a` entre `b` (no permite `b = 0`). |
| `GET /salud` | Comprobación de que el servicio responde. |

Los parámetros `a` y `b` son obligatorios en las rutas de cálculo y deben ser números reales.

### Respuesta exitosa (cálculo)

Ejemplo para suma (HTTP 200):

```json
{
  "operacion": "sumar",
  "a": 10,
  "b": 5,
  "resultado": 15
}
```

### Respuesta de salud (HTTP 200)

```json
{
  "estado": "ok"
}
```

### Errores (HTTP 400)

Formato uniforme:

```json
{
  "error": "mensaje descriptivo en español"
}
```

## Ejemplos con curl

Asumiendo el servicio en `localhost:8080`:

```bash
curl -s "http://localhost:8080/sumar?a=10&b=5"
curl -s "http://localhost:8080/restar?a=10&b=5"
curl -s "http://localhost:8080/multiplicar?a=10&b=5"
curl -s "http://localhost:8080/dividir?a=10&b=5"
curl -s "http://localhost:8080/salud"
```

Error por parámetro no numérico:

```bash
curl -s "http://localhost:8080/sumar?a=x&b=5"
```

División por cero:

```bash
curl -s "http://localhost:8080/dividir?a=10&b=0"
```

## Pruebas

Ejecutar toda la suite de tests del proyecto:

```bash
go test ./...
```

Incluye pruebas unitarias del caso de uso `Calcular` y pruebas HTTP con `net/http/httptest` sobre el enrutador.

## Especificación

El comportamiento detallado se describe en `docs/especificacion_calculadora_api.md`.

## Prompt en español

-> El siguiente prompt fue el que utilicé para crear la aplicación.

Implementa el proyecto siguiendo exactamente la especificación definida en:

`docs/especificacion_calculadora_api.md`

Reglas obligatorias:
- Todo debe quedar en español (README, errores, respuestas JSON, comentarios).
- Usar Clean Architecture.
- Usar Chi (`github.com/go-chi/chi/v5`).
- Incluir tests.
- Incluir Dockerfile.
- Incluir README.

Implementa por fases obligatorias:
1. Estructura base del proyecto.
2. Dominio y caso de uso `Calcular`.
3. Handlers y rutas HTTP.
4. Pruebas.
5. Dockerfile y README.

Al finalizar cada fase:
- detente inmediatamente,
- no expliques nada adicional,
- solo responde: "Fase X completada. Escribe 'continúa' para seguir."

No continúes con la siguiente fase hasta que yo diga: "continúa".