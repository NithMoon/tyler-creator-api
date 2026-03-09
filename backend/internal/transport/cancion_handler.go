package transport

//mesero
//yo solo entiendo el pedido(http) y entrego la respuesta
import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"tyler-api/internal/model"
	"tyler-api/internal/service"
)

type CancionHandler struct {
	service *service.Service
}

func New(s *service.Service) *CancionHandler{
	return &CancionHandler{
		service: s,
	}
}

func (h *CancionHandler) HandleCanciones(w http.ResponseWriter, r *http.Request){
	switch r.Method{
	case http.MethodGet:
        // 1. Leemos los parámetros de la URL (si no existen, devuelven "")
        limitStr := r.URL.Query().Get("limit")
        offsetStr := r.URL.Query().Get("offset")

        // 2. Convertimos a enteros y ponemos valores por defecto si están vacíos o mal escritos
        limit, err := strconv.Atoi(limitStr)
        if err != nil || limit <= 0 {
            limit = 10 // Valor por defecto: 10 canciones
        }

        offset, err := strconv.Atoi(offsetStr)
        if err != nil || offset < 0 {
            offset = 0 // Valor por defecto: empezar desde el principio
        }

        // 3. Ahora SÍ llamamos al Service pasándole los números
        canciones, err := h.service.ObtenerTodasLasCanciones(limit, offset)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(canciones)
		
	case http.MethodPost:
		var cancion model.Cancion
		if err := json.NewDecoder(r.Body).Decode(&cancion); err != nil{
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		created, err := h.service.CrearCancion(&cancion)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)

			
	default: http.Error(w, "Metodo no disponible", http.StatusMethodNotAllowed)
	}
}

func (h *CancionHandler) HandleCancionByID(w http.ResponseWriter, r *http.Request){
	idStr := strings.TrimPrefix(r.URL.Path, "/canciones/")
	id, err := strconv.Atoi(idStr)
	if err != nil{
		http.Error(w, "no lo encontre", http.StatusBadRequest)
		return
	}

	switch r.Method{
	case http.MethodGet:
		cancion, err := h.service.ObtenerCancionPorId(id)
		if err != nil{
			http.Error(w, "No lo encontramos", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cancion)


	case http.MethodPut:
		var cancion model.Cancion
		if err:= json.NewDecoder(r.Body).Decode(&cancion); err != nil {
			http.Error(w,"input invalido", http.StatusBadRequest)
			return
		}	
		
		cancion.ID = id

		updated, err := h.service.UpdateCancion(id, &cancion); if err != nil{
			http.Error(w,err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)


	case http.MethodDelete:
		err := h.service.BorrarCancion(id); if err != nil{
			http.Error(w, err.Error(),http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "metodo no disponible", http.StatusMethodNotAllowed)
	}
}