package routes

import (
	"meteo/controllers"
	"net/http"
)


func MeteoRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /meteo", controllers.ListMeteo)
	mux.HandleFunc("GET /meteo/{id}", controllers.ShowMeteo)
}