package controllers

import (
	"errors"
	"log"
	"meteo/models"
	"meteo/services"
	"meteo/templates"
	"net/http"
)

func ListCommunes(w http.ResponseWriter, r *http.Request) {
	communes, err := services.GetCommunes()
	if err != nil {
		renderErrorService(w, err)
		return
	}
	templates.Render(w, http.StatusOK, "list", communes)
}

func ShowCommune(w http.ResponseWriter, r *http.Request) {
	commune, err := services.GetCommune(r.PathValue("id"))
	if err != nil {
		renderErrorService(w, err)
		return
	}
	templates.Render(w, http.StatusOK, "commune", commune)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	templates.RenderError(w, http.StatusNotFound, "Cette page n'existe pas.")
}

func renderErrorService(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		templates.RenderError(w, http.StatusNotFound, "Cette commune n'existe pas.")
	case errors.Is(err, models.ErrBadRequest):
		templates.RenderError(w, http.StatusBadRequest, "Numéro de commune invalide.")
	case errors.Is(err, models.ErrTimeout), errors.Is(err, models.ErrUnavailable):
		log.Println("API Tyradex :", err)
		templates.RenderError(w, http.StatusServiceUnavailable, "Service momentanément indisponible.")
	default:
		log.Println("Erreur inattendue :", err)
		templates.RenderError(w, http.StatusInternalServerError, "Une erreur est survenue.")
	}
}
