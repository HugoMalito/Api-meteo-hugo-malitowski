package services

import (
	"strconv"

	"meteo/api"
	"meteo/models"
)


func GetMeteo(idParam string) (models.Meteo, error) {
	id, err := strconv.Atoi(idParam)
	if err != nil || id < 1 {
		return models.Meteo{}, models.ErrBadRequest
	}
	return api.GetMeteo(id)
}
