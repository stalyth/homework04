package main

import (
	"log"

	"homework04/config"
	"homework04/models"
	"homework04/router"
)

func main() {
	cfg := config.Load()
	db, err := config.OpenDatabase(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("access database connection: %v", err)
	}
	defer sqlDB.Close()
	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	r := router.New(db, cfg.JWTSecret)
	log.Printf("starting server on %s", cfg.Address)
	if err := r.Run(cfg.Address); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
