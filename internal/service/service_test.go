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

func (m *mockStore) GetAll() ([]*model.Cancion, error){
	return nil,nil
}

func (m *mockStore) GetByID(id int)(*model.Cancion, error){
	return nil,nil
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
func TestBorrarCancion_FallaConIDInvalido(t *testing.T) {
	// 🟢 ARRANGE (Preparar)
	// Instanciamos nuestro impostor (mock) y se lo pasamos al Service
	miStoreFalso := &mockStore{}
	miServicio := New(miStoreFalso)

	// 🟡 ACT (Actuar)
	// Intentamos borrar la canción con un ID inválido (ejemplo: 0 o -5)
	err := miServicio.BorrarCancion(0)

	// 🔴 ASSERT (Afirmar)
	// 1. Verificamos que SÍ haya dado un error (porque el ID es 0)
	if err == nil {
		t.Errorf("Se esperaba un error por enviar un ID 0, pero no dio ningún error")
	}

	// 2. Verificamos que el mensaje del error sea EXACTAMENTE el de tu validación
	mensajeEsperado := "La cancion no existe"
	if err != nil && err.Error() != mensajeEsperado {
		t.Errorf("Se esperaba el error '%s', pero se obtuvo '%s'", mensajeEsperado, err.Error())
	}
}