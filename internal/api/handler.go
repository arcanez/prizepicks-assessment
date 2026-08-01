package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/arcanez/prizepicks-assessment/internal/models"
	"github.com/gin-gonic/gin"
)

type Store interface {
	GetDinosaur(ctx context.Context, id int) (models.Dinosaur, error)
	GetDinosaurs(ctx context.Context) ([]models.Dinosaur, error)
	GetDinosaursFiltered(ctx context.Context, filter models.DinosaurFilter) ([]models.Dinosaur, error)
	AddDinosaur(ctx context.Context, dinosaur models.Dinosaur) (models.Dinosaur, error)
	UpdateDinosaur(ctx context.Context, dinosaur models.Dinosaur) (models.Dinosaur, error)
	DeleteDinosaur(ctx context.Context, id int) error

	GetCage(ctx context.Context, id int) (models.Cage, error)
	GetCages(ctx context.Context) ([]models.Cage, error)
	GetCagesFiltered(ctx context.Context, filter models.CageFilter) ([]models.Cage, error)
	AddCage(ctx context.Context, cage models.Cage) (models.Cage, error)
	UpdateCage(ctx context.Context, id int, cage models.Cage) (models.Cage, error)
	DeleteCage(ctx context.Context, id int) error

	AddDinosaurToCage(ctx context.Context, cageID, dinosaurID int) error
	UpdateDinosaurCage(ctx context.Context, cageID, dinosaurID int) error
	DeleteDinosaurFromCage(ctx context.Context, cageID, dinosaurID int) error
}

type Handler struct {
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

func (h Handler) GetCages(c *gin.Context) {
	powerStatus := c.Query("power_status")
	if powerStatus != "" && powerStatus != "ACTIVE" && powerStatus != "DOWN" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "power_status must be ACTIVE or DOWN"})

		return
	}

	cages, err := h.store.GetCagesFiltered(c.Request.Context(), models.CageFilter{PowerStatus: powerStatus})
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	resp := make([]CageResponse, 0, len(cages))
	for _, cage := range cages {
		resp = append(resp, NewCageResponse(cage))
	}
	c.JSON(http.StatusOK, DataResponse[[]CageResponse]{Data: resp})
}

func (h Handler) GetCage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	cage, err := h.store.GetCage(ctx, id)
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, DataResponse[CageResponse]{Data: NewCageResponse(cage)})
}

func (h Handler) GetCageDinosaurs(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	cage, err := h.store.GetCage(ctx, id)
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	resp := make([]DinosaurResponse, 0, len(cage.Dinosaurs))
	for _, dinosaur := range cage.Dinosaurs {
		resp = append(resp, NewDinosaurResponse(dinosaur))
	}
	c.JSON(http.StatusOK, DataResponse[[]DinosaurResponse]{Data: resp})
}

func (h Handler) GetDinosaurs(c *gin.Context) {
	dinosaurs, err := h.store.GetDinosaursFiltered(c.Request.Context(), models.DinosaurFilter{Species: c.Query("species")})
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	resp := make([]DinosaurResponse, 0, len(dinosaurs))
	for _, dinosaur := range dinosaurs {
		resp = append(resp, NewDinosaurResponse(dinosaur))
	}
	c.JSON(http.StatusOK, DataResponse[[]DinosaurResponse]{Data: resp})
}

func (h Handler) GetDinosaur(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	dinosaur, err := h.store.GetDinosaur(ctx, id)
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, DataResponse[DinosaurResponse]{Data: NewDinosaurResponse(dinosaur)})
}

func (h Handler) AddCage(c *gin.Context) {
	var req CageCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}

	ctx := c.Request.Context()
	cage, err := h.store.AddCage(ctx, req.ToModel())
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusCreated, DataResponse[CageResponse]{Data: NewCageResponse(cage)})
}

func (h Handler) AddDinosaur(c *gin.Context) {
	var req DinosaurCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	dinosaur, err := h.store.AddDinosaur(ctx, req.ToModel())
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusCreated, DataResponse[DinosaurResponse]{Data: NewDinosaurResponse(dinosaur)})
}

func (h Handler) UpdateCage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	current, err := h.store.GetCage(ctx, id)
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	var req CageUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	cage, err := h.store.UpdateCage(ctx, id, req.ApplyToModel(current))
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, DataResponse[CageResponse]{Data: NewCageResponse(cage)})
}

func (h Handler) UpdateDinosaur(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	current, err := h.store.GetDinosaur(ctx, id)
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}

	var req DinosaurUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}

	dinosaur, err := h.store.UpdateDinosaur(ctx, req.ApplyToModel(current))
	if err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}

	c.JSON(http.StatusOK, DataResponse[DinosaurResponse]{Data: NewDinosaurResponse(dinosaur)})
}

func (h Handler) DeleteCage(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	if err := h.store.DeleteCage(ctx, id); err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, MessageResponse{Data: fmt.Sprintf("cage id %d successfully removed.", id)})
}

func (h Handler) DeleteDinosaur(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	if err := h.store.DeleteDinosaur(ctx, id); err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}

	c.JSON(http.StatusOK, MessageResponse{Data: fmt.Sprintf("dinosaur id %d successfully removed.", id)})
}

func (h Handler) AddDinosaurToCage(c *gin.Context) {
	cageID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	dinosaurID, err := strconv.Atoi(c.Param("dinosaur_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	if err := h.store.AddDinosaurToCage(ctx, cageID, dinosaurID); err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, DinosaurCageResponse{CageID: cageID, DinosaurID: dinosaurID})
}

func (h Handler) UpdateDinosaurCage(c *gin.Context) {
	cageID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	dinosaurID, err := strconv.Atoi(c.Param("dinosaur_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	if err := h.store.UpdateDinosaurCage(ctx, cageID, dinosaurID); err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, DinosaurCageResponse{CageID: cageID, DinosaurID: dinosaurID})
}

func (h Handler) DeleteDinosaurFromCage(c *gin.Context) {
	cageID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	dinosaurID, err := strconv.Atoi(c.Param("dinosaur_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})

		return
	}
	ctx := c.Request.Context()
	if err := h.store.DeleteDinosaurFromCage(ctx, cageID, dinosaurID); err != nil {
		c.JSON(statusForError(err), ErrorResponse{Error: err.Error()})

		return
	}
	c.JSON(http.StatusOK, DinosaurCageResponse{CageID: cageID, DinosaurID: dinosaurID})
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, models.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, models.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, models.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
