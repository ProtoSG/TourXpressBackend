package main

import (
	"fmt"
	"log"

	"github.com/ProtoSG/TourXpressBackend/cmd/api"
	"github.com/ProtoSG/TourXpressBackend/internal/config"
	"github.com/ProtoSG/TourXpressBackend/internal/db"
)

func main() {
	cfg := config.NewConfig()

	initDB := db.NewDBConnection(cfg.DATABASE_URL)
	db := initDB.SetupDB()

	port := fmt.Sprintf(":%s", cfg.PORT)

	app := api.NewAPIServer(port, db, cfg.ORIGIN_URL)
	if err := app.Run(); err != nil {
		log.Fatal(err.Error())
	}
}
