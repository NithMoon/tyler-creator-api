# ETAPA 1: Construcción (Builder)
FROM golang:1.26-alpine AS builder

# Instalamos certificados por si tu API hace peticiones HTTPS externas
RUN apk add --no-cache ca-certificates

WORKDIR /app
# Copiamos archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiamos el código y compilamos
COPY . .

# Compilamos (CGO_ENABLED=0 asegura que el binario sea estático y corra en Alpine)
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api/main.go

# ETAPA 2: Ejecución (Final)
FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# Traemos solo el ejecutable de la etapa anterior
COPY --from=builder /app/main .

# Exponemos el puerto de la API
EXPOSE 8080

#Ejecutamos
CMD ["./main"]