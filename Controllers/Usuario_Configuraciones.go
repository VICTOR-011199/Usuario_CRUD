package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"Proyecto_JOBSY_1.1/config"
	"Proyecto_JOBSY_1.1/models"

	"github.com/gorilla/mux"
)

// Helper respuesta JSON
func responseJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// GetAllConfiguracion obtiene todas las configuraciones
func GetAllConfiguracion(w http.ResponseWriter, r *http.Request) {
	// FIX: tabla correcta "configuraciones", columnas en snake_case de la DB
	rows, err := config.DB.Query(
		`SELECT id_configuraciones, id_usuarios, perfil_publico, mostrar_correo, mostrar_telefono,
		        hv_visible, aparecer_busquedas, mostrar_ubicacion, doble_factor,
		        notif_correo, notif_plataforma, notif_nuevas_ofertas, notif_actualizaciones,
		        notif_mensajes, notif_postulaciones, activo, creado_en, actualizado_en
		 FROM configuraciones`,
	)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Configuracion
	for rows.Next() {
		var c models.Configuracion
		rows.Scan(
			&c.IDConfiguracion, &c.IDUsuario, &c.PerfilPublico, &c.MostrarCorreo,
			&c.MostrarTelefono, &c.HVVisible, &c.AparecerBusquedas, &c.MostrarUbicacion,
			&c.DobleFactor, &c.NotifCorreo, &c.NotifPlataforma, &c.NotifNuevasOfertas,
			&c.NotifActualizaciones, &c.NotifMensajes, &c.NotifPostulaciones,
			&c.Activo, &c.CreadoEn, &c.ActualizadoEn,
		)
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

// GetConfiguracionByID obtiene una configuración por su ID
func GetConfiguracionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.Configuracion
	// FIX: columnas en snake_case, FROM configuraciones, WHERE con columna correcta
	err := config.DB.QueryRow(
		`SELECT id_configuraciones, id_usuarios, perfil_publico, mostrar_correo, mostrar_telefono,
		        hv_visible, aparecer_busquedas, mostrar_ubicacion, doble_factor,
		        notif_correo, notif_plataforma, notif_nuevas_ofertas, notif_actualizaciones,
		        notif_mensajes, notif_postulaciones, activo, creado_en, actualizado_en
		 FROM configuraciones WHERE id_configuraciones = $1`, id,
	).Scan(
		&c.IDConfiguracion, &c.IDUsuario, &c.PerfilPublico, &c.MostrarCorreo,
		&c.MostrarTelefono, &c.HVVisible, &c.AparecerBusquedas, &c.MostrarUbicacion,
		&c.DobleFactor, &c.NotifCorreo, &c.NotifPlataforma, &c.NotifNuevasOfertas,
		&c.NotifActualizaciones, &c.NotifMensajes, &c.NotifPostulaciones,
		&c.Activo, &c.CreadoEn, &c.ActualizadoEn,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Configuracion not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 200, c)
}

// CreateConfiguracion crea una nueva configuración
func CreateConfiguracion(w http.ResponseWriter, r *http.Request) {
	var c models.Configuracion
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "configuraciones", 16 placeholders correctos ($1..$16),
	//      sin & en parámetros, RETURNING id_configuraciones
	err := config.DB.QueryRow(
		`INSERT INTO configuraciones
		 (id_usuarios, perfil_publico, mostrar_correo, mostrar_telefono, hv_visible,
		  aparecer_busquedas, mostrar_ubicacion, doble_factor, notif_correo, notif_plataforma,
		  notif_nuevas_ofertas, notif_actualizaciones, notif_mensajes, notif_postulaciones, activo)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		 RETURNING id_configuraciones`,
		c.IDUsuario, c.PerfilPublico, c.MostrarCorreo, c.MostrarTelefono, c.HVVisible,
		c.AparecerBusquedas, c.MostrarUbicacion, c.DobleFactor, c.NotifCorreo, c.NotifPlataforma,
		c.NotifNuevasOfertas, c.NotifActualizaciones, c.NotifMensajes, c.NotifPostulaciones, c.Activo,
	).Scan(&c.IDConfiguracion)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

// UpdateConfiguracion actualiza una configuración existente
func UpdateConfiguracion(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	var c models.Configuracion
	if err = json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "configuraciones", RETURNING id_configuraciones, sin & en parámetros
	err = config.DB.QueryRow(
		`UPDATE configuraciones
		 SET id_usuarios=$1, perfil_publico=$2, mostrar_correo=$3, mostrar_telefono=$4,
		     hv_visible=$5, aparecer_busquedas=$6, mostrar_ubicacion=$7, doble_factor=$8,
		     notif_correo=$9, notif_plataforma=$10, notif_nuevas_ofertas=$11,
		     notif_actualizaciones=$12, notif_mensajes=$13, notif_postulaciones=$14,
		     activo=$15, actualizado_en=NOW()
		 WHERE id_configuraciones=$16 RETURNING id_configuraciones`,
		c.IDUsuario, c.PerfilPublico, c.MostrarCorreo, c.MostrarTelefono, c.HVVisible,
		c.AparecerBusquedas, c.MostrarUbicacion, c.DobleFactor, c.NotifCorreo, c.NotifPlataforma,
		c.NotifNuevasOfertas, c.NotifActualizaciones, c.NotifMensajes, c.NotifPostulaciones,
		c.Activo, id,
	).Scan(&c.IDConfiguracion)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Configuracion not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, c)
}

// DeleteConfiguracion elimina una configuración
func DeleteConfiguracion(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: DELETE FROM tabla correcta, columna correcta
	err = config.DB.QueryRow(
		"DELETE FROM configuraciones WHERE id_configuraciones = $1 RETURNING id_configuraciones", id,
	).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Configuracion not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, map[string]string{"message": "Configuracion deleted successfully"})
}
