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

// GetNotificacion obtiene todas las notificaciones
func GetNotificacion(w http.ResponseWriter, r *http.Request) {
	// FIX: tabla correcta "notificaciones", columnas correctas de la DB
	query := `SELECT id_notificaciones, id_usuarios, id_tipo, titulo, cuerpo, leida, url_destino, activo, creado_en, actualizado_en
	          FROM notificaciones WHERE 1=1`

	// Filtros opcionales útiles para notificaciones
	idUsuario := r.URL.Query().Get("id_usuario")
	leida := r.URL.Query().Get("leida")

	if idUsuario != "" {
		query += " AND id_usuarios = " + idUsuario
	}
	if leida != "" {
		query += " AND leida = " + leida
	}

	rows, err := config.DB.Query(query)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var list []models.Notificacion
	for rows.Next() {
		var c models.Notificacion
		rows.Scan(
			&c.IDNotificacion, &c.IDUsuario, &c.IDTipo,
			&c.Titulo, &c.Cuerpo, &c.Leida, &c.URLDestino,
			&c.Activo, &c.CreadoEn, &c.ActualizadoEn,
		)
		list = append(list, c)
	}
	responseJSON(w, 200, list)
}

// GetNotificacionByID obtiene una notificación por su ID
func GetNotificacionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var c models.Notificacion
	// FIX: SELECT con columnas correctas, FROM notificaciones, WHERE correcto
	err := config.DB.QueryRow(
		`SELECT id_notificaciones, id_usuarios, id_tipo, titulo, cuerpo, leida, url_destino, activo, creado_en, actualizado_en
		 FROM notificaciones WHERE id_notificaciones = $1`, id,
	).Scan(
		&c.IDNotificacion, &c.IDUsuario, &c.IDTipo,
		&c.Titulo, &c.Cuerpo, &c.Leida, &c.URLDestino,
		&c.Activo, &c.CreadoEn, &c.ActualizadoEn,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Notificacion not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 200, c)
}

// CreateNotificacion crea una nueva notificación
func CreateNotificacion(w http.ResponseWriter, r *http.Request) {
	var c models.Notificacion
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "notificaciones", columnas y placeholders correctos,
	//      sin & en parámetros, RETURNING id_notificaciones
	err := config.DB.QueryRow(
		`INSERT INTO notificaciones (id_usuarios, id_tipo, titulo, cuerpo, leida, url_destino, activo)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id_notificaciones`,
		c.IDUsuario, c.IDTipo, c.Titulo, c.Cuerpo, c.Leida, c.URLDestino, c.Activo,
	).Scan(&c.IDNotificacion)
	if err != nil {
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, 201, c)
}

// UpdateNotificacion actualiza una notificación existente
func UpdateNotificacion(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	var c models.Notificacion
	if err = json.NewDecoder(r.Body).Decode(&c); err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "notificaciones", columnas correctas, RETURNING id_notificaciones,
	//      sin & en parámetros, id de URL en $8
	err = config.DB.QueryRow(
		`UPDATE notificaciones
		 SET id_usuarios=$1, id_tipo=$2, titulo=$3, cuerpo=$4, leida=$5, url_destino=$6, activo=$7, actualizado_en=NOW()
		 WHERE id_notificaciones=$8 RETURNING id_notificaciones`,
		c.IDUsuario, c.IDTipo, c.Titulo, c.Cuerpo, c.Leida, c.URLDestino, c.Activo, id,
	).Scan(&c.IDNotificacion)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Notificacion not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, c)
}

// DeleteNotificacion elimina una notificación
func DeleteNotificacion(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		responseJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}

	// FIX: tabla "notificaciones", columna correcta id_notificaciones
	err = config.DB.QueryRow(
		"DELETE FROM notificaciones WHERE id_notificaciones = $1 RETURNING id_notificaciones", id,
	).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			responseJSON(w, 404, map[string]string{"error": "Notificacion not found"})
			return
		}
		responseJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	responseJSON(w, http.StatusOK, map[string]string{"message": "Notificacion deleted successfully"})
}
