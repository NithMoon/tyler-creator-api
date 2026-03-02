# ETAPA 1: Construcción (Builder)
FROM golang:1.26-alpine AS builder
WORKDIR /app
# Copiamos archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download
# Copiamos el código y compilamos
COPY . .
RUN go build -o main ./backend/cmd/api/main.go

# ETAPA 2: Ejecución (Final)
FROM alpine:latest
WORKDIR /root/
# Traemos solo el ejecutable de la etapa anterior
COPY --from=builder /app/main .
# Copiamos el .env para que la API sepa a dónde conectarse
COPY --from=builder /app/.env .

# Exponemos el puerto de la API
EXPOSE 8080
CMD ["./main"]