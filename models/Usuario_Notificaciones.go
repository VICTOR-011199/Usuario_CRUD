package usuario

import (
	"time"
)

type Notificacion struct {
	IDNotificacion      int       `db:"id_notificaciones"      json:"id_notificacion"`
	IDUsuario           int       `db:"id_usuarios"            json:"id_usuario"`
	IDTipoNotificacion  int       `db:"id_tipo_notificacion"   json:"id_tipo_notificacion"`
	Titulo              string    `db:"titulo"                 json:"titulo"`
	Cuerpo              *string   `db:"cuerpo"                 json:"cuerpo,omitempty"`
	Leida               bool      `db:"leida"                  json:"leida"`
	URLDestino          *string   `db:"url_destino"            json:"url_destino,omitempty"`
	Activo              bool      `db:"activo"                 json:"activo"`
	CreadoEn            time.Time `db:"creado_en"              json:"creado_en"`
	ActualizadoEn       time.Time `db:"actualizado_en"         json:"actualizado_en"`
}