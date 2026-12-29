package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/ninofelino12/felino-auth/internal/httpapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := httpapi.NewRouter()
	log.Printf("felino-auth listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
