package middleware

import (
	"net/http"
)

// ApiKeyAuth es nuestro "Guardia de Seguridad"
// Recibe la llave esperada y el Handler original que queremos proteger
func ApiKeyAuth(expectedKey string, next http.HandlerFunc) http.HandlerFunc {
	
	// Retornamos una nueva función que cumple con la firma de http.HandlerFunc
	return func(w http.ResponseWriter, r *http.Request) {
		
		// 1. REGLA PÚBLICA: Si solo quieren leer datos (GET), los dejamos pasar directo
		if r.Method == http.MethodGet {
			next(w, r) // Le pasa el control a tu Handler
			return
		}

		// 2. REGLA PRIVADA: Si quieren modificar, buscamos la llave en los Headers
		clientKey := r.Header.Get("X-API-KEY")

		// 3. VALIDACIÓN: Comparamos la llave del cliente con la nuestra
		if clientKey != expectedKey {
			// Si no la trae o es incorrecta, lo rebotamos
			http.Error(w, `{"error": "Acceso denegado: API Key invalida o ausente"}`, http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}