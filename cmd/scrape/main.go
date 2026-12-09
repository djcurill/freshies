package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/djcurill/freshies/internal/db"
	"github.com/djcurill/freshies/internal/jobs"
	"github.com/djcurill/freshies/internal/models"
	"golang.org/x/sync/errgroup"
)

func main() {
	// connect to application conn
	conn, err := db.Connect(os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("unable to connect to db: %v\n", err)
	}
	defer conn.Close()

	httpClient := &http.Client{Timeout: time.Duration(5) * time.Second}

	jobModel := &models.JobModel{DB: conn}
	registry := jobs.NewRegistry(httpClient, conn)

	scheduler := buildJobScheduler(jobModel)
	workers := createWorkerPool(httpClient, jobModel, registry, time.Duration(10)*time.Second, 3)
	ctx := context.Background()

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error { return scheduler.run(ctx) })
	g.Go(func() error { return workers.run(ctx) })
	if err := g.Wait(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
