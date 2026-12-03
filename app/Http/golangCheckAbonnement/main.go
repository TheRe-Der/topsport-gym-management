package main

import (
	"log"

	"golangCheckAbonnement/database"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("something went wrong brother")
	}

	defer db.Close()
}
