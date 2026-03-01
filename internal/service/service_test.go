package service

import (
	"testing"
	"tyler-api/internal/model"
)

// =========================================================
// 1. EL MOCK (El Doble de Acción de tu Base de Datos)
// =========================================================
// Creamos una estructura falsa que fingirá ser tu base de datos.
type mockStore struct{}

// Le implementamos el método Delete para que cumpla con tu interfaz Store.
// Como estamos probando el Service (validaciones), no nos importa la BD real.
func (m *mockStore) Delete(id int) error {
	return nil // Siempre fingimos que el borrado fue exitoso
}

func (m *mockStore) GetAll(limit,offset int) ([]*model.Cancion, error){
	return nil,nil
}

func (m *mockStore) GetByID(id int)(*model.Cancion, error){
	if id == 99{
		return nil,nil
	}
	return &model.Cancion{ID: id, Titulo:"Cancion de prueba"},nil
}

func (m *mockStore) Create(cancion *model.Cancion) (*model.Cancion, error){
	return nil,nil
}

func (m *mockStore) Update(id int, cancion *model.Cancion) (*model.Cancion, error){
	return nil,nil
}


// =========================================================
// 2. LA PRUEBA (Test)
// =========================================================
func TestBorrarCancion_TableDriven(t *testing.T) {
    // --- PRE-ARRANGE ---
    // Definimos la tabla de casos. Esto es parte de la preparación global.
    tests := []struct {
        name          string
        id            int
        errorEsperado string
    }{
        {"ID cero", 0, "ID invalido"},            // Caso: Validación simple
        {"ID que no existe", 99, "La cancion no existe"}, // Caso: Tu nueva mejora (SELECT previo)
        {"ID valido", 4, ""},                     // Caso: Éxito (error nil)
    }

    // Instanciamos las dependencias una sola vez para todos los tests
    miStoreFalso := &mockStore{}
    miServicio := New(miStoreFalso)

    for _, tt := range tests {
        // t.Run crea un "sub-test" para cada fila de la tabla
        t.Run(tt.name, func(t *testing.T) {
            
            // 🟢 ARRANGE (Preparar)
            // En este caso, la preparación es simplemente tomar los datos 
            // de la fila actual (tt.id y tt.errorEsperado).
            idAProbar := tt.id

            // 🟡 ACT (Actuar)
            // Ejecutamos la función real que queremos testear.
            // Guardamos el resultado (err) para analizarlo luego.
            err := miServicio.BorrarCancion(idAProbar)

            // 🔴 ASSERT (Afirmar)
            // Comparamos el resultado obtenido con lo que dice nuestra tabla.
            
            // Caso A: No esperábamos error (errorEsperado es "")
            if tt.errorEsperado == "" {
                if err != nil {
                    t.Errorf("FAIL [%s]: No se esperaba error, pero se obtuvo: %v", tt.name, err)
                }
            } else {
                // Caso B: Sí esperábamos un error específico
                if err == nil {
                    t.Errorf("FAIL [%s]: Se esperaba error '%s', pero el resultado fue exitoso (nil)", tt.name, tt.errorEsperado)
                } else if err.Error() != tt.errorEsperado {
                    t.Errorf("FAIL [%s]: Se obtuvo error '%s', pero queríamos '%s'", tt.name, err.Error(), tt.errorEsperado)
                }
            }
        })
    }
}