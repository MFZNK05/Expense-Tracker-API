package main

import (
	"log"

	"github.com/Faizan2005/Expense-Tracker-Go/config"
	"github.com/Faizan2005/Expense-Tracker-Go/models"
	"github.com/Faizan2005/Expense-Tracker-Go/routes"
)

func main() {

	db, _ := config.ConnectDB()

	store, err := models.NewPostgresStore(db)
	if err != nil {
		log.Fatal(err)
	}

	listenAddr := ":3000"
	server := routes.NewAPIServer(listenAddr, store, store)
	server.Run()
}
