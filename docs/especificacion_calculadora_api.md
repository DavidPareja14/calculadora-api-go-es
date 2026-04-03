# Especificación (SDD) – API REST Calculadora en Go (Clean Architecture + Chi)

## 1. Objetivo del proyecto
Construir una aplicación pequeña en **Golang** que exponga un **API REST** para realizar operaciones matemáticas básicas:

- suma
- resta
- multiplicación
- división

El objetivo principal del proyecto es servir como base para comparar el consumo de tokens entre prompts en español vs inglés.  
Por lo tanto, el desarrollo debe ser **limpio**, **bien estructurado**, **reproducible** y con buenas prácticas.

---

## 2. Reglas de idioma (OBLIGATORIO)
⚠️ **Todo el contenido debe estar completamente en español.**

Esto incluye:

- nombres de carpetas y archivos (si aplica)
- comentarios en código
- documentación (README)
- mensajes de error
- respuestas JSON del API
- texto generado en la respuesta final

**Prohibido mezclar inglés y español.**

---

## 3. Especificación funcional (Functional Spec)

### 3.1 Endpoints requeridos
La API debe exponer 4 endpoints independientes:

- `GET /sumar?a={num}&b={num}`
- `GET /restar?a={num}&b={num}`
- `GET /multiplicar?a={num}&b={num}`
- `GET /dividir?a={num}&b={num}`

Donde:

- `a` y `b` son números reales (`float64`)
- ambos son obligatorios

---

### 3.2 Respuesta exitosa
Para respuestas exitosas, la API debe devolver HTTP 200 con JSON como:

```json
{
  "operacion": "sumar",
  "a": 10,
  "b": 5,
  "resultado": 15
}
```

---

### 3.3 Manejo de errores

#### 3.3.1 Parámetros faltantes o inválidos
Si faltan parámetros, son inválidos o no se pueden convertir a número:

- responder con HTTP 400
- devolver JSON con un mensaje claro

Ejemplo:

```json
{
  "error": "El parámetro 'a' es obligatorio y debe ser numérico."
}
```

---

#### 3.3.2 División por cero
Caso especial: división por cero

- responder con HTTP 400
- devolver JSON:

```json
{
  "error": "No se puede dividir por cero."
}
```

---

### 3.4 Healthcheck
Debe existir un endpoint adicional:

- `GET /salud`

Respuesta HTTP 200:

```json
{
  "estado": "ok"
}
```

---

## 4. Especificación técnica (Technical Spec)

### 4.1 Arquitectura requerida
La aplicación debe seguir principios de **Clean Architecture**, separando responsabilidades en capas claras.

Debe existir separación explícita de:

- capa de entrega (handlers HTTP)
- capa de aplicación (caso de uso)
- capa de dominio (tipos, reglas, errores)

---

### 4.2 Caso de uso único
Se debe implementar un solo caso de uso (use case) llamado por ejemplo:

- `Calcular(operacion, a, b)`

Este caso de uso debe soportar:

- sumar
- restar
- multiplicar
- dividir

La operación debe representarse como un tipo controlado, por ejemplo:

- constantes en dominio (`OperacionSumar`, `OperacionRestar`, etc.)
- o un tipo enum-like basado en string

Si se recibe una operación inválida, se debe retornar un error.

---

### 4.3 Interfaz del caso de uso
El handler no debe depender de una implementación concreta.

Debe existir una interfaz como:

```go
type CalculadoraCasoUso interface {
	Calcular(operacion string, a float64, b float64) (float64, error)
}
```

Y una implementación concreta que cumpla esa interfaz.

---

### 4.4 Handlers
Debe existir un handler por endpoint:

- handler de suma
- handler de resta
- handler de multiplicación
- handler de división
- handler de salud

Cada handler debe:

1. leer `a` y `b` desde query params
2. validar que existan
3. convertirlos a `float64`
4. llamar al caso de uso con la operación correspondiente
5. devolver respuesta JSON

---

### 4.5 Router obligatorio
Se debe usar el router:

- `github.com/go-chi/chi/v5`

No se debe usar Gin ni frameworks alternativos.

---

### 4.6 Inyección de dependencias (manual)
No se debe usar frameworks de inyección de dependencias.

Toda la composición debe hacerse manualmente en el `main.go` (composition root).

El `main.go` debe:

- crear la implementación del caso de uso
- inyectarla en los handlers
- registrar las rutas
- iniciar el servidor

---

### 4.7 Manejo de errores estandarizado
Debe existir una forma consistente de devolver errores JSON.

Los handlers deben devolver siempre un formato uniforme:

```json
{
  "error": "mensaje de error"
}
```

---

## 5. Estructura de carpetas requerida
El proyecto debe organizarse con una estructura profesional. Ejemplo sugerido:

```text
/cmd/api/main.go
/internal/domain
/internal/usecases
/internal/handlers
/internal/server
```

Notas:

- `cmd/api/main.go` debe ser el punto de entrada
- `internal/domain` debe contener reglas de negocio simples (tipos, constantes, errores)
- `internal/usecases` debe contener la implementación del caso de uso
- `internal/handlers` debe contener handlers HTTP
- `internal/server` puede contener configuración del router y servidor (opcional)

---

## 6. Pruebas (Testing Spec)

### 6.1 Pruebas unitarias obligatorias
Debe haber pruebas unitarias del caso de uso `Calcular` que cubran:

- suma
- resta
- multiplicación
- división
- división por cero
- operación inválida

Framework permitido:

- `testing` estándar de Go

---

### 6.2 Pruebas HTTP (recomendadas)
Idealmente incluir pruebas HTTP usando:

- `net/http/httptest`

Validar al menos:

- endpoint `/sumar` exitoso
- error por parámetro inválido
- error por división por cero

---

## 7. Dockerización

### 7.1 Dockerfile obligatorio
Debe incluir un `Dockerfile` funcional usando multi-stage build:

- build en imagen oficial de Go
- runtime en imagen ligera (por ejemplo alpine)

El contenedor debe:

- compilar la aplicación
- ejecutar el binario
- exponer el puerto configurado

---

### 7.2 docker-compose (opcional)
Si se incluye, debe permitir levantar el servicio fácilmente con:

```bash
docker compose up --build
```

---

## 8. Configuración de ejecución

### 8.1 Puerto por defecto
Debe correr por defecto en el puerto:

- `8080`

Debe permitir configuración por variable de entorno:

- `PUERTO`

Si no existe, debe usar `8080`.

---

## 9. Estándares de calidad
El código debe cumplir:

- buenas prácticas idiomáticas de Go
- manejo correcto de errores
- funciones pequeñas y claras
- nombres descriptivos
- separación real de responsabilidades
- evitar duplicación de lógica entre handlers

---

## 10. Documentación (README)
Debe existir un README en español que incluya:

- descripción del proyecto
- arquitectura general (capas)
- cómo correr localmente
- cómo correr con Docker
- ejemplos de requests (curl)
- cómo ejecutar pruebas

---

## 11. Entregables obligatorios
El resultado final debe incluir:

- código fuente completo
- estructura Clean Architecture
- endpoints funcionando
- pruebas unitarias
- Dockerfile funcional
- README completo

---

## 12. Plan de tareas sugerido (Task Breakdown)

1. Crear estructura base del proyecto
2. Implementar dominio (constantes/tipos de operación y errores)
3. Implementar interfaz y caso de uso `Calcular`
4. Implementar handlers HTTP por endpoint
5. Configurar router con Chi
6. Implementar healthcheck
7. Implementar pruebas unitarias del caso de uso
8. Implementar pruebas básicas HTTP (recomendado)
9. Crear Dockerfile
10. Crear README con instrucciones y ejemplos

---

## 13. Validación final obligatoria
Al finalizar, se debe incluir una sección en la respuesta con:

- listado de endpoints
- ejemplos curl
- comando para correr pruebas
- comando para construir y ejecutar con Docker
