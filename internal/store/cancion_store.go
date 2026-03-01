package store

//Bodega
//solo se como buscar guardar y borrar datos en la base de datos
import (
	"database/sql"
	"encoding/json"
	"errors"
	"tyler-api/internal/model"
)

type Store interface {
	GetByID(id int) (*model.Cancion, error)
	GetAll(limit,offset int) ([]*model.Cancion, error)
	Create(cancion *model.Cancion) (*model.Cancion, error)
	Update(id int, cancion *model.Cancion) (*model.Cancion, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store{
	return &store{db: db}
}

func (s *store) GetAll(limit, offset int)([]*model.Cancion, error){
	q:= `SELECT id, album_id, titulo, duracion_segundos, artistas_invitados FROM canciones LIMIT $1 OFFSET $2`
	rows, err := s.db.Query(q, limit, offset)

	if err !=  nil{
		return nil, err
	}
	defer rows.Close()
	
	var canciones []*model.Cancion
	for rows.Next(){
		c:= &model.Cancion{}
		if err:= rows.Scan(&c.ID,&c.Album_ID,&c.Titulo,&c.Duracion_Seg, &c.Artistas_Inv);err != nil{
			return nil, err
		}
		
		canciones = append(canciones, c)
	}
	return canciones, nil
}

func (s *store) GetByID(id int) (*model.Cancion, error){
	q:= `SELECT id, album_id, titulo, duracion_segundos, artistas_invitados FROM canciones WHERE id = $1`
	c:=  &model.Cancion{}

	err := s.db.QueryRow(q, id).Scan(&c.ID, &c.Album_ID, &c.Titulo, &c.Duracion_Seg, &c.Artistas_Inv)
	if err!= nil{
		return nil, err
	}
	return c, nil	
}

func (s *store) Create(cancion *model.Cancion) (*model.Cancion, error){
	artistasJSON, err := json.Marshal(cancion.Artistas_Inv)
    if err != nil {
        return nil, err
    }
	q:= `INSERT INTO canciones (album_id, titulo, duracion_segundos, artistas_invitados) 
		VALUES($1,$2,$3,$4) 
		RETURNING id`
	err = s.db.QueryRow(q,cancion.Album_ID, cancion.Titulo, cancion.Duracion_Seg, artistasJSON).Scan(&cancion.ID)
	
	if err != nil{
		return nil, err
	}

	return cancion, nil
}

func (s *store) Update(id int, cancion *model.Cancion) (*model.Cancion, error){
	artistasJSON, err := json.Marshal(cancion.Artistas_Inv)
    if err != nil {
        return nil, err
    }

	q:= `UPDATE canciones
		SET album_id = $1, titulo = $2, duracion_segundos =$3, artistas_invitados = $4
		WHERE id = $5
		RETURNING id`
	err = s.db.QueryRow(q,cancion.Album_ID, cancion.Titulo, cancion.Duracion_Seg, artistasJSON,id).Scan(&cancion.ID)
	
	if err !=nil{
		return nil, err
	}
	return cancion, nil
}

func (s *store) Delete(id int) error {
    q := `DELETE FROM canciones WHERE id = $1`
    
    res, err := s.db.Exec(q, id)
    if err != nil {
        return err
    }

    rowsAffected, _ := res.RowsAffected()
    if rowsAffected == 0 {
        return errors.New("Cancion no encontrada")
    }

    return nil
}