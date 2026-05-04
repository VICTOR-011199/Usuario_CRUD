package models

import (
	"time"
)


type Notificacion struct {
	IDNotificacion int       `json:"id_notificacion"`
	IDUsuario      int       `json:"id_usuario"`
	IDTipo         int       `json:"id_tipo"`   
	Titulo         string    `json:"titulo"`
	Cuerpo         *string   `json:"cuerpo,omitempty"`
	Leida          bool      `json:"leida"`
	URLDestino     *string   `json:"url_destino,omitempty"`
	Activo         bool      `json:"activo"`
	CreadoEn       time.Time `json:"creado_en"`
	ActualizadoEn  time.Time `json:"actualizado_en"`
}
