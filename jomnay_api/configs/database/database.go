package database

import (
	"jomnay-api/pkg/utils"
	"log"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var (
	db   *sqlx.DB
	once sync.Once
)

// getdb returns the shared DB pool, creating it on the first call
func GetDB() *sqlx.DB {
	once.Do(func() {
		var err error
		db, err = sqlx.Connect("postgres", utils.GetEnv("DATABASE_URL", ""))
		if err != nil {
			log.Fatalf("connect database: %v", err)
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(30 * time.Minute)

		log.Println("database connected")
	})
	return db
}
