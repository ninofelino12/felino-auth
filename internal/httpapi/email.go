package httpapi

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type emailAuthHandler struct {
	db     *pgxpool.Pool
	secret []byte
}

type registerRequest struct {
	Email       string `json:"email" binding:"required"`
	Password    string `json:"password" binding:"required"`
	DisplayName string `json:"display_name"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h emailAuthHandler) register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.DisplayName)
	if !emailPattern.MatchString(email) || len(email) > 254 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email address"})
		return
	}
	if utf8.RuneCountInString(req.Password) < 12 || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 12 characters and no more than 72 bytes"})
		return
	}
	if len(name) > 120 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "display_name is too long"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not process registration"})
		return
	}

	tx, err := h.db.Begin(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not start registration"})
		return
	}
	defer tx.Rollback(c.Request.Context())

	var userID string
	err = tx.QueryRow(c.Request.Context(),
		`INSERT INTO users (email, display_name, password_hash)
		 VALUES ($1, $2, $3) RETURNING id::text`, email, name, string(hash),
	).Scan(&userID)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email is already registered or registration is unavailable"})
		return
	}

	_, err = tx.Exec(c.Request.Context(),
		`INSERT INTO identities (user_id, provider, provider_subject)
		 VALUES ($1::uuid, 'email', $2)`, userID, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create email identity"})
		return
	}
	if err = tx.Commit(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not complete registration"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"user": gin.H{"id": userID, "email": email, "display_name": name},
		"message": "account created; email verification is not enabled yet",
	})
}

func (h emailAuthHandler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var userID, displayName, passwordHash, status string
	err := h.db.QueryRow(c.Request.Context(),
		`SELECT id::text, display_name, password_hash, status
		 FROM users WHERE lower(email) = $1`, email,
	).Scan(&userID, &displayName, &passwordHash, &status)

	if err != nil || bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil || status != "active" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"sub": userID,
		"iss": "felino-auth",
		"iat": now.Unix(),
		"exp": now.Add(15 * time.Minute).Unix(),
		"auth_provider": "email",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(h.secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": signed,
		"token_type": "Bearer",
		"expires_in": 900,
		"user": gin.H{"id": userID, "email": email, "display_name": displayName},
	})
}

func newEmailAuthHandler(db *pgxpool.Pool, secret []byte) (emailAuthHandler, error) {
	if db == nil || len(secret) < 32 {
		return emailAuthHandler{}, errors.New("database and a JWT secret of at least 32 bytes are required")
	}
	return emailAuthHandler{db: db, secret: secret}, nil
}
