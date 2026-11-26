package models

type Localisation struct {
	Nom    string `json:"nom"`
	Code   string `json:"code"`
	Centre Centre `json:"centre"`
}

type Centre struct {
	Coordonnées []float32 `json:"coordinates"`
}