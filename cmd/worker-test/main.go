package main

import (
	"context"
	"log"

	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/database"
	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/monitor"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	if err := monitor.RunOnce(ctx, db); err != nil {
		log.Fatalf("Worker execution failed: %v", err)
	}

	log.Println("Worker execution completed")
}
