package main

import (
	"log"

	"project_sem/config"
	"project_sem/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	log.Println("Successfully connected to PostgreSQL")

	if err := database.InitSchema(db); err != nil {
		return err
	}

	log.Println("Database schema initialized")

	return nil
}
