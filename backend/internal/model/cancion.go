package model

import (
	"encoding/json"
	"errors"
)

// Scan permite que Go lea el JSONB de Postgres y lo convierta en []string
func (a *ArtistasInvitados) Scan(value interface{}) error {
    bytes, ok := value.([]byte)
    if !ok {
        return errors.New("tipo fallido en Scan")
    }

    return json.Unmarshal(bytes, a)
}

// Para que esto funcione, vamos a definir un tipo personalizado
type ArtistasInvitados []string

// Y actualiza tu struct principal para usar ese tipo:
type Cancion struct {
    ID           int               `db:"id" json:"id"`
    Album_ID     int               `db:"album_id" json:"album_id"`
    Titulo       string            `db:"titulo" json:"titulo"`
    Duracion_Seg int               `db:"duracion_segundos" json:"duracion_segundos"`
    Artistas_Inv ArtistasInvitados `db:"artistas_invitados" json:"artistas_invitados"`
}