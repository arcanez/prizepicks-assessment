package api

import "github.com/arcanez/prizepicks-assessment/internal/models"

type DinosaurCreateRequest struct {
	Name    string `binding:"required" json:"name"`
	Species string `binding:"required" json:"species"`
}

type DinosaurUpdateRequest struct {
	Name    string `binding:"required" json:"name"`
	Species string `binding:"required" json:"species"`
}

type CageCreateRequest struct {
	PowerStatus     string `binding:"required,oneof=ACTIVE DOWN" json:"power_status"`
	MaximumCapacity int    `binding:"required,min=1"             json:"maximum_capacity"`
}

type CageUpdateRequest struct {
	PowerStatus     string `binding:"required,oneof=ACTIVE DOWN" json:"power_status"`
	MaximumCapacity int    `binding:"required,min=1"             json:"maximum_capacity"`
}

func (r DinosaurCreateRequest) ToModel() models.Dinosaur {
	return models.Dinosaur{
		Name:    r.Name,
		Species: r.Species,
	}
}

func (r DinosaurUpdateRequest) ApplyToModel(dinosaur models.Dinosaur) models.Dinosaur {
	dinosaur.Name = r.Name
	dinosaur.Species = r.Species

	return dinosaur
}

func (r CageCreateRequest) ToModel() models.Cage {
	return models.Cage{
		PowerStatus:     r.PowerStatus,
		MaximumCapacity: r.MaximumCapacity,
	}
}

func (r CageUpdateRequest) ApplyToModel(cage models.Cage) models.Cage {
	cage.PowerStatus = r.PowerStatus
	cage.MaximumCapacity = r.MaximumCapacity

	return cage
}
