package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/djcurill/freshies/internal/db"
	"golang.org/x/sync/errgroup"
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

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error { return scheduler.run(ctx) })
	if err := g.Wait(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
