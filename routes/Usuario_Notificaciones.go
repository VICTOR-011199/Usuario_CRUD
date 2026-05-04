package routes

import (
	"Proyecto_JOBSY_1.1/controllers"

	"github.com/gorilla/mux"
)

//Registro de rutas para la tabla usuario

func RegisterNotificacion(r *mux.Router) {
	r.HandleFunc("Notificacion", controllers.GetNotificacion).Methods("GET")
	r.HandleFunc("/Notificacion/{id}", controllers.GetNotificacionByID).Methods("GET")
	r.HandleFunc("/Notificacion", controllers.CreateNotificacion).Methods("POST")
	r.HandleFunc("/Notificacion/{id}", controllers.UpdateNotificacion).Methods("PUT")
	r.HandleFunc("/Notificacion/{id}", controllers.DeleteNotificacion).Methods("DELETE")
}
