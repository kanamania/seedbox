package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"seedbox/internal/api"
	"seedbox/internal/config"
	"seedbox/internal/db"
	"seedbox/internal/postprocess"
	"seedbox/internal/scraping"
	"seedbox/internal/transmission"
	"seedbox/internal/ui/server"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()
	startTime := time.Now()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Init DB
	sqlDB, err := db.InitDB(cfg.DBPath)
	if err != nil {
		log.Fatal("Failed to init DB:", err)
	}
	defer sqlDB.Close()

	if err := db.Migrate(sqlDB); err != nil {
		log.Fatal("Failed to migrate DB:", err)
	}

	// Seed admin user
	var adminExists bool
	err = sqlDB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", "admin@seedbox.com").Scan(&adminExists)
	if err != nil {
		log.Fatal("Failed to check admin user:", err)
	}
	if !adminExists {
		hash, err := bcrypt.GenerateFromPassword([]byte("Admin@123"), 10)
		if err != nil {
			log.Fatal("Failed to hash password:", err)
		}
		apiKeyBytes := make([]byte, 32)
		_, err = rand.Read(apiKeyBytes)
		if err != nil {
			log.Fatal("Failed to generate API key:", err)
		}
		apiKey := hex.EncodeToString(apiKeyBytes)
		userID := 0
		err = sqlDB.QueryRow("SELECT id FROM users WHERE email = ?", "admin@seedbox.com").Scan(&userID)
		if err != nil {
		    _, err = sqlDB.Exec("INSERT INTO users (email, password_hash, active, created_at) VALUES (?, ?, ?, ?)", "admin@seedbox.com", string(hash), 1, time.Now().Unix())
			log.Fatal("Failed to get admin user ID:", err)
		}
		_, err = sqlDB.Exec("INSERT INTO api_keys (user_id, api_key, created_at, active) VALUES (?, ?, ?, 1)", userID, apiKey, time.Now().Unix())
		if err != nil {
			log.Fatal("Failed to insert admin API key:", err)
		}
		log.Println("Seeded admin user: admin@seedbox.com / Admin@123")
	}

	// Init Transmission client
	transClient := transmission.NewClient(cfg.TransmissionURL)

	// Setup router
	router := gin.Default()
	router.Use(api.CORSMiddleware())
	router.Use(api.RateLimitMiddleware())

	api.SetupRoutes(router, sqlDB, startTime)
	server.SetupUIRoutes(router, sqlDB, startTime)

	// Start scraping goroutine
	go func() {
		ticker := time.NewTicker(1 * time.Hour) // Scrape every hour
		defer ticker.Stop()
		for {
			log.Println("Starting scraping...")
			if err := scrapeAndAddTorrents(sqlDB, transClient); err != nil {
				log.Println("Scraping error:", err)
			}
			<-ticker.C
		}
	}()

	// Start post-processing goroutine
	go func() {
		ticker := time.NewTicker(10 * time.Minute) // Check every 10 min
		defer ticker.Stop()
		for {
			log.Println("Starting post-processing...")
			if err := postprocess.ProcessAllCompleted(sqlDB, transClient); err != nil {
				log.Println("Post-processing error:", err)
			}
			<-ticker.C
		}
	}()

	log.Printf("Starting server on port %s", cfg.Port)
	router.Run(":" + cfg.Port)
}

func scrapeAndAddTorrents(db *sql.DB, transClient *transmission.Client) error {
	torrents, err := scraping.ScrapeAllSources(db)
	if err != nil {
		return err
	}

	for _, t := range torrents {
		// Check if already exists
		var count int
		db.QueryRow("SELECT COUNT(*) FROM torrents WHERE magnet = ?", t.Magnet).Scan(&count)
		if count > 0 {
			continue
		}

		// Add to DB
		res, err := db.Exec("INSERT INTO torrents (actual_name, magnet, category, status, download_dir, created_at, updated_at) VALUES (?, ?, ?, 'pending', ?, ?, ?)",
			t.Name, t.Magnet, t.Category, "/tmp/downloads", time.Now().Unix(), time.Now().Unix())
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()

		// Add to Transmission
		transID, err := transClient.AddTorrent(t.Magnet, "/tmp/downloads")
		if err != nil {
			return err
		}

		// Update DB with trans ID
		_, err = db.Exec("UPDATE torrents SET transmission_id = ? WHERE id = ?", transID, id)
		if err != nil {
			return err
		}
	}
	return nil
}
