package controllers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"Proyecto_JOBSY_1.1/config"
	"Proyecto_JOBSY_1.1/models"

	"github.com/gorilla/mux" // Libreria para crear rutas y manejar solicitudes HTTP
)

//Helper respuesta JSON

func responseJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// get all

func GetAllConfiguracion(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query("SELECT id_configuracion, id_usuario, perfil_publico, mostrar_correo, mostrar_telefono, hv_visible, aparecer_busquedas, mostrar_ubicacion, doble_factor, notif_correo, notif_plataforma, notif_nuevas_ofertas, notif_actualizaciones, notif_mensajes, notif_postulaciones, activo, creado_en, actualizado_en FROM configuraciones")
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	var list []models.Configuracion

	for rows.Next() {
		var c models.Configuracion
		rows.Scan(&c.IDConfiguracion, &c.IDUsuario , &c.PerfilPublico , &c.MostrarCorreo , &c.MostrarTelefono, &c.HVVisible, &c.AparecerBusquedas, &c.MostrarUbicacion, &c.DobleFactor, &c.NotifCorreo, &c.NotifPlataforma, &c.NotifNuevasOfertas, &c.NotifActualizaciones, &c.NotifMensajes, &c.NotifPostulaciones, &c.Activo, &c.CreadoEn, &c.ActualizadoEn )
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

//get by id

func GetConfiguracionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.Configuracion
	err := config.DB.QueryRow("SELECT IDUsuario, PerfilPublico, MostrarCorreo, MostrarTelefono, HVVisible, AparecerBusquedas, MostrarUbicacion, DobleFactor, NotifCorreo, NotifPlataforma, NotifNuevasOfertas, NotifActualizaciones, NotifMensajes, NotifPostulaciones, Activo, CreadoEn, ActualizadoEn WHERE configuracion = $1", id).Scan(&c.IDUsuario, &c.PerfilPublico, &c.MostrarCorreo, &c.MostrarTelefono, &c.HVVisible, &c.AparecerBusquedas, &c.MostrarUbicacion, &c.DobleFactor, &c.NotifCorreo, &c.NotifPlataforma, &c.NotifNuevasOfertas, &c.NotifActualizaciones, &c.NotifMensajes, &c.NotifPostulaciones, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
	if err != nil {
		responseJSON(w, 404, map[string]string{"error": "ReporteMensaje not found"})
		return
	}
	responseJSON(w, 200, c)
}

//create

func CreateConfiguracion(w http.ResponseWriter, r *http.Request) {
	var c models.Configuracion
	json.NewDecoder(r.Body).Decode(&c)

	err := config.DB.QueryRow("INSERT INTO Configuraciones (id_usuario, perfil_publico, mostrar_correo, mostrar_telefono, hv_visible, aparecer_busquedas, mostrar_ubicacion, doble_factor, notif_correo, notif_plataforma, notif_nuevas_ofertas, notif_actualizaciones, notif_mensajes, notif_postulaciones, activo, creado_en, actualizado_en) VALUES ($1, $2) RETURNING IDConfiguracion", &c.IDUsuario , &c.PerfilPublico, &c.MostrarCorreo, &c.MostrarTelefono, &c.HVVisible, &c.AparecerBusquedas, &c.MostrarUbicacion, &c.DobleFactor, &c.NotifCorreo, &c.NotifPlataforma, &c.NotifNuevasOfertas, &c.NotifActualizaciones, &c.NotifMensajes, &c.NotifPostulaciones, &c.Activo, &c.CreadoEn, &c.ActualizadoEn).Scan(&c.IDConfiguracion)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

//update

func UpdateConfiguracion(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var c models.Configuracion
	err = json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	err = config.DB.QueryRow("UPDATE Configuracion SET id_usuario = $1, perfil_publico = $2, mostrar_correo = $3, mostrar_telefono =$4, hv_visible =$5, aparecer_busquedas =$6, mostrar_ubicacion =$7, doble_factor =$8, notif_correo =$9, notif_plataforma =$10, notif_nuevas_ofertas =$11, notif_actualizaciones =$12, notif_mensajes =$13, notif_postulaciones =$14, activo =$15, creado_en =$16, actualizado_en =$17 WHERE id_configuracion = $18 RETURNING id ", &c.IDUsuario , &c.PerfilPublico, &c.MostrarCorreo, &c.MostrarTelefono, &c.HVVisible, &c.AparecerBusquedas, &c.MostrarUbicacion, &c.DobleFactor, &c.NotifCorreo , &c.NotifPlataforma, &c.NotifNuevasOfertas, &c.NotifActualizaciones, &c.NotifMensajes, &c.NotifPostulaciones, &c.Activo, &c.CreadoEn, &c. ActualizadoEn).Scan(&c.IDConfiguracion)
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

//delete

func DeleteConfiguracion(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	err = config.DB.QueryRow("DELETE FROM IDConfiguracion WHERE IDConfiguracion = $1 RETURNING id_configuracion", id).Scan(&id)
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
