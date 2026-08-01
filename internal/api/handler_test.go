package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/arcanez/prizepicks-assessment/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/kinbiko/jsonassert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func newRouter(t *testing.T) *gin.Engine {
	t.Helper()

	store, err := models.OpenTest()
	require.NoError(t, err)

	h := NewHandler(store)

	return SetupRouter(h)
}

func TestDinosaurRoutes(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		url          string
		body         string
		expectJSON   string
		expectStatus int
	}{
		{
			name:         "Dinosaur GET",
			method:       http.MethodGet,
			url:          "/dinosaurs/1",
			expectJSON:   `{"data":{"id":1,"name":"Al","species":"Tyrannosaurus","food_preference":"carnivore"}}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Dinosaurs GET",
			method:       http.MethodGet,
			url:          "/dinosaurs",
			expectJSON:   `{"data":["<<UNORDERED>>",{"id":1,"name":"Al","species":"Tyrannosaurus","food_preference":"carnivore"},{"id":2,"name":"Bob","species":"Velociraptor","food_preference":"carnivore"},{"id":3,"name":"Stewart","species":"Spinosaurus","food_preference":"carnivore"},{"id":4,"name":"Ralph","species":"Megalosaurus","food_preference":"carnivore"},{"id":5,"name":"Ernie","species":"Brachiosaurus","food_preference":"herbivore"},{"id":6,"name":"Harvey","species":"Stegosaurus","food_preference":"herbivore"},{"id":7,"name":"Mike","species":"Ankylosaurus","food_preference":"herbivore"},{"id":8,"name":"Harold","species":"Triceratops","food_preference":"herbivore"}]}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Dinosaurs GET filters by species",
			method:       http.MethodGet,
			url:          "/dinosaurs?species=Tyrannosaurus",
			expectJSON:   `{"data":[{"id":1,"name":"Al","species":"Tyrannosaurus","food_preference":"carnivore"}]}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Dinosaur POST",
			method:       http.MethodPost,
			url:          "/dinosaurs",
			body:         `{"name": "Willie", "species": "Tyrannosaurus"}`,
			expectJSON:   `{"data":{"id":9,"name":"Willie","species":"Tyrannosaurus","food_preference":"carnivore"}}`,
			expectStatus: http.StatusCreated,
		},
		{
			name:         "Dinosaur PUT",
			method:       http.MethodPut,
			url:          "/dinosaurs/2",
			body:         `{"name": "Willy", "species": "Tyrannosaurus"}`,
			expectJSON:   `{"data":{"id":2,"name":"Willy","species":"Tyrannosaurus","food_preference":"carnivore"}}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Dinosaur DELETE",
			method:       http.MethodDelete,
			url:          "/dinosaurs/1",
			expectJSON:   `{"data":"dinosaur id 1 successfully removed."}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Dinosaur To Cage",
			method:       http.MethodPost,
			url:          "/cages/1/dinosaurs/2",
			expectJSON:   `{"cage_id":1,"dinosaur_id":2}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Dinosaur POST rejects blank name",
			method:       http.MethodPost,
			url:          "/dinosaurs",
			body:         `{"name": "   ", "species": "Tyrannosaurus"}`,
			expectJSON:   `{"error":"invalid input: dinosaur name is required"}`,
			expectStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			router := newRouter(t)

			w := httptest.NewRecorder()
			var body io.Reader
			if tt.body != "" {
				body = strings.NewReader(tt.body)
			}
			req, _ := http.NewRequestWithContext(t.Context(), tt.method, tt.url, body)
			router.ServeHTTP(w, req)

			require.Equal(t, tt.expectStatus, w.Code)
			jsonassert.New(t).Assertf(w.Body.String(), "%s", tt.expectJSON)
		})
	}
}

func TestCageRoutes(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		url          string
		body         string
		expectJSON   string
		expectStatus int
	}{
		{
			name:         "Cages GET filters by power status",
			method:       http.MethodGet,
			url:          "/cages?power_status=DOWN",
			expectJSON:   `{"data":[{"id":3,"power_status":"DOWN","maximum_capacity":5,"current_count":0,"dinosaurs":[]}]}`,
			expectStatus: http.StatusOK,
		},
		{
			name:         "Cages GET rejects invalid power status",
			method:       http.MethodGet,
			url:          "/cages?power_status=OFF",
			expectJSON:   `{"error":"power_status must be ACTIVE or DOWN"}`,
			expectStatus: http.StatusBadRequest,
		},
		{
			name:         "Cage dinosaurs GET",
			method:       http.MethodGet,
			url:          "/cages/1/dinosaurs",
			expectJSON:   `{"data":[]}`,
			expectStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()
			router := newRouter(t)

			w := httptest.NewRecorder()
			var body io.Reader
			if tt.body != "" {
				body = strings.NewReader(tt.body)
			}
			req, _ := http.NewRequestWithContext(t.Context(), tt.method, tt.url, body)
			router.ServeHTTP(w, req)

			require.Equal(t, tt.expectStatus, w.Code)
			jsonassert.New(t).Assertf(w.Body.String(), "%s", tt.expectJSON)
		})
	}
}
