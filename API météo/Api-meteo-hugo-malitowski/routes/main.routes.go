package routes

import (
	"net/http"

	"meteo/controllers"
)

func MainRouter() *http.ServeMux {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("assets"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	MeteoRoutes(mux)
	CommunesRoutes(mux)

	
	mux.HandleFunc("/", controllers.NotFound)
	return mux
}
