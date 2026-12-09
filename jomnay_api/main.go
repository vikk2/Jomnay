package main

import (
	"log"

	"jomnay-api/configs"
	"jomnay-api/configs/database"
	"jomnay-api/pkg/i18n"
	"jomnay-api/router"
)

func main() {
	cfg := configs.NewAppConfig() // load .env

	// call i18n
	i18n.Init()

	db := database.GetDB()
	defer db.Close()

	app := router.New()

	addr := cfg.Host + ":" + cfg.Port
	log.Fatal(app.Listen(addr))
}
