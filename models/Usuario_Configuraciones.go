package usuario

import (
	"time"
)

type Configuracion struct {
	IDConfiguracion      int       `db:"id_configuraciones"    json:"id_configuracion"`
	IDUsuario            int       `db:"id_usuarios"           json:"id_usuario"`
	PerfilPublico        bool      `db:"perfil_publico"        json:"perfil_publico"`
	MostrarCorreo        bool      `db:"mostrar_correo"        json:"mostrar_correo"`
	MostrarTelefono      bool      `db:"mostrar_telefono"      json:"mostrar_telefono"`
	HVVisible            bool      `db:"hv_visible"            json:"hv_visible"`
	AparecerBusquedas    bool      `db:"aparecer_busquedas"    json:"aparecer_busquedas"`
	MostrarUbicacion     bool      `db:"mostrar_ubicacion"     json:"mostrar_ubicacion"`
	DobleFactor          bool      `db:"doble_factor"          json:"doble_factor"`
	NotifCorreo          bool      `db:"notif_correo"          json:"notif_correo"`
	NotifPlataforma      bool      `db:"notif_plataforma"      json:"notif_plataforma"`
	NotifNuevasOfertas   bool      `db:"notif_nuevas_ofertas"  json:"notif_nuevas_ofertas"`
	NotifActualizaciones bool      `db:"notif_actualizaciones" json:"notif_actualizaciones"`
	NotifMensajes        bool      `db:"notif_mensajes"        json:"notif_mensajes"`
	NotifPostulaciones   bool      `db:"notif_postulaciones"   json:"notif_postulaciones"`
	Activo               bool      `db:"activo"                json:"activo"`
	CreadoEn             time.Time `db:"creado_en"             json:"creado_en"`
	ActualizadoEn        time.Time `db:"actualizado_en"        json:"actualizado_en"`
}

