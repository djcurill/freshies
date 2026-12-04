package main

import (
	"context"
	"fmt"
	"time"

	"github.com/djcurill/freshies/internal/models"
)

type JobWatcher struct {
	jobs         *models.JobModel
	pollInterval time.Duration
}

func (jw *JobWatcher) watch(ctx context.Context) error {
	ticker := time.NewTicker(jw.pollInterval)
	for {
		select {
		case <-ctx.Done():
			fmt.Println("shutting job watcher down...")
			return nil
		case <-ticker.C:
			// get scheduled jobs
			jobRuns, err := jw.jobs.GetScheduledJobs()
			if err != nil {
				return err
			}
			fmt.Println("jobRuns received: %v", jobRuns)
		}
	}

}
