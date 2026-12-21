/*
 * Copyright (C) 2026 ocket8888
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"github.com/spf13/pflag"

	"github.com/ocket8888/transsurgeries/api"
	"github.com/ocket8888/transsurgeries/api/config"
	"github.com/ocket8888/transsurgeries/api/middlewares"
)

func main() {
	dbName := pflag.StringP("dbname", "d", "transsurgeries", "Define the name of the database to use")
	dbUser := pflag.StringP("dbuser", "u", "postgres", "Set the name of the user as whom to authenticate with postgresql")
	dbPassword := pflag.StringP("dbpasswd", "p", "postgres", "Set the name of the password used to authenticate with postgresql")
	dbLoc := pflag.StringP("dbLoc", "l", "localhost:5432", "Define the network location of the postgresql database.")
	dbSSLMode := pflag.Bool("dbsslmode", false, "Set whether or not to communicate with the postgresql server via SSL")
	port := pflag.String("port", "8080", "The port to listen on")
	requestTimeout := pflag.Int64("request-timeout", 60_000, "Sets the timeout for handling API requests, in milliseconds")
	assetsDir := pflag.String("assets-dir", "./assets/", "The path under which assets will be stored (e.g. doctor photos)")
	pflag.Parse()

	if *requestTimeout < 0 {
		log.Fatal("request timeout must be greater than 0")
	}

	cfg := config.Config{AssetsDir: *assetsDir}

	// Database connection string
	dbString := os.Getenv("DATABASE_URL")
	if dbString == "" {
		dbString = "postgres://" + *dbUser + ":" + *dbPassword + "@" + *dbLoc + "/" + *dbName
		if *dbSSLMode {
			dbString += "?sslmode=enable"
		} else {
			dbString += "?sslmode=disable"
		}
	}

	db, err := sql.Open("postgres", dbString)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Running database migrations...")
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Migrations applied successfully.")

	// Router Setup
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middlewares.AddTimeout(time.Second * time.Duration(*requestTimeout)))
	r.Use(middlewares.AddTransaction(db))
	r.Use(middlewares.AddConfig(cfg))

	// Health check endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	api.AddRoutes(r)

	fmt.Printf("Server starting on port %s...", *port)
	if err := http.ListenAndServe(":"+*port, r); err != nil {
		log.Fatal(err)
	}
}
