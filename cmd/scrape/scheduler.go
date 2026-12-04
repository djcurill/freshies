package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/djcurill/freshies/internal/models"
	"github.com/robfig/cron/v3"
)

func NextRun(cronString string) (time.Time, error) {
	sched, err := cron.ParseStandard(cronString)
	if err != nil {
		return time.Time{}, err
	}
	return sched.Next(time.Now()), nil
}

type JobScheduler struct {
	queue *PriorityQueue
	jobs  *models.JobModel
	timer *time.Timer
}

func buildJobScheduler(conn *sql.DB) *JobScheduler {
	return &JobScheduler{
		queue: &PriorityQueue{},
		jobs:  &models.JobModel{DB: conn},
	}
}

func (js *JobScheduler) run(ctx context.Context) error {
	err := js.start(ctx)
	if err != nil {
		return fmt.Errorf("starting scheduler: %w", err)
	}
	err = js.loop(ctx)
	if err != nil {
		return fmt.Errorf("scheduler loop: %w", err)
	}
	return nil
}

func (js *JobScheduler) start(ctx context.Context) error {
	activeJobs, err := js.jobs.GetAll()
	if err != nil {
		return err
	}
	for _, job := range activeJobs {
		err = js.scheduleJob(job)
		if err != nil {
			return err
		}
	}

	js.timer = time.NewTimer(js.nextRunTime())
	if js.queue.Size() == 0 {
		js.timer.Stop()
	}
	return nil
}

func (js *JobScheduler) loop(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("shutting scheduler down...")
			return nil
		case <-js.timer.C:
			job := js.queue.Pop()
			fmt.Printf("running job %s", job.JobCfg.Name)
			err := js.dispatch(job.JobCfg)
			if err != nil {
				return fmt.Errorf("dispatch job %s: %w", job.JobCfg.Name, err)
			}
			err = js.scheduleJob(job.JobCfg)
			if err != nil {
				return fmt.Errorf("rescheduling jobs %s: %w", job.JobCfg.Name, err)
			}
			js.timer.Reset(js.nextRunTime())
		}
	}
}

func (js *JobScheduler) dispatch(job models.JobConfig) error {
	_, err := js.jobs.CreateJobRun(job)
	if err != nil {
		return err
	}
	return nil
}

func (js *JobScheduler) nextRunTime() time.Duration {
	if js.queue.Size() == 0 {
		// arbitrary time
		return time.Duration(1) * time.Hour
	}
	return time.Until(js.queue.Peek().NextRun)
}

func (js *JobScheduler) scheduleJob(job models.JobConfig) error {

	nextRunTime, err := NextRun(job.Cron)
	if err != nil {
		return fmt.Errorf("error parsing cron: %w", err)
	}

	fmt.Printf("scheduling job %s for %s\n", job.Name, nextRunTime)
	js.queue.Insert(JobNode{JobCfg: job, NextRun: nextRunTime})

	return nil
}
