package service

//Chef
//solo se decidir que hacer con los datos
import (
	"errors"
	"tyler-api/internal/model"
	"tyler-api/internal/store"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service{
	return &Service{
		store: s,
	}
}

func (s *Service) ObtenerTodasLasCanciones() ([]*model.Cancion, error){
	return s.store.GetAll()
}

func (s *Service) ObtenerCancionPorId(id int)(*model.Cancion, error){
	return s.store.GetByID(id)
}

func (s *Service) CrearCancion(cancion *model.Cancion) (*model.Cancion, error){
	return s.store.Create(cancion)
}

func (s *Service) UpdateCancion(id int, cancion *model.Cancion) (*model.Cancion, error){
	return s.store.Update(id, cancion)
}

func (s *Service) BorrarCancion(id int) error{
	if id <= 0{
		return errors.New("La cancion no existe")
	}

	return s.store.Delete(id)
}