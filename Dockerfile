# Etapa de compilación
FROM golang:1.22-alpine AS construir

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -ldflags="-s -w" -o /api ./cmd/api

# Imagen de ejecución
FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=construir /api ./api

ENV PUERTO=8080

EXPOSE 8080

USER nobody:nobody

ENTRYPOINT ["/app/api"]
