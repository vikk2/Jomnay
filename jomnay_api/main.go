package main

import (
	"log"

	"jomnay-api/configs"
	"jomnay-api/configs/database"
	"jomnay-api/router"
)

func main() {
	cfg := configs.NewAppConfig() // load .env

	db := database.GetDB()
	defer db.Close()

	app := router.New()

	addr := cfg.Host + ":" + cfg.Port
	log.Fatal(app.Listen(addr))
}