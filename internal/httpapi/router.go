package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Provider struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	Status  string `json:"status"`
}

func NewRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "felino-auth",
			"time": time.Now().UTC(),
		})
	})

	v1 := r.Group("/api/v1")
	{
		v1.GET("/auth/providers", listProviders)
		v1.POST("/auth/demo", createDemoSession)
	}

	return r
}

func listProviders(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"providers": []Provider{
			{Name: "google", Enabled: false, Status: "not_configured"},
			{Name: "email", Enabled: true, Status: "scaffold_only"},
			{Name: "qr", Enabled: false, Status: "not_implemented"},
			{Name: "demo", Enabled: true, Status: "development_only"},
		},
	})
}

func createDemoSession(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"mode": "demo",
		"identity": gin.H{
			"id":   "demo-user",
			"name": "Felino Demo",
			"role": "demo_viewer",
		},
		"expires_in_seconds": 1800,
		"warning": "Scaffold response only. No authenticated session or production authorization is created.",
	})
}
