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
	meteoBaseURL   = "https://api.open-meteo.com/v1/forecast?latitude=52.52&longitude=13.41&hourly=temperature_2m"
	meteoUserAgent = "meteo"
)


var meteoClient = &http.Client{
	Timeout: 5 * time.Second,
}


func GetMeteo(id int) (models.Meteo, error) {
	var meteo models.Meteo
	if err := getMeteo("", &meteo); err != nil {
		return models.Meteo{}, err
	}
	return meteo, nil
}


func getMeteo(endpoint string, dest any) error {
	
	request, err := http.NewRequest(http.MethodGet, meteoBaseURL+endpoint, nil)
	if err != nil {
		return fmt.Errorf("création de la requête : %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", meteoUserAgent)

	
	response, err := meteoClient.Do(request)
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