package service

//Chef
//solo se decidir que hacer con los datos
import (
	"errors"
	"slices"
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

func (s *Service) ObtenerTodasLasCanciones(limit,offset int) ([]*model.Cancion, error){

	switch {
    case offset < 0:
        return nil, errors.New("el offset no puede ser negativo")

    case limit <= 0:
        limit = 10 

    case limit > 100:
        return nil, errors.New("no puedes solicitar más de 100 canciones por petición")
    }
	
	return s.store.GetAll(limit, offset)
}

func (s *Service) ObtenerCancionPorId(id int)(*model.Cancion, error){
	if id <=0{
		return nil, errors.New("ID invalido")
	}

	return s.store.GetByID(id)
}

func (s *Service) CrearCancion(cancion *model.Cancion) (*model.Cancion, error){

	cancionExistente, err := s.store.GetByID(cancion.ID)
	switch{
	case cancion.ID <= 0:
		return nil, errors.New("ID invalido")

	case err !=nil:
		return nil, err

	case cancionExistente == nil:
		return nil,errors.New("La cancion no existe")

	case cancion.Duracion_Seg <= 0:
		return nil, errors.New("La duracion no puede ser negativa o cero")

	case cancion.Titulo == "":
		return nil, errors.New("El titulo no puede estar vacio")

	case len(cancion.Artistas_Inv) == 0:
		return nil, errors.New("Los artistas invitados no pueden estar vacios")
	}

	return s.store.Create(cancion)
}

func (s *Service) UpdateCancion(id int, cancion *model.Cancion) (*model.Cancion, error){

	cancionExistente, err := s.store.GetByID(id)
	switch{
	case id <= 0:
		return nil, errors.New("ID invalido")

	case err !=nil:
		return nil, err

	case cancionExistente == nil:
		return nil,errors.New("La cancion no existe")

	case cancion.Duracion_Seg <= 0:
		return nil, errors.New("La duracion no puede ser negativa o cero")

	case cancion.Duracion_Seg < cancionExistente.Duracion_Seg:
		return nil, errors.New("La duracion no puede ser menor a la original")

	case cancion.Titulo == cancionExistente.Titulo && slices.Equal(cancion.Artistas_Inv,cancionExistente.Artistas_Inv):
		return nil, errors.New("Este titulo de cancion ya esta asignada a un artista")
	}

	
	return s.store.Update(id, cancion);

}

func (s *Service) BorrarCancion(id int) error{

	cancion, err := s.store.GetByID(id)
	switch{
	case id <= 0:
		return errors.New("ID invalido")

	case err != nil:
		return err
	
	case cancion == nil:
		return errors.New("La cancion no existe")
	}

	return s.store.Delete(id)
}