package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/djcurill/freshies/internal/models"
)

type DummyJob struct{}

func (dj *DummyJob) Run(ctx context.Context, cfg models.JobConfig) error {
	fmt.Printf("running dummy job...\n")
	time.Sleep(time.Duration(5) * time.Second)
	return nil
}
