// Seeding script that populates the DB with reference data
// this script is idempotent, and will not duplicate data if
// run multiple times.
package main

import (
	"log"
	"os"

	"github.com/djcurill/freshies/internal/db"
	"github.com/djcurill/freshies/internal/models"
)

func main() {
	conn, err := db.Connect(os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("unable to connect to db: %s", err.Error())
	}
	defer conn.Close()

	lm := models.LocationModel{DB: conn}
	jm := models.JobModel{DB: conn}

	for _, e := range catalog {
		locationID, err := lm.Upsert(e.Location)
		if err != nil {
			log.Fatalf("seed location %q: %s", e.Location.Slug, err.Error())
		}

		for i := range e.Jobs {
			e.Jobs[i].LocationID = locationID
		}
		if err := jm.UpsertJobConfigs(e.Jobs); err != nil {
			log.Fatalf("seed jobs for %q: %s", e.Location.Slug, err.Error())
		}
	}
}
