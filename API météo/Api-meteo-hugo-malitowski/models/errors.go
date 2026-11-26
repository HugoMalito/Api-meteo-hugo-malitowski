package models

import "errors"

var (
	ErrTimeout     = errors.New("délai dépassé")
	ErrUnavailable = errors.New("service indisponible")
	ErrNotFound    = errors.New("introuvable")
	ErrBadRequest  = errors.New("requête invalide")
)