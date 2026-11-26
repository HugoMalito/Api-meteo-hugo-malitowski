package services

import (
	"strconv"

	"meteo/api"
	"meteo/models"
)

func GetCommunes() ([]models.Localisation, error) {
	return api.GetCommunes()
}

func GetCommune(idParam string) (models.Localisation, error) {
	id, err := strconv.Atoi(idParam)
	if err != nil || id < 1 {
		return models.Localisation{}, models.ErrBadRequest
	}
	return api.GetCommune(id)
}
