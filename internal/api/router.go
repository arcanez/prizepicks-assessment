package api

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(h *Handler) *gin.Engine {
	r := gin.New()
	r.GET("/cages", h.GetCages)
	r.GET("/cages/:id", h.GetCage)
	r.GET("/cages/:id/dinosaurs", h.GetCageDinosaurs)
	r.GET("/dinosaurs", h.GetDinosaurs)
	r.GET("/dinosaurs/:id", h.GetDinosaur)
	r.POST("/cages", h.AddCage)
	r.POST("/cages/:id/dinosaurs/:dinosaur_id", h.AddDinosaurToCage)
	r.POST("/dinosaurs", h.AddDinosaur)
	r.PUT("/cages/:id", h.UpdateCage)
	r.PUT("/cages/:id/dinosaurs/:dinosaur_id", h.UpdateDinosaurCage)
	r.PUT("/dinosaurs/:id", h.UpdateDinosaur)
	r.DELETE("/cages/:id", h.DeleteCage)
	r.DELETE("/cages/:id/dinosaurs/:dinosaur_id", h.DeleteDinosaurFromCage)
	r.DELETE("/dinosaurs/:id", h.DeleteDinosaur)

	return r
}
