package main

import (
	"log"

	"jomnay-api/configs"
	"jomnay-api/configs/database"
	"jomnay-api/handler"
	"jomnay-api/pkg/i18n"
	"jomnay-api/router"
	_ "time/tzdata"
)

func main() {
	cfg := configs.NewAppConfig() // load .env

	// call i18n
	i18n.Init()

	db := database.GetDB()
	defer db.Close()

	app := router.New()
	handler.NewServiceHandler(app, db)

	addr := cfg.Host + ":" + cfg.Port
	log.Fatal(app.Listen(addr))
}
