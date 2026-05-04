package routes

import (
	"Proyecto_JOBSY_1.1/controllers"

	"github.com/gorilla/mux"
)

func RegisterConfiguracion(r *mux.Router) {
	r.HandleFunc("/Configuracion", controllers.GetAllConfiguracion).Methods("GET")
	r.HandleFunc("/Configuracion/{id}", controllers.GetConfiguracionByID).Methods("GET")
	r.HandleFunc("/Configuracion", controllers.CreateConfiguracion).Methods("POST")
	r.HandleFunc("/Configuracion/{id}", controllers.UpdateConfiguracion).Methods("PUT")
	r.HandleFunc("/Configuracion/{id}", controllers.DeleteConfiguracion).Methods("DELETE")
}
