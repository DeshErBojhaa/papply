package main

import (
	"context"
	"log"

	"github.com/tamjid/apply/internal/config"
	"github.com/tamjid/apply/internal/db"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()

	if cfg.DatabaseURL == "" {
		log.Println("api: database disabled (DATABASE_URL not set)")
		log.Println("api: not implemented")
		return
	}

	conn, err := db.Open(ctx, cfg)
	if err != nil {
		log.Printf("api: database connection failed: %v", err)
		return
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("api: database close failed: %v", err)
		}
	}()

	if err := conn.Migrate(ctx); err != nil {
		log.Printf("api: database migration failed: %v", err)
		return
	}

	log.Println("api: not implemented")
}
