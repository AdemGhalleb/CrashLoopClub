package main

import (
	"fmt"
	"log"

	"github.com/AdemGhalleb/ItWorksOnMyCluster/internal/database"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println("Database connected successfully")
}
