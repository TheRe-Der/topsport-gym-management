package main

import (
	"fmt"
	"log"

	"golangCheckAbonnement/database"
	"golangCheckAbonnement/models"
	"golangCheckAbonnement/telegram"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("something went wrong brother")
	}
	defer db.Close()

	almostFinish, err := models.AlmostFinish(db)
	if err != nil {
		log.Fatal("the almost finished function has a bug")
	}

	for _, s := range almostFinish {
		log.Printf("%s %s - Expires: %s",
			s.Nom,
			s.Prenom,
			s.DateFin.Format("2006-01-02"))
	}

	finished, err := models.Finished(db)
	if err != nil {
		log.Fatal("the finished function has a bug")
	}

	for _, s := range finished {
		log.Printf(
			"%s %s - Expired: %s",
			s.Nom,
			s.Prenom,
			s.DateFin.Format("2006-01-02"),
		)
	}
}
