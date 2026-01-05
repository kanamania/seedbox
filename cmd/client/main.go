package main

import (
	"log"
	"os"

	"seedbox/internal/config"
	"seedbox/internal/ui/client"
)

func main() {
	cfg := config.Load()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if cfg.Token == "" {
		log.Fatal("TOKEN environment variable is required")
	}

	// Create downloads dir
	if err := os.MkdirAll("downloads", 0755); err != nil {
		log.Fatal("Failed to create downloads dir:", err)
	}

	gui := client.NewGUI(cfg.ServerURL, cfg.Token, cfg.ClientID)
	gui.Run()
}
