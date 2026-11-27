package main

import (
	_ "database/sql"
	_ "errors"
	"fmt"
	"log"
	_ "time"

	"github.com/TheRe-Der/database"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	database.Reda()
	db, err := database.Connect()
	if err != nil {
		log.Fatal("something went wrong brother")
	}

	defer db.Close()

	fmt.Println("we are golanging brother")
}
