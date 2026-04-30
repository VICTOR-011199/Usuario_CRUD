package models

import (
	"time"
)

type Configuracion struct {
	IDConfiguracion      int       `json:"id_configuracion"`
	IDUsuario            int       `json:"id_usuario"`
	PerfilPublico        bool      `json:"perfil_publico"`
	MostrarCorreo        bool      `json:"mostrar_correo"`
	MostrarTelefono      bool      `json:"mostrar_telefono"`
	HVVisible            bool      `json:"hv_visible"`
	AparecerBusquedas    bool      `json:"aparecer_busquedas"`
	MostrarUbicacion     bool      `json:"mostrar_ubicacion"`
	DobleFactor          bool      `json:"doble_factor"`
	NotifCorreo          bool      `json:"notif_correo"`
	NotifPlataforma      bool      `json:"notif_plataforma"`
	NotifNuevasOfertas   bool      `json:"notif_nuevas_ofertas"`
	NotifActualizaciones bool      `json:"notif_actualizaciones"`
	NotifMensajes        bool      `json:"notif_mensajes"`
	NotifPostulaciones   bool      `json:"notif_postulaciones"`
	Activo               bool      `json:"activo"`
	CreadoEn             time.Time `json:"creado_en"`
	ActualizadoEn        time.Time `json:"actualizado_en"`
}

