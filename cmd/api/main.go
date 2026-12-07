package main

import (
	"log"
	"net/http"

	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/database"
	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/handler"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer db.Close()
	h := handler.New(db)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
