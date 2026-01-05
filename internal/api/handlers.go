package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"runtime"
	"seedbox/internal/db"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func SetupRoutes(router *gin.Engine, db *sql.DB, startTime time.Time) {
	api := router.Group("/api/v1")
	api.Use(JWTMiddleware())

	api.GET("/files", listFilesHandler(db))
	api.GET("/files/:id/download", downloadFileHandler(db))
	api.POST("/files/:id/download/token", downloadTokenHandler(db))
	api.POST("/files/:id/download/refresh", refreshDownloadTokenHandler(db))
	api.GET("/sources", listSourcesHandler(db))
	api.GET("/torrents", listTorrentsHandler(db))
	api.POST("/torrents/:id/priority", updatePriorityHandler(db))
	api.GET("/users", listUsersHandler(db))
	api.POST("/admin/users/:id/toggle-active", toggleActiveHandler(db))
	api.GET("/stats", serverStatsHandler(db, startTime))

	auth := router.Group("/api/v1/auth")
	auth.POST("/register", registerHandler(db))
	auth.POST("/login", loginHandler(db))
	auth.POST("/change-password", changePasswordHandler(db))
	auth.POST("/generate-key", generateKeyHandler(db))

}

func registerHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid input", "errors": err.Error()})
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to hash password"})
			return
		}

		_, err = db.Exec("INSERT INTO users (email, password_hash, created_at) VALUES (?, ?, ?)", req.Email, string(hash), time.Now().Unix())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Email already exists"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"success": true, "message": "User registered"})
	}
}

func loginHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid input"})
			return
		}

		var hash string
		var active bool
		err := db.QueryRow("SELECT password_hash, active FROM users WHERE email = ?", req.Email).Scan(&hash, &active)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
			return
		}

		if !active {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Account disabled"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"email": req.Email,
			"exp":   time.Now().Add(time.Hour * 24).Unix(),
		})
		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"token": tokenString}})
	}
}

func generateTokenHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			ClientID string `json:"client_id" binding:"required"`
			Secret   string `json:"secret" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid request", "errors": err.Error()})
			return
		}

		// For simplicity, assume secret is "secret" for any client_id
		// In real, check from DB
		if req.Secret != "secret" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid credentials"})
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"client_id": req.ClientID,
			"exp":       time.Now().Add(time.Hour * 24).Unix(),
		})
		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"token": tokenString}})
	}
}

func listFilesHandler(sqlDB *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		category := c.Query("category")
		sort := c.DefaultQuery("sort", "created_at")
		order := c.DefaultQuery("order", "desc")

		offset := (page - 1) * limit

		query := "SELECT id, actual_name, category, created_at FROM torrents WHERE status = 'archived'"
		args := []interface{}{}

		if category != "" {
			query += " AND category = ?"
			args = append(args, category)
		}

		query += fmt.Sprintf(" ORDER BY %s %s LIMIT ? OFFSET ?", sort, order)
		args = append(args, limit, offset)

		rows, err := sqlDB.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Database error"})
			return
		}
		defer rows.Close()

		var files []gin.H
		for rows.Next() {
			var id int
			var name, cat string
			var created int64
			if err := rows.Scan(&id, &name, &cat, &created); err != nil {
				continue
			}
			files = append(files, gin.H{
				"id":         id,
				"name":       name,
				"category":   cat,
				"created_at": created,
			})
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": files, "pagination": gin.H{"page": page, "limit": limit}})
	}
}

func downloadTokenHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
			return
		}

		// Check if file exists and user has access (assuming all users can download archived files)
		var count int
		db.QueryRow("SELECT COUNT(*) FROM torrents WHERE id = ? AND status = 'archived'", id).Scan(&count)
		if count == 0 {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "File not found"})
			return
		}

		email := c.GetString("email")
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"type":    "transfer",
			"file_id": id,
			"email":   email,
			"exp":     time.Now().Add(time.Hour).Unix(),
		})
		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"token": tokenString}})
	}
}

func refreshDownloadTokenHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, _ := strconv.Atoi(idStr)

		var req struct {
			Token string `json:"token"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid request"})
			return
		}

		token, err := jwt.Parse(req.Token, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || claims["type"] != "transfer" || int(claims["file_id"].(float64)) != id {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid token"})
			return
		}

		// Issue new token with extended expiry
		newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"type":    "transfer",
			"file_id": id,
			"email":   claims["email"],
			"exp":     time.Now().Add(time.Hour).Unix(),
		})
		newTokenString, err := newToken.SignedString(jwtSecret)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"token": newTokenString}})
	}
}

func downloadFileHandler(sqlDB *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.String(http.StatusBadRequest, "Invalid ID")
			return
		}

		transferToken := c.GetHeader("Transfer-Token")
		if transferToken == "" {
			c.String(http.StatusUnauthorized, "Transfer token required")
			return
		}

		token, err := jwt.Parse(transferToken, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			c.String(http.StatusUnauthorized, "Invalid transfer token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || claims["type"] != "transfer" || int(claims["file_id"].(float64)) != id {
			c.String(http.StatusUnauthorized, "Invalid transfer token")
			return
		}

		var torrent db.Torrent
		err = sqlDB.QueryRow("SELECT id, actual_name, category FROM torrents WHERE id = ? AND status = 'archived'", id).Scan(
			&torrent.ID, &torrent.ActualName, &torrent.Category)
		if err != nil {
			c.String(http.StatusNotFound, "File not found")
			return
		}

		filePath := fmt.Sprintf("storage/%s/%s.7z", torrent.Category, torrent.ActualName)
		c.File(filePath)
	}
}

func listSourcesHandler(sqlDB *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := sqlDB.Query("SELECT id, url, type, priority, base_category, enabled FROM scrape_sources")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Database error"})
			return
		}
		defer rows.Close()

		var sources []gin.H
		for rows.Next() {
			var id int
			var url, typ, category string
			var priority int
			var enabled bool
			if err := rows.Scan(&id, &url, &typ, &priority, &category, &enabled); err != nil {
				continue
			}
			sources = append(sources, gin.H{
				"id": id,
				"url": url,
				"type": typ,
				"priority": priority,
				"base_category": category,
				"enabled": enabled,
			})
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": sources})
	}
}

func listTorrentsHandler(sqlDB *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := sqlDB.Query("SELECT id, actual_name, category, status, created_at FROM torrents ORDER BY created_at DESC LIMIT 50")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Database error"})
			return
		}
		defer rows.Close()

		var torrents []gin.H
		for rows.Next() {
			var id int
			var name, category, status string
			var created int64
			if err := rows.Scan(&id, &name, &category, &status, &created); err != nil {
				continue
			}
			torrents = append(torrents, gin.H{
				"id": id,
				"actual_name": name,
				"category": category,
				"status": status,
				"created_at": created,
			})
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": torrents})
	}
}

func serverStatsHandler(sqlDB *sql.DB, startTime time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		uptime := time.Since(startTime).String()

		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		// Disk usage on C: drive
		var freeBytes uint64
		kernel32 := syscall.NewLazyDLL("kernel32.dll")
		getDiskFreeSpaceEx := kernel32.NewProc("GetDiskFreeSpaceExW")
		_, _, err := getDiskFreeSpaceEx.Call(
			uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("C:"))),
			uintptr(unsafe.Pointer(&freeBytes)),
			0,
			0,
		)
		if err != nil && err.Error() != "The operation completed successfully." {
			freeBytes = 0
		}

		var torrentCount, sourceCount int
		sqlDB.QueryRow("SELECT COUNT(*) FROM torrents").Scan(&torrentCount)
		sqlDB.QueryRow("SELECT COUNT(*) FROM scrape_sources").Scan(&sourceCount)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"uptime":        uptime,
				"memory_alloc":  m.Alloc,
				"memory_sys":    m.Sys,
				"disk_free":     freeBytes,
				"torrent_count": torrentCount,
				"source_count":  sourceCount,
			},
		})
	}
}

func changePasswordHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := c.GetString("email")
		var req struct {
			CurrentPassword string `json:"current_password" binding:"required"`
			NewPassword     string `json:"new_password" binding:"required,min=6"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid input"})
			return
		}

		var hash string
		err := db.QueryRow("SELECT password_hash FROM users WHERE email = ?", email).Scan(&hash)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "User not found"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.CurrentPassword)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid current password"})
			return
		}

		newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), 10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to hash password"})
			return
		}

		_, err = db.Exec("UPDATE users SET password_hash = ? WHERE email = ?", string(newHash), email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to update password"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Password changed"})
	}
}

func generateKeyHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := c.GetString("email")
		var userID int
		err := db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "User not found"})
			return
		}

		// Deactivate old active keys
		db.Exec("UPDATE api_keys SET active = 0 WHERE user_id = ? AND active = 1", userID)

		// Insert new
		apiKey := generateAPIKey()
		_, err = db.Exec("INSERT INTO api_keys (user_id, api_key, created_at, active) VALUES (?, ?, ?, 1)", userID, apiKey, time.Now().Unix())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to generate key"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"api_key": apiKey}})
	}
}

func generateAPIKey() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func listUsersHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query("SELECT u.email, COALESCE(k.api_key, '') as api_key, u.active, u.created_at FROM users u LEFT JOIN api_keys k ON u.id = k.user_id AND k.active = 1")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Database error"})
			return
		}
		defer rows.Close()

		var users []gin.H
		for rows.Next() {
			var email, apiKey string
			var active bool
			var created int64
			if err := rows.Scan(&email, &apiKey, &active, &created); err != nil {
				continue
			}
			users = append(users, gin.H{
				"email":      email,
				"api_key":    apiKey,
				"active":     active,
				"created_at": created,
			})
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "data": users})
	}
}

func toggleActiveHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
			return
		}

		// Toggle active
		_, err = db.Exec("UPDATE users SET active = 1 - active WHERE id = ?", id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to toggle status"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "message": "User status toggled"})
	}
}

func updatePriorityHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid ID"})
			return
		}

		var req struct {
			Priority int `json:"priority" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid input"})
			return
		}

		// Update or insert priority
		_, err = db.Exec("INSERT OR REPLACE INTO priorities (level, item_id, item_type, created_at) VALUES (?, ?, 'torrent', ?)", req.Priority, id, time.Now().Unix())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to update priority"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Priority updated"})
	}
}
