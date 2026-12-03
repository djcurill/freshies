package main

import (
	"context"
	"log"
	"os"

	"github.com/djcurill/freshies/internal/db"
)

func main() {
	// connect to application conn
	conn, err := db.Connect(os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("unable to connect to db: %v\n", err)
	}
	defer conn.Close()

	scheduler := buildJobScheduler(conn)
	ctx := context.Background()
	err = scheduler.start(ctx)

	if err != nil {
		log.Fatalf("error starting scheduler: %s", err.Error())
	}
	log.Print("scheduler started successfully")
}
