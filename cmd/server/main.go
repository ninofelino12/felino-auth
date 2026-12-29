package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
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

	var db *pgxpool.Pool
	if dsn := strings.TrimSpace(os.Getenv("DATABASE_URL")); dsn != "" {
		pool, err := pgxpool.New(context.Background(), dsn)
		if err != nil {
			log.Fatalf("database configuration failed: %v", err)
		}
		if err := pool.Ping(context.Background()); err != nil {
			log.Fatalf("database connection failed: %v", err)
		}
		db = pool
		defer db.Close()
	}

	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) > 0 && len(secret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}

	router := httpapi.NewRouterWithDB(db, secret)
	log.Printf("felino-auth listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
