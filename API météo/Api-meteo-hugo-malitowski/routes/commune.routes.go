package routes

import (
	"meteo/controllers"
	"net/http"
)

func CommunesRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /communes", controllers.ListCommunes)
	mux.HandleFunc("GET /communes/{id}", controllers.ShowCommune)
}
