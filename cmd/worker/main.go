package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/database"
	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/monitor"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := database.Connect()
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	log.Println("Worker starting")
	monitor.StartScheduler(ctx, db)
	log.Println("Worker stopped")

	return nil
}
