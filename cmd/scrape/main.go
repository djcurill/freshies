package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/djcurill/freshies/internal/db"
	"github.com/djcurill/freshies/internal/jobs"
	"github.com/djcurill/freshies/internal/models"
)

func main() {
	// connect to application conn
	conn, err := db.Connect(os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("unable to connect to db: %v\n", err)
	}
	defer conn.Close()

	client := &http.Client{Timeout: 5 * time.Second}

	registry := jobs.NewRegistry(client, conn)

	jobs := models.JobModel{DB: conn}

	activeJobs, err := jobs.GetAll()
	if err != nil {
		log.Fatalf("retrieve job: %s", err.Error())
	}

	log.Print(activeJobs)
	for _, jobCfg := range activeJobs {
		job, ok := registry[jobCfg.Name]
		if !ok {
			log.Fatalf("undefined job %s", jobCfg.Name)
		}
		ctx := context.Background()
		err := job.Run(ctx, jobCfg)
		if err != nil {
			log.Fatalf("job %s: %s", jobCfg.Name, err.Error())
		}
	}

}
