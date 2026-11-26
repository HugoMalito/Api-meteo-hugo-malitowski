package models

type Meteo struct {
	Latitude  float32 `json:"latitude"`
	Longitude float32 `json:"longitude"`
	Daily     Day     `json:"daily"`
	Unités    Unités  `json:"daily_units"`
}

type Day struct {
	Date []string  `json:"time"`
	Tmax []float32 `json:"temperature_2m_max"`
	Tmin []float32 `json:"temperature_2m_min"`
}

type Unités struct {
	Tmax string `json:"temperature_2m_max"`
	Tmin string `json:"temperature_2m_min"`
}