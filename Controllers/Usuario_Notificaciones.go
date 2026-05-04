package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"Proyecto_JOBSY_1.1/config"
	"Proyecto_JOBSY_1.1/models"

	"github.com/gorilla/mux" // Libreria para crear rutas y manejar solicitudes HTTP
)

// Get obtiene todos los usuarios de la base de datos
func GetNotificacion(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id_notificacion, id_usuario, id_tipo_notificacion, titulo, cuerpo, leida, url_destino, activo, creado_en, actualizado_en  FROM Notificacion WHERE 1=1"

	// Aquery params dinamicos
	name := r.URL.Query().Get("name")
	email := r.URL.Query().Get("email")

	if name != "" {
		query += " AND name ILIKE '%" + name + "%'"
	}

	if email != "" {
		query += " AND email ILIKE '%" + email + "%'"
	}

	rows, err := config.DB.Query(query)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var users []models.Notificacion

	for rows.Next() {
		var c models.Notificacion

		rows.Scan(&c.IDNotificacion, &c.IDUsuario, &c.IDTipoNotificacion, &c.Titulo, &c.Cuerpo, &c.Leida , &c.URLDestino, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
		users = append(users, c)
	}
	json.NewEncoder(w).Encode(users)
}

// GetNotificacion obtiene un usuario por su ID
func GetNotificacionByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	fmt.Println("Este es el id", id)

	var c models.Notificacion

	err := config.DB.QueryRow(
		"SELECT id, name, email, active FROM Notificacion WHERE id = $1", id).Scan(&c.IDNotificacion, &c.IDUsuario, &c.IDTipoNotificacion, &c.Titulo, &c.Cuerpo, &c.Leida, &c.URLDestino, &c.Activo, &c.CreadoEn, &c.ActualizadoEn)
	fmt.Println("variable c", c)
	if err == sql.ErrNoRows {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(c)
}

// CreateNotificacion crea un nuevo usuario en la base de datos
func CreateNotificacion(w http.ResponseWriter, r *http.Request) {
	var c models.Notificacion
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	err = config.DB.QueryRow(
		"INSERT INTO Reporte (id_reportes, id_remitente, mensaje, archivo_url, activo, creado_en, actualizado_en) VALUES ($1, $2) RETURNING id_reportes",
		c.IDNotificacion, &c.IDUsuario, &c.IDTipoNotificacion, &c.Titulo, &c.Cuerpo, &c.Leida, &c.URLDestino, &c.Activo, &c.CreadoEn, &c.ActualizadoEn,).Scan(&c.IDNotificacion)
	if err != nil {
		http.Error(w, "Error al crear usuario: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

// updateNotificacion actualiza un usuario existente en la base de datos

func UpdateNotificacion(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	var c models.Notificacion

	json.NewDecoder(r.Body).Decode(&c)

	_, err := config.DB.Exec("UPDATE Notificacion SET id_usuario = $1, id_tipo_notificacion = $2, titulo = $3, cuerpo =$4, leida =$5, url_destino =$6, activo creado_en =$7, actualizado_en =$8 WHERE id_reporte = $9",
		c.IDNotificacion, &c.IDUsuario, &c.IDTipoNotificacion, &c.Titulo, &c.Cuerpo, &c.Leida, &c.URLDestino, &c.Activo, &c.CreadoEn, &c.ActualizadoEn, id)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	fmt.Fprintf(w, "Notificacion updated successfully")

}

// DeleteNotificacion elimina un usuario de la base de datos
func DeleteNotificacion(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	_, err := config.DB.Exec("DELETE FROM Notificacion WHERE id = $1", id)

	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	fmt.Fprintf(w, "Notificacion eliminado")
}
