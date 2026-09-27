package main

import (
	"context"
	"log"

	"github.com/kyndverse/chat-api/internal/config"
)

func main() {
	ctx := context.Background()
	db, err := config.NewDatabase(ctx)
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}
	defer db.Close()

	config.Bootstrap(&config.BootstrapConfig{
		DB: db,
	})
}
