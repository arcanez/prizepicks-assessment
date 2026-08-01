package main

import (
	"log"

	"github.com/arcanez/prizepicks-assessment/internal/api"
	"github.com/arcanez/prizepicks-assessment/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	store, err := models.Open("jurassic.db")
	if err != nil {
		log.Fatal(err)
	}

	h := api.NewHandler(store)
	gin.SetMode(gin.ReleaseMode)
	r := api.SetupRouter(h)
	if err := r.Run("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}
}
