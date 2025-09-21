package main

import (
	"database/sql"
	"log"

	_ "github.com/davidphex/event-go-api/docs"
	"github.com/davidphex/event-go-api/internal/database"
	"github.com/davidphex/event-go-api/internal/env"
	_ "github.com/mattn/go-sqlite3"
)

// @title Event Management API
// @version 1.0
// @description A rest API in Go using Gin framework
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your bearer token in the format **Bearer &lt;token&gt;**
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
		port:      env.GetInt("PORT", 4000),                         // fallback to 4000 if PORT not set
		jwtSecret: env.GetString("JWT_SECRET", "super_mega_secret"), // fallback to a default secret if JWT_SECRET not set, do not use in production
		models:    models,
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}

}
