package main

import (
	"log"
	"net/http"

	"project_sem/config"
	"project_sem/database"
	"project_sem/server"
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

	router := server.New(db)

	addr := ":" + cfg.AppPort
	log.Printf("HTTP server listening on %s", addr)

	return http.ListenAndServe(addr, router)
}
