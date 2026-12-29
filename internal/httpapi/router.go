package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Provider struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	Status  string `json:"status"`
}

func NewRouter() *gin.Engine {
	return NewRouterWithDB(nil, nil)
}

func NewRouterWithDB(db *pgxpool.Pool, jwtSecret []byte) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), accessLogWebhook())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "felino-auth",
			"time": time.Now().UTC(),
		})
	})

	v1 := r.Group("/api/v1")
	v1.GET("/auth/providers", func(c *gin.Context) {
		emailReady := db != nil && len(jwtSecret) >= 32
		status := "requires_database_and_jwt_secret"
		if emailReady {
			status = "available"
		}
		c.JSON(http.StatusOK, gin.H{
			"providers": []Provider{
				{Name: "google", Enabled: false, Status: "not_configured"},
				{Name: "email", Enabled: emailReady, Status: status},
				{Name: "qr", Enabled: false, Status: "not_implemented"},
				{Name: "demo", Enabled: true, Status: "development_only"},
			},
		})
	})
	v1.POST("/auth/demo", createDemoSession)

	if db != nil && len(jwtSecret) >= 32 {
		emailAuth, _ := newEmailAuthHandler(db, jwtSecret)
		v1.POST("/auth/email/register", emailAuth.register)
		v1.POST("/auth/email/login", emailAuth.login)
	} else {
		unavailable := func(c *gin.Context) {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "email authentication requires DATABASE_URL and JWT_SECRET (at least 32 bytes)",
			})
		}
		v1.POST("/auth/email/register", unavailable)
		v1.POST("/auth/email/login", unavailable)
	}

	return r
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
