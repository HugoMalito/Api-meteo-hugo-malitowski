package controllers

import (
	"errors"
	"log"
	"meteo/models"
	"meteo/services"
	"meteo/templates"
	"net/http"
)

func ListMeteo(w http.ResponseWriter, r *http.Request) {
	meteo, err := services.GetMeteo()
	if err != nil {
		renderErrorSevice(w, err)
		return
	}
	templates.Render(w, http.StatusOK, "list", meteo)
}

func ShowMeteo(w http.ResponseWriter, r *http.Request) {
	meteo, err := services.GetMeteo(r.PathValue("id"))
	if err != nil {
		renderErrorSevice(w, err)
		return
	}
	templates.Render(w, http.StatusOK, "meteo", meteo)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	templates.RenderError(w, http.StatusNotFound, "Cette page n'existe pas.")
}

func renderErrorSevice(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		templates.RenderError(w, http.StatusNotFound, "Ce Pokémon n'existe pas.")
	case errors.Is(err, models.ErrBadRequest):
		templates.RenderError(w, http.StatusBadRequest, "Numéro de Pokémon invalide.")
	case errors.Is(err, models.ErrTimeout), errors.Is(err, models.ErrUnavailable):
		log.Println("API Tyradex :", err)
		templates.RenderError(w, http.StatusServiceUnavailable, "Service momentanément indisponible.")
	default:
		log.Println("Erreur inattendue :", err)
		templates.RenderError(w, http.StatusInternalServerError, "Une erreur est survenue.")
	}
}
