package middleware

//guardia de seguridad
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

func CORS(next http.HandlerFunc) http.HandlerFunc{

	return func(w http.ResponseWriter, r *http.Request){
		// 🌐 1. Permiso de Origen: ¿Qué URL frontal tiene permitido conectarse?
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		//🛠️ 2. Permiso de Métodos: ¿Qué acciones aceptamos?
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST ,PUT, DELETE, OPTIONS")
		// 🔑 3. Permiso de Encabezados: ¿Qué datos extra puede traer la petición?
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-KEY")


		// 🛑 4. Vuelo de reconocimiento: Si es OPTIONS, confirmamos permisos al navegador y cortamos el flujo aquí.
		if r.Method == http.MethodOptions{
			w.WriteHeader(http.StatusOK)
			return
		}
		// 🟢 5. Petición real: Si es GET/POST/PUT/DELETE, dejamos que pase a la siguiente capa.
		next(w,r)
	}
}