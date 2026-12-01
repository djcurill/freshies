package main

import (
	"time"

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
}
