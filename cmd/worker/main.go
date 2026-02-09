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
		log.Println("worker: database disabled (DATABASE_URL not set)")
		log.Println("worker: not implemented")
		return
	}

	conn, err := db.Open(ctx, cfg)
	if err != nil {
		log.Printf("worker: database connection failed: %v", err)
		return
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("worker: database close failed: %v", err)
		}
	}()

	if err := conn.Migrate(ctx); err != nil {
		log.Printf("worker: database migration failed: %v", err)
		return
	}

	log.Println("worker: not implemented")
}
