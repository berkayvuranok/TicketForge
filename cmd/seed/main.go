package main

import (
	"fmt"
	"log"

	"github.com/berkayvuranok/ticketforge/configs"
	"github.com/berkayvuranok/ticketforge/database"
	"github.com/berkayvuranok/ticketforge/internal/seed"
	"github.com/berkayvuranok/ticketforge/pkg/logger"
)

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}

	zlog := logger.MustNew(cfg.App.Env)
	db, err := database.NewPostgres(cfg.Database, cfg.IsDevelopment(), zlog)
	if err != nil {
		log.Fatal(err)
	}

	if err := seed.Run(db); err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ Demo data seeded successfully")
}
