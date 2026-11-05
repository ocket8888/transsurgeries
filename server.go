package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"github.com/spf13/pflag"
)

func main() {
	dbName := pflag.StringP("dbname", "d", "transsurgeries", "Define the name of the database to use")
	dbUser := pflag.StringP("dbuser", "u", "postgres", "Set the name of the user as whom to authenticate with postgresql")
	dbPassword := pflag.StringP("dbpasswd", "p", "postgres", "Set the name of the password used to authenticate with postgresql")
	dbLoc := pflag.StringP("dbLoc", "l", "localhost:5432", "Define the network location of the postgresql database.")
	dbSSLMode := pflag.Bool("dbsslmode", false, "Set whether or not to communicate with the postgresql server via SSL")
	pflag.Parse()

	// Database connection string - in a real app, this would come from an environment variable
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

	// Set goose to use the postgres dialect
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}

	// Run migrations from the migrations directory
	fmt.Println("Running database migrations...")
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Migrations applied successfully.")
}
