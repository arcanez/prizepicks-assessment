package api

import "github.com/arcanez/prizepicks-assessment/internal/models"

type DinosaurResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Species        string `json:"species"`
	FoodPreference string `json:"food_preference"`
	CageID         *int   `json:"cage_id,omitempty"`
}

type CageResponse struct {
	ID              int                `json:"id"`
	PowerStatus     string             `json:"power_status"`
	MaximumCapacity int                `json:"maximum_capacity"`
	CurrentCount    int                `json:"current_count"`
	Dinosaurs       []DinosaurResponse `json:"dinosaurs"`
}

type DinosaurCageResponse struct {
	CageID     int `json:"cage_id"`
	DinosaurID int `json:"dinosaur_id"`
}

type DataResponse[T any] struct {
	Data T `json:"data"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type MessageResponse struct {
	Data string `json:"data"`
}

func NewDinosaurResponse(d models.Dinosaur) DinosaurResponse {
	return DinosaurResponse{
		ID:             d.ID,
		Name:           d.Name,
		Species:        d.Species,
		FoodPreference: d.FoodPreference,
		CageID:         d.CageID,
	}
}

func NewCageResponse(c models.Cage) CageResponse {
	dinosaurs := make([]DinosaurResponse, 0, len(c.Dinosaurs))
	for _, d := range c.Dinosaurs {
		dinosaurs = append(dinosaurs, NewDinosaurResponse(d))
	}

	return CageResponse{
		ID:              c.ID,
		PowerStatus:     c.PowerStatus,
		MaximumCapacity: c.MaximumCapacity,
		CurrentCount:    len(c.Dinosaurs),
		Dinosaurs:       dinosaurs,
	}
}
