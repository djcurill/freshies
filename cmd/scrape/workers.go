package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/djcurill/freshies/internal/jobs"
	"github.com/djcurill/freshies/internal/models"
	"golang.org/x/sync/errgroup"
)

type JobResult struct {
	err error
	job models.JobRun
}

type WorkerPool struct {
	jobs         *models.JobModel
	pollInterval time.Duration
	numWorkers   int
	jobQueue     chan models.JobRun
	resultQueue  chan JobResult
	jobRegistry  jobs.JobRegistry
}

func createWorkerPool(client *http.Client, jobs *models.JobModel, registry jobs.JobRegistry, pollInterval time.Duration, numWorkers int) *WorkerPool {
	return &WorkerPool{
		jobs:         jobs,
		pollInterval: pollInterval,
		numWorkers:   numWorkers,
		jobQueue:     make(chan models.JobRun),
		resultQueue:  make(chan JobResult),
		jobRegistry:  registry,
	}
}

func (wp *WorkerPool) run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		if err := wp.consumeJobs(ctx); err != nil {
			return fmt.Errorf("consuming jobs: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		if err := wp.loop(ctx); err != nil {
			return fmt.Errorf("looping: %w", err)
		}
		return nil
	})

	return g.Wait()
}

func (wp *WorkerPool) loop(ctx context.Context) error {
	// close the job queue on cleanup
	defer close(wp.jobQueue)

	// stop polling process
	ticker := time.NewTicker(wp.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("shutting job watcher down...")
			return nil
		case <-ticker.C:
			// get scheduled jobs
			jobRuns, err := wp.jobs.GetScheduledJobRuns()
			if err != nil {
				return err
			}
			for _, job := range jobRuns {
				wp.jobQueue <- job
			}
			fmt.Printf("jobRuns received: %v\n", jobRuns)
		case res := <-wp.resultQueue:
			if res.err != nil {
				fmt.Printf("job result: %s\n", res.err.Error())
				if err := wp.jobs.UpdateJobRunStatus(res.job.ID, models.JobStatusFailed); err != nil {
					return fmt.Errorf("job status update: %w", err)
				}
			} else {
				if err := wp.jobs.UpdateJobRunStatus(res.job.ID, models.JobStatusSuccess); err != nil {
					return fmt.Errorf("job status update: %w", err)
				}
			}
		}
	}
}

func (wp *WorkerPool) consumeJobs(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(wp.numWorkers)

	for job := range wp.jobQueue {
		g.Go(func() error {
			wp.runJob(ctx, job)
			return nil
		})
	}

	return g.Wait()
}

func (wp *WorkerPool) runJob(ctx context.Context, job models.JobRun) {

	err := wp.execute(ctx, job)

	select {
	case wp.resultQueue <- JobResult{err: err, job: job}:
	case <-ctx.Done():
		return
	}
}

func (wp *WorkerPool) execute(ctx context.Context, job models.JobRun) error {
	err := wp.jobs.UpdateJobRunStatus(job.ID, models.JobStatusRunning)
	if err != nil {
		return fmt.Errorf("mark job status running: %w", err)
	}

	cfg, err := wp.jobs.GetByJobConfigById(job.JobConfigId)
	if err != nil {
		return fmt.Errorf("get job config: %w", err)
	}

	runner, ok := wp.jobRegistry[jobs.JobRunnerKey(cfg.RunnerKey)]
	if !ok {
		return fmt.Errorf("unknown runner key: %s", cfg.RunnerKey)
	}
	err = runner.Run(ctx, cfg)
	if err != nil {
		return fmt.Errorf("run job: %w", err)
	}
	return nil
}
