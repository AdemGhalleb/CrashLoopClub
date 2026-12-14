package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/database"
	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/monitor"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	go func() {
		log.Println("Metrics server listening on :9090")

		if err := http.ListenAndServe(":9090", promhttp.Handler()); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()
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
