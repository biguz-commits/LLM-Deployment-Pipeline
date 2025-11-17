package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	sqlite_tables "code/db"
)

type issueKeyReq struct {
	Model    string `json:"model" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type issueKeyRes struct {
	APIKey string `json:"api_key"`
}

type changePasswordReq struct {
	Username    string `json:"username" binding:"required"`
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}

func randAPIKey(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func updateAPIKey(db *sql.DB, username, model, apiKey string) (int64, error) {
	res, err := db.Exec(`UPDATE secrets SET api_key = ? WHERE username = ? AND modelname = ?`, apiKey, username, model)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func changePasswordAllModels(db *sql.DB, username, newPassword string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE secrets SET password = ? WHERE username = ?`, string(hashed), username)
	return err
}

func RegisterAuthRoutes(r *gin.Engine, db *sql.DB) {
	r.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	r.POST("/api/get-key", func(c *gin.Context) {
		var req issueKeyReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}

		_, err := sqlite_tables.GetAPIKey(db, req.Username, req.Password)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) || err.Error() == "credentials not found" {
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			if err.Error() == "invalid credentials" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		var exists int
		if err := db.QueryRow(
			`SELECT 1 FROM secrets WHERE username = ? AND modelname = ? LIMIT 1`,
			req.Username, req.Model,
		).Scan(&exists); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "account for model not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		key, err := randAPIKey(32)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate api key"})
			return
		}

		log.Printf("API key issued for user=%s model=%s", req.Username, req.Model)
		c.JSON(http.StatusOK, issueKeyRes{APIKey: key})

		go func() {
			if _, err := updateAPIKey(db, req.Username, req.Model, key); err != nil {
				log.Printf("Failed to persist api key for user=%s model=%s: %v", req.Username, req.Model, err)
				return
			}
			log.Printf("API key persisted for user=%s model=%s", req.Username, req.Model)
		}()
	})

	r.POST("/api/change-password", func(c *gin.Context) {
		var req changePasswordReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}
		_, err := sqlite_tables.GetAPIKey(db, req.Username, req.OldPassword)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) || err.Error() == "credentials not found" {
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			if err.Error() == "invalid credentials" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		if err := changePasswordAllModels(db, req.Username, req.NewPassword); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to change password"})
			return
		}
		log.Printf("Password changed for user=%s", req.Username)
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
