package configs

import (
	"jomnay-api/pkg/utils"
	"log"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Host string
	Port string
}

func NewAppConfig() *AppConfig {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	return &AppConfig{
		Host: utils.GetEnv("API_HOST", "0.0.0.0"),
		Port: utils.GetEnv("API_PORT", "8080"),
	}
}
