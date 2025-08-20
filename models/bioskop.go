package models

import "time"

type Bioskop struct {
	ID        int       `json:"id"`
	Nama      string    `json:"nama"`
	Lokasi    string    `json:"lokasi"`
	Rating    float64   `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
