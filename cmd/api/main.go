package main

import (
	"database/sql"
	"log"

	"github.com/davidphex/event-go-api/internal/database"
	"github.com/davidphex/event-go-api/internal/env"
	_ "github.com/mattn/go-sqlite3"
)

type application struct {
	port      int
	jwtSecret string
	models    database.Models
}

func main() {

	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	models := database.NewModels(db)

	app := &application{
		port:      env.GetInt("PORT", 4000),
		jwtSecret: env.GetString("JWT_SECRET", ""),
		models:    models,
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}

}
