package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"meteo/models"
	"net"
	"net/http"
	"time"
)


const (
	communeBaseURL   = "https://geo.api.gouv.fr/communes?&fields=code,nom,centre"
	communeUserAgent = "Commune"
)


var communeClient = &http.Client{
	Timeout: 5 * time.Second,
}


func GetCommunes() ([]models.Localisation, error) {
	var communes []models.Localisation
	if err := getCommune("", &communes); err != nil {
		return nil, err
	}
	return communes, nil
}


func GetCommune(id int) (models.Localisation, error) {
	var communes []models.Localisation
	if err := getCommune(fmt.Sprintf("&code=%05d", id), &communes); err != nil {
		return models.Localisation{}, err
	}
	if len(communes) == 0 {
		return models.Localisation{}, models.ErrNotFound
	}
	return communes[0], nil
}


func getCommune(endpoint string, dest any) error {
	
	request, err := http.NewRequest(http.MethodGet, communeBaseURL+endpoint, nil)
	if err != nil {
		return fmt.Errorf("création de la requête : %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", communeUserAgent)

	
	response, err := communeClient.Do(request)
	if err != nil {
		
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return models.ErrTimeout
		}
		return fmt.Errorf("%w : %v", models.ErrUnavailable, err)
	}
	defer response.Body.Close()

	
	switch {
	case response.StatusCode == http.StatusOK:
		
	case response.StatusCode == http.StatusNotFound:
		return models.ErrNotFound
	case response.StatusCode == http.StatusBadRequest:
		return models.ErrBadRequest
	case response.StatusCode >= 500:
		return fmt.Errorf("%w : %s", models.ErrUnavailable, response.Status)
	default:
		return fmt.Errorf("réponse inattendue : %s", response.Status)
	}

	
	if err := json.NewDecoder(response.Body).Decode(dest); err != nil {
		return fmt.Errorf("décodage de la réponse : %w", err)
	}
	return nil
}